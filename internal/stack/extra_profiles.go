package stack

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// ExtraProfiles associates provisioned adapters with a specific existing
// account. A deleted, disabled or re-keyed account cannot inherit its links.
type ExtraProfiles struct {
	AccountID string
	Links     []struct {
		Name, URL      string
		SingBox, Clash map[string]any
		URIOnly        bool
	}
	TestExit Outbound
}

func LoadExtraProfiles() ExtraProfiles {
	var p ExtraProfiles
	path := os.Getenv("ZEROONE_EXTRA_PROFILES")
	if path == "" {
		return p
	}
	b, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(b, &p) != nil {
		return ExtraProfiles{}
	}
	return p
}

func (p ExtraProfiles) ForUser(u User) ExtraProfiles {
	dir := os.Getenv("ZEROONE_BUNDLES")
	if dir == "" || (!u.FullBundle && p.AccountID != u.UUID) {
		return p
	}
	var assigned ExtraProfiles
	file := filepath.Join(dir, fmt.Sprintf("%x.json", sha256.Sum256([]byte(u.UUID))))
	if raw, e := os.ReadFile(file); e == nil && json.Unmarshal(raw, &assigned) == nil && assigned.AccountID == u.UUID {
		return assigned
	}
	return ExtraProfiles{}
}
func (p ExtraProfiles) Matches(u User) bool {
	limited := u.BandwidthPort > 0 && (u.DownloadMbps > 0 || u.UploadMbps > 0)
	return u.Enabled && p.AccountID != "" && u.UUID == p.AccountID && !limited
}
