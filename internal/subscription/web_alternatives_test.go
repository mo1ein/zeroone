package subscription

import (
	"encoding/json"
	"github.com/amirrezakm/zeroone/internal/stack"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestWebAlternatives(t *testing.T) {
	t.Setenv("ZEROONE_PROFILE_PREFIX", "🇨🇦")
	t.Setenv("ZEROONE_DIRECT_DIAL", "1")
	t.Setenv("ZEROONE_WEB_ALTERNATIVES", "1")
	t.Setenv("ZEROONE_BUNDLES", t.TempDir())
	t.Setenv("ZEROONE_MOBILE_ENDPOINT", "connect.example.org=192.0.2.1")
	t.Setenv("ZEROONE_MOBILE_WS", "sub.example.org=192.0.2.2")
	t.Setenv("ZEROONE_CELL_TLS", "192.0.2.3")
	cfg := stack.Config{}
	cfg.Server.DisableLegacyDirectLinks = true
	cfg.Server.ClientEndpoints = []stack.ClientEndpoint{{Name: "WS", Network: "ws", Host: "connect.example.org", Path: "/connect", Port: 443, TLS: true, Enabled: true}}
	cfg.Xray.Inbounds.VLESSXHTTPPort = 13002
	for _, id := range []string{"alice", "bob"} {
		user := stack.User{UUID: id, Enabled: true}
		for _, query := range []string{"", "?mobile=1", "?mobile=irancell"} {
			entries, _ := selectedLinks(cfg, user, httptest.NewRequest("GET", "/sub/synthetic"+query, nil))
			names := []string{"🇨🇦VLESS WS TLS", "🇨🇦VLESS WS HTTPS", "🇨🇦VLESS XHTTP Auto", "🇨🇦VLESS WS CDN", "🇨🇦VLESS WS"}
			if query == "?mobile=irancell" {
				names = names[:4]
			}
			if len(entries) != len(names) {
				t.Fatal("count", len(entries))
			}
			for i, e := range entries {
				v, err := url.Parse(e.URL)
				if err != nil || v.User.Username() != id || e.Name != names[i] || v.Fragment != names[i] || e.URIOnly != (i == 2) {
					t.Fatal("wrong label, format or ID", i, e.Name)
				}
			}
			var native struct {
				Outbounds []struct {
					TLS map[string]any `json:"tls"`
				} `json:"outbounds"`
			}
			if json.Unmarshal(encodeSingBox(entries, true), &native) != nil || len(native.Outbounds) < 2 || native.Outbounds[1].TLS["utls"] != nil || native.Outbounds[1].TLS["alpn"] == nil {
				t.Fatal("WS HTTPS requires native TLS")
			}
			if strings.Contains(string(encodeSingBox(entries, true)), "XHTTP Auto") || strings.Contains(string(EncodeClash(entries)), "XHTTP Auto") {
				t.Fatal("XHTTP leaked into native feed")
			}
		}
		user.Enabled = false
		if len(PanelLinks(cfg, user)) != 0 {
			t.Fatal("disabled user")
		}
	}
	t.Setenv("ZEROONE_PROFILE_PREFIX", "")
	if entries := PanelLinks(cfg, stack.User{UUID: "bob", Enabled: true}); len(entries) == 0 || entries[0].Name != "VLESS WS TLS" {
		t.Fatal("a default installation should not imply a particular exit country")
	}
	cfg.Xray.Inbounds.VLESSXHTTPPort = 0
	if len(PanelLinks(cfg, stack.User{UUID: "bob", Enabled: true})) != 4 {
		t.Fatal("unexpected XHTTP")
	}
}
