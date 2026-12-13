package subscription

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/amirrezakm/zeroone/internal/stack"
)

func TestMobileSubscription(t *testing.T) {
	t.Setenv("ZEROONE_MOBILE_ENDPOINT", "vpn.example.org=192.0.2.3")
	cfg := stack.Config{}
	cfg.Server.DisableLegacyDirectLinks = true
	cfg.Server.ClientEndpoints = []stack.ClientEndpoint{{Name: "WS", Network: "ws", Host: "vpn.example.org", Path: "/connect", Port: 443, TLS: true, Enabled: true}}
	cfg.Xray.Users = []stack.User{{Email: "alice", UUID: "alice-id", Enabled: true, SubToken: "test-key"}, {Email: "bob", UUID: "bob-id", Enabled: true, SubToken: "bob-key"}}
	handler := HandleSubscription(Deps{Config: func() stack.Config { return cfg }, PortalBaseURL: func(*http.Request) string { return "https://vpn.example.org" }})
	get := func(path string, code int) string {
		t.Helper()
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest("GET", "/sub/"+path, nil))
		if w.Code != code {
			t.Fatalf("status %d expected %d", w.Code, code)
		}
		if code != 200 {
			return ""
		}
		if w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("cacheable")
		}
		if strings.HasPrefix(w.Header().Get("Content-Type"), "text/plain") {
			b, e := base64.StdEncoding.DecodeString(w.Body.String())
			if e != nil {
				t.Fatal(e)
			}
			return string(b)
		}
		return w.Body.String()
	}
	normal := get("test-key", 200)
	mobile := get("test-key?mobile=1", 200)
	if !strings.Contains(mobile, "alice-id@192.0.2.3:443") || !strings.Contains(mobile, "sni=vpn.example.org") || !strings.Contains(mobile, "host=vpn.example.org") || strings.Contains(mobile, "bob-id") {
		t.Fatal("mobile address, TLS or account mismatch")
	}
	if !strings.Contains(normal, "alice-id@vpn.example.org:443") || normal != get("test-key", 200) {
		t.Fatal("normal subscription changed")
	}
	var data struct {
		Outbounds []map[string]any
		Route     struct{ Rules []map[string]any }
	}
	if err := json.Unmarshal([]byte(get("test-key?mobile=1&format=sing-box", 200)), &data); err != nil {
		t.Fatal(err)
	}
	if data.Outbounds[0]["server"] != "192.0.2.3" || len(data.Route.Rules) > 0 {
		t.Fatal("mobile DNS or server mismatch")
	}
	clash := get("test-key?mobile=1&format=clash", 200)
	if !strings.Contains(clash, "server: 192.0.2.3") || !strings.Contains(clash, "servername: vpn.example.org") {
		t.Fatal("clash mismatch")
	}
	t.Setenv("ZEROONE_MOBILE_WS", "edge.example.org=198.51.100.7")
	withEdge := get("test-key?mobile=1", 200)
	if !strings.HasPrefix(withEdge, "vless://alice-id@198.51.100.7:443?") || !strings.Contains(withEdge, "host=edge.example.org") || !strings.Contains(withEdge, "sni=edge.example.org") || !strings.HasSuffix(withEdge, mobile) {
		t.Fatal("missing TLS edge route or old profiles changed")
	}
	only := get("test-key?mobile=irancell", 200)
	if strings.Count(only, "vless://") != 1 || !strings.HasPrefix(withEdge, only) || get("test-key", 200) != normal {
		t.Fatal("unexpected fallback or changed default")
	}
	if strings.Contains(get("bob-key?mobile=irancell", 200), "alice-id") {
		t.Fatal("account leak")
	}
	get("bad-token?mobile=1", 404)
	get("bad-token?mobile=irancell", 404)
	cfg.Xray.Users[0].Enabled = false
	get("test-key?mobile=1", 404)
	get("test-key?mobile=irancell", 404)
}

func TestPortalNavigation(t *testing.T) {
	t.Setenv("ZEROONE_MOBILE_ENDPOINT", "vpn.example.org=192.0.2.3")
	t.Setenv("ZEROONE_MOBILE_WS", "edge.example.org=198.51.100.7")
	cfg := stack.Config{}
	cfg.Server.DisableLegacyDirectLinks = true
	cfg.Server.ClientEndpoints = []stack.ClientEndpoint{{Name: "WS", Network: "ws", Host: "vpn.example.org", Path: "/connect", Port: 443, TLS: true, Enabled: true}}
	cfg.Xray.Users = []stack.User{{Email: "alice", UUID: "alice-id", Enabled: true, SubToken: "test-key"}}
	d := Deps{Config: func() stack.Config { return cfg }, PortalBaseURL: func(*http.Request) string { return "https://edge.example.org" }}
	for _, tc := range []struct {
		path, dest, ua, accept string
		portal                 bool
	}{
		{"/sub/", "document", "Mozilla/5.0", "text/html,application/xhtml+xml,*/*", true},
		{"/sub/", "", "Mozilla/5.0", "text/html,*/*", true},
		{"/sub/", "", "v2rayNG", "*/*", false},
		{"/sub/", "", "Hiddify", "text/html,*/*", false},
		{"/sub/", "empty", "Mozilla/5.0", "text/html", false},
		{"/sub/", "document", "Mozilla/5.0", "text/html;q=0,*/*", false},
		{"/me/", "", "", "*/*", true},
	} {
		r := httptest.NewRequest("GET", tc.path+"test-key?format=base64&mobile=irancell&extra=ignore", nil)
		r.Header.Set("Accept", tc.accept)
		r.Header.Set("Sec-Fetch-Dest", tc.dest)
		r.Header.Set("User-Agent", tc.ua)
		w := httptest.NewRecorder()
		if tc.path == "/me/" {
			HandlePortal(d)(w, r)
		} else {
			HandleSubscription(d)(w, r)
		}
		if w.Code != 200 || !strings.Contains(w.Header().Get("Cache-Control"), "no-store") {
			t.Fatal("unusable or cacheable response")
		}
		if tc.portal {
			if w.Header().Get("Content-Disposition") != "" || !strings.HasPrefix(w.Header().Get("Content-Type"), "text/html") || !strings.Contains(w.Body.String(), `value="https://edge.example.org/sub/test-key?format=base64&amp;mobile=irancell"`) {
				t.Fatalf("portal URL failed for %+v", tc)
			}
		} else {
			b, err := base64.StdEncoding.DecodeString(w.Body.String())
			if err != nil || !strings.Contains(string(b), "alice-id@198.51.100.7:443") || strings.Contains(string(b), "@192.0.2.3:") {
				t.Fatalf("app refresh failed for %+v", tc)
			}
		}
	}
}
