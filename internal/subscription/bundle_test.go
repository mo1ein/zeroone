package subscription

import (
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"github.com/amirrezakm/zeroone/internal/links"
	"github.com/amirrezakm/zeroone/internal/stack"
	"github.com/amirrezakm/zeroone/internal/xray"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFullBundle(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("ZEROONE_BUNDLES", dir)
	t.Setenv("ZEROONE_EXTRA_PROFILES", filepath.Join(dir, "base"))
	t.Setenv("ZEROONE_MOBILE_ENDPOINT", "connect.example.org=192.0.2.1")
	t.Setenv("ZEROONE_MOBILE_WS", "sub.example.org=192.0.2.2")
	if e := os.WriteFile(filepath.Join(dir, "base"), []byte(`{"AccountID":"a","TestExit":{"UUID":"peer","Tag":"test-exit","Type":"vless-tcp"}}`), 0600); e != nil {
		t.Fatal(e)
	}
	cfg := stack.Config{}
	cfg.Server.DisableLegacyDirectLinks = true
	cfg.Server.ClientEndpoints = []stack.ClientEndpoint{{Name: "WebSocket", Network: "ws", Host: "connect.example.org", Path: "/connect", Port: 443, TLS: true, Enabled: true}}
	for _, id := range []string{"a", "b", "c", "d"} {
		u := stack.User{UUID: id, Email: "private-" + id, SubToken: "test-" + id, FullBundle: id == "b" || id == "d", Enabled: id != "d", ServiceGB: 30, ServiceDays: 30}
		cfg.Xray.Users = append(cfg.Xray.Users, u)
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("%x.json", sha256.Sum256([]byte(id)))), []byte(fmt.Sprintf(`{"AccountID":"%s","Links":[{"name":"HY2","url":"hysteria2://secret-%s@connect.example.org:8449/?sni=connect.example.org"}]}`, id, id)), 0600); err != nil {
			t.Fatal(err)
		}
	}
	in := xray.Generate(cfg)["inbounds"].([]xray.Object)
	if n := len(in[len(in)-1]["settings"].(xray.Object)["clients"].([]xray.Object)); n != 2 {
		t.Fatal(n)
	}
	h := HandleSubscription(Deps{Config: func() stack.Config { return cfg }, PortalBaseURL: func(*http.Request) string { return "https://connect.example.org" }})
	for i, u := range cfg.Xray.Users {
		all := links.VLESS(cfg, u)
		if len(all) != []int{2, 2, 1, 0}[i] {
			t.Fatal(i, len(all))
		}
		if i >= 2 {
			continue
		}
		w := httptest.NewRecorder()
		h(w, httptest.NewRequest("GET", "/sub/"+u.SubToken+"?mobile=1&format=base64", nil))
		title := w.Header().Get("Profile-Title")
		if title != "base64:"+base64.StdEncoding.EncodeToString([]byte("30gb-30days")) {
			t.Fatal(title)
		}
		buf, _ := base64.StdEncoding.DecodeString(w.Body.String())
		if strings.Count(string(buf), "secret-") != 1 || !strings.Contains(string(buf), "secret-"+u.UUID+"@") || strings.Contains(string(buf), "ZeroOne") {
			t.Fatal("wrong account")
		}
	}
}

func TestPanelSubscriptionName(t *testing.T) {
	t.Setenv("ZEROONE_BUNDLES", t.TempDir())
	for _, quota := range []int64{0, 30 << 30} {
		cfg := stack.Config{}
		cfg.Xray.Users = []stack.User{{Email: "new", UUID: "example", SubToken: "private", Enabled: true, FullBundle: true, QuotaBytes: quota}}
		h := HandleSubscription(Deps{Config: func() stack.Config { return cfg }, PortalBaseURL: func(*http.Request) string { return "https://example.org" }})
		r := httptest.NewRequest("GET", "/sub/private", nil)
		r.Header.Set("User-Agent", "ZedSecure")
		w := httptest.NewRecorder()
		h(w, r)
		if w.Code != 200 || w.Header().Get("Profile-Title") != "base64:"+base64.StdEncoding.EncodeToString([]byte("new")) || !strings.Contains(w.Header().Get("Content-Disposition"), "new.txt") {
			t.Fatal("incorrect profile name", w.Code)
		}
		if w.Header().Get("Subscription-Userinfo") != (UserInfo{TotalBytes: quota}).Header() {
			t.Fatal("changed limits")
		}
	}
}

func TestTimedSubscriptionName(t *testing.T) {
	t.Setenv("ZEROONE_BUNDLES", t.TempDir())
	cfg := stack.Config{}
	cfg.Xray.Users = []stack.User{{Email: "private-account", UUID: "fixture", SubToken: "example", Enabled: true, ServiceGB: 45, ServiceDays: 12, QuotaBytes: 45 << 30}}
	handler := HandleSubscription(Deps{Config: func() stack.Config { return cfg }, PortalBaseURL: func(*http.Request) string { return "https://example.org" }})
	for _, format := range []string{"base64", "sing-box", "clash"} {
		req := httptest.NewRequest("GET", "/sub/example?format="+format, nil)
		req.Header.Set("User-Agent", "ZedSecure")
		w := httptest.NewRecorder()
		handler(w, req)
		want := "base64:" + base64.StdEncoding.EncodeToString([]byte("45gb-12days"))
		if w.Code != 200 || w.Header().Get("Profile-Title") != want || !strings.Contains(w.Header().Get("Content-Disposition"), "45gb-12days.txt") {
			t.Fatalf("wrong title for %s: %v", format, w.Header())
		}
		if w.Header().Get("Subscription-Userinfo") != (UserInfo{TotalBytes: 45 << 30}).Header() {
			t.Fatal("quota changed")
		}
	}
}
