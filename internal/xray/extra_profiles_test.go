package xray

import (
	"github.com/amirrezakm/zeroone/internal/links"
	"github.com/amirrezakm/zeroone/internal/stack"
	"os"
	"testing"
)

func TestIsolatedTestExit(t *testing.T) {
	path := t.TempDir() + "/profiles.json"
	if err := os.WriteFile(path, []byte(`{"AccountID":"chosen","Links":[{"Name":"test","URL":"test"}],"TestExit":{"UUID":"peer","Tag":"test-exit","Type":"vless-tcp"}}`), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ZEROONE_EXTRA_PROFILES", path)
	for _, tc := range []struct {
		id            string
		enabled, want bool
	}{{"chosen", true, true}, {"chosen", false, false}, {"other", true, false}} {
		u := stack.User{UUID: tc.id, Enabled: tc.enabled, Email: "sample"}
		var cfg stack.Config
		cfg.Xray.Users = []stack.User{u}
		cfg.Server.DisableLegacyDirectLinks = true
		if (len(links.VLESS(cfg, u)) == 1) != tc.want {
			t.Fatal("incorrect link visibility")
		}
		gen := Generate(cfg)
		found := false
		for _, in := range gen["inbounds"].([]Object) {
			if in["tag"] != "test-entry" {
				continue
			}
			found = true
			if in["listen"] != "127.0.0.1" || in["settings"].(Object)["clients"].([]Object)[0]["email"] != "sample" {
				t.Fatal("scope or stats mismatch")
			}
		}
		if found != tc.want {
			t.Fatal("incorrect listener visibility")
		}
		if found && gen["routing"].(Object)["rules"].([]Object)[0]["outboundTag"] != "test-exit" {
			t.Fatal("wrong route")
		}
	}
}
