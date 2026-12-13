package subscription

import (
	"github.com/amirrezakm/zeroone/internal/stack"
	"net/http/httptest"
	"net/url"
	"reflect"
	"testing"
)

func TestWebAndVPNHosts(t *testing.T) {
	t.Setenv("ZEROONE_PROFILE_PREFIX", "🇨🇦")
	t.Setenv("ZEROONE_DIRECT_DIAL", "1")
	t.Setenv("ZEROONE_BUNDLES", t.TempDir())
	t.Setenv("ZEROONE_MOBILE_ENDPOINT", "connect.example.org=192.0.2.1")
	t.Setenv("ZEROONE_MOBILE_WS", "sub.example.org=192.0.2.2")
	t.Setenv("ZEROONE_CELL_TLS", "192.0.2.3")
	cfg := stack.Config{}
	cfg.Server.DisableLegacyDirectLinks = true
	cfg.Server.ClientEndpoints = []stack.ClientEndpoint{{Name: "WS", Network: "ws", Host: "connect.example.org", Path: "/connect", Port: 443, TLS: true, Enabled: true}}
	u := stack.User{Enabled: true, UUID: "test-account"}
	for _, query := range []string{"", "?format=base64", "?mobile=1", "?mobile=irancell"} {
		all, mobile := selectedLinks(cfg, u, httptest.NewRequest("GET", "/sub/synthetic"+query, nil))
		n := 3
		if query == "?mobile=irancell" {
			n = 2
		}
		if !mobile || len(all) != n || all[0].Name != "🇨🇦VLESS WS TLS" {
			t.Fatal(query, len(all))
		}
		if n == 3 && !reflect.DeepEqual(all, PanelLinks(cfg, u)) {
			t.Fatal("panel and feed differ")
		}
		for i, l := range all {
			a, err := url.Parse(l.URL)
			if err != nil || a.User.Username() != u.UUID || a.Hostname() != []string{"192.0.2.3", "192.0.2.2", "192.0.2.1"}[i] || a.Query().Get("sni") != []string{"connect.example.org", "sub.example.org", "connect.example.org"}[i] {
				t.Fatal("wrong dial address, SNI or account")
			}
		}
	}
	u.Enabled = false
	if len(PanelLinks(cfg, u)) > 0 {
		t.Fatal("disabled user")
	}
}

func TestPanelLinksForDisabledUser(t *testing.T) {
	for _, mode := range []string{"0", "1"} {
		t.Setenv("ZEROONE_DIRECT_DIAL", mode)
		got := PanelLinks(stack.Config{}, stack.User{Email: "disabled", Enabled: false})
		if got == nil || len(got) != 0 {
			t.Errorf("direct dial %s: disabled account links must serialize as an empty array", mode)
		}
	}
}
