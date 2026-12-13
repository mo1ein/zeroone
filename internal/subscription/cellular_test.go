package subscription

import (
	"encoding/json"
	"github.com/amirrezakm/zeroone/internal/links"
	"strings"
	"testing"
)

func TestCellularRoutes(t *testing.T) {
	t.Setenv("ZEROONE_PROFILE_PREFIX", "🇨🇦")
	t.Setenv("ZEROONE_MOBILE_WS", "edge.example=192.0.2.7")
	t.Setenv("ZEROONE_CELL_EDGE", "192.0.2.6")
	t.Setenv("ZEROONE_CELL_TLS", "192.0.2.10")
	ws := func(path string) links.Link {
		return links.Link{URL: "vless://alice@192.0.2.3:443?security=tls&sni=connect.example&host=connect.example&type=ws&fp=chrome&path=" + path}
	}
	basic := cellularLinks([]links.Link{ws("/connect")})
	if len(basic) != 2 || strings.Contains(basic[1].URL, "alternate") {
		t.Fatal("basic account received a second exit")
	}
	full := cellularLinks([]links.Link{ws("/connect"), ws("/alternate")})
	links.Labels(full)
	names := map[string]bool{}
	for _, l := range full {
		if !strings.HasPrefix(l.Name, "🇨🇦") || names[l.Name] || !strings.Contains(l.URL, "alice@") {
			t.Fatal(l.Name)
		}
		names[l.Name] = true
	}
	if len(full) != 4 || !strings.Contains(full[0].URL, "@192.0.2.6:443") || strings.Contains(full[2].URL, "fp=") {
		t.Fatal(full)
	}
	var cfg struct{ Outbounds []map[string]any }
	if json.Unmarshal(encodeSingBox(full, true), &cfg) != nil {
		t.Fatal("invalid mobile config")
	}
	tls := cfg.Outbounds[2]["tls"].(map[string]any)
	if tls["utls"] != nil || tls["enabled"] != true || tls["server_name"] != "connect.example" {
		t.Fatal(tls)
	}
	if subscriptionBase("https://connect.example", "?mobile=irancell") != "https://edge.example" {
		t.Fatal("portal used blocked host")
	}
}
