package xray

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/amirrezakm/zeroone/internal/stack"
	"github.com/amirrezakm/zeroone/internal/usage"
)

type ServicePlan struct {
	Revision string            `json:"revision"`
	Changed  bool              `json:"changed"`
	Enabled  bool              `json:"enabled"`
	Changes  map[string]string `json:"changes"`
}

var ErrStale = errors.New("configuration changed; refresh the preview")

// Plan against the installed file. Rendering the whole desired stack here
// would silently commit unrelated pending removals and route edits.
func serviceConfig(cfg stack.Config, email string, raw []byte) (ServicePlan, []byte, error) {
	var p ServicePlan
	var u stack.User
	for _, candidate := range cfg.Xray.Users {
		if candidate.Email == email {
			if u.Email != "" {
				return p, nil, errors.New("duplicate service")
			}
			u = candidate
		}
	}
	if email == "" || u.UUID == "" {
		return p, nil, errors.New("unknown service")
	}
	if u.BandwidthPort != 0 || u.DownloadMbps != 0 || u.UploadMbps != 0 {
		return p, nil, errors.New("dedicated listeners require full review")
	}
	var doc Object
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	if !json.Valid(raw) || d.Decode(&doc) != nil {
		return p, nil, errors.New("invalid installed Xray configuration")
	}
	inbounds, _ := doc["inbounds"].([]any)
	p.Enabled = u.Enabled
	p.Changes = make(map[string]string)
	listeners := map[string]struct {
		port    int
		network string
	}{
		"vless-public":      {cfg.Xray.Inbounds.VLESSWSPort, "ws"},
		"vless-xhttp-local": {cfg.Xray.Inbounds.VLESSXHTTPPort, "xhttp"},
	}
	for _, item := range inbounds {
		in, _ := item.(Object)
		tag, _ := in["tag"].(string)
		expected, shared := listeners[tag]
		stream, _ := in["streamSettings"].(Object)
		settings, _ := in["settings"].(Object)
		clients, ok := settings["clients"].([]any)
		if shared && (!ok || in["protocol"] != "vless" || stream["network"] != expected.network || expected.port <= 0 || in["port"] != json.Number(fmt.Sprint(expected.port)) || p.Changes[tag] != "") {
			return p, nil, fmt.Errorf("check listener %s before deployment", tag)
		}
		index := -1
		for i, c := range clients {
			client, _ := c.(Object)
			id, _ := client["id"].(string)
			owner, _ := client["email"].(string)
			if shared && (id == "" || owner == "") {
				return p, nil, errors.New("unmanaged client on shared listener")
			}
			if owner != email && !strings.EqualFold(id, u.UUID) {
				continue
			}
			if !shared || owner != email || index >= 0 {
				return p, nil, errors.New("conflicting identity; review listeners")
			}
			index = i
		}
		if !shared {
			continue
		}
		action := "unchanged"
		switch {
		case index < 0 && u.Enabled:
			settings["clients"] = append(clients, Object{"email": email, "id": u.UUID})
			action = "add"
		case index >= 0 && !u.Enabled:
			settings["clients"] = append(clients[:index], clients[index+1:]...)
			action = "remove"
		case index >= 0 && clients[index].(Object)["id"] != u.UUID:
			clients[index].(Object)["id"] = u.UUID
			action = "update"
		}
		p.Changes[tag] = action
		p.Changed = p.Changed || action != "unchanged"
	}
	if len(p.Changes) != len(listeners) {
		return p, nil, errors.New("missing shared listener")
	}
	h := sha256.New()
	h.Write(raw)
	_ = json.NewEncoder(h).Encode(u)
	p.Revision = fmt.Sprintf("%x", h.Sum(nil))
	out, err := json.MarshalIndent(doc, "", "  ")
	return p, append(out, '\n'), err
}

func (m Manager) Service(ctx context.Context, cfg stack.Config, email, revision string) (ServicePlan, error) {
	applyMu.Lock()
	defer applyMu.Unlock()
	path := cfg.Server.XrayConfigPath
	old, err := os.ReadFile(path)
	if err != nil {
		return ServicePlan{}, errors.New("cannot read installed Xray configuration")
	}
	p, next, err := serviceConfig(cfg, email, old)
	if err != nil || revision == "" {
		return p, err
	}
	if revision != p.Revision {
		return p, ErrStale
	}
	if !p.Changed {
		return p, nil
	}
	if err := m.Validate(ctx, cfg, next); err != nil {
		return p, errors.New("candidate configuration rejected by Xray")
	}
	dir := cfg.Server.BackupDir
	if dir == "" {
		dir = filepath.Join(filepath.Dir(path), "backups")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return p, err
	}
	backup, err := os.MkdirTemp(dir, "service-")
	if err != nil {
		return p, err
	}
	if err := os.WriteFile(filepath.Join(backup, "config.json"), old, 0600); err != nil {
		return p, err
	}
	port := cfg.Xray.APIPort
	if port == 0 {
		port = 10085
	}
	stats := func(ctx context.Context) (map[string]usage.Pair, error) {
		return usage.QueryBinary(ctx, m.Runner, resolveBinary(cfg), fmt.Sprintf("127.0.0.1:%d", port))
	}
	err = usage.WithRestart(cfg.Server.UserUsagePath, func() (map[string]usage.Pair, error) { return stats(ctx) }, func() (bool, error) {
		if err := ctx.Err(); err != nil {
			return false, err
		}
		if err := replaceServiceFile(path, old, next); err != nil {
			return false, err
		}
		if err := m.restartService(ctx, stats); err != nil {
			if restoreErr := replaceServiceFile(path, next, old); restoreErr != nil {
				return false, fmt.Errorf("failed to restart Xray, rollback blocked (%w), reconcile from %s", restoreErr, backup)
			}
			if err := m.restartService(ctx, stats); err != nil {
				return false, errors.New("previous file restored, Xray recovery unconfirmed; check service")
			}
			return true, errors.New("failed to restart Xray, previous configuration restored")
		}
		return true, nil
	})
	return p, err
}

func replaceServiceFile(path string, expected, data []byte) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".service-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(f.Name()) }()
	defer f.Close()
	if err = f.Chmod(info.Mode().Perm()); err != nil {
		return err
	}
	if _, err = f.Write(data); err != nil {
		return err
	}
	if err = f.Sync(); err != nil {
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	current, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(current, expected) {
		return ErrStale
	}
	return os.Rename(f.Name(), path)
}

// Finish a committed change or recovery even if the operator closes the browser.
func (m Manager) restartService(parent context.Context, stats func(context.Context) (map[string]usage.Pair, error)) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(parent), 25*time.Second)
	defer cancel()
	if err := activeRestarter.Restart(ctx, m.Runner); err != nil {
		return err
	}
	// The child supervisor may return before the replacement is ready.
	for {
		if _, err := stats(ctx); err == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(200 * time.Millisecond):
		}
	}
}
