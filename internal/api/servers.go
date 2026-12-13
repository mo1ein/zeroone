package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/amirrezakm/zeroone/internal/stack"
)

type serverRecord struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Role    string `json:"role"`
	Country string `json:"country"`
}
type inventoryLink struct {
	Entry   string `json:"entry"`
	Exit    string `json:"exit"`
	Tunnel  string `json:"tunnel"`
	Address string `json:"address"`
	Port    int    `json:"port"`
}
type inventory struct {
	Servers []serverRecord  `json:"servers"`
	Links   []inventoryLink `json:"links"`
}
type linkView struct {
	Entry     string   `json:"entry"`
	Exit      string   `json:"exit"`
	Tunnel    string   `json:"tunnel"`
	Monitored bool     `json:"monitored"`
	Aliases   []string `json:"aliases"`
}

// Only display identifiers and known tags. Never return stack.Outbound
// (contains credentials) or copy inventory fields into the live stack.
func (s *Server) servers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	cfg, ok := s.currentConfig(w)
	if !ok {
		return
	}
	if !canReadTunnels(r, cfg.Panel) {
		s.fail(w, 401, errors.New("login required"))
		return
	}
	b, err := os.ReadFile(filepath.Join(filepath.Dir(s.configPath), "servers.json"))
	if errors.Is(err, os.ErrNotExist) {
		s.fail(w, 404, errors.New("place servers.json beside the panel configuration to import inventory"))
		return
	}
	var inv inventory
	if err != nil || json.Unmarshal(b, &inv) != nil {
		s.fail(w, 409, errors.New("cannot read server inventory"))
		return
	}
	roles := map[string]string{}
	for _, node := range inv.Servers {
		if strings.TrimSpace(node.ID) == "" || roles[node.ID] != "" || node.Name == "" || len(node.Country) != 2 || (node.Role != "entry" && node.Role != "exit") {
			s.fail(w, 409, errors.New("invalid server or duplicate ID"))
			return
		}
		roles[node.ID] = node.Role
	}
	monitored := map[string]bool{}
	for _, t := range cfg.Tunnels {
		monitored[t.Name] = true
	}
	views := []linkView{}
	seen := map[string]bool{}
	exits := map[string]bool{}
	byEntry := map[string]map[string]bool{}
	redundant := false
	for _, link := range inv.Links {
		address := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(link.Address), "."))
		if roles[link.Entry] != "entry" || roles[link.Exit] != "exit" || link.Tunnel == "" || seen[link.Tunnel] || address == "" || seen["host:"+address] || link.Port < 1 || link.Port > 65535 {
			s.fail(w, 409, errors.New("invalid link or ambiguous exit assignment"))
			return
		}
		seen[link.Tunnel] = true
		seen["host:"+address] = true
		v := linkView{link.Entry, link.Exit, link.Tunnel, monitored[link.Tunnel], []string{}}
		for _, route := range []stack.Outbound{cfg.Xray.Outbounds.Proxy, cfg.Xray.Outbounds.Fallback} {
			if strings.EqualFold(strings.TrimSuffix(route.Address, "."), address) && route.Port == link.Port && route.Tag != "" {
				v.Aliases = append(v.Aliases, route.Tag)
				exits[link.Exit] = true
				if byEntry[link.Entry] == nil {
					byEntry[link.Entry] = map[string]bool{}
				}
				byEntry[link.Entry][link.Exit] = true
				if len(byEntry[link.Entry]) > 1 {
					redundant = true
				}
			}
		}
		views = append(views, v)
	}
	s.write(w, map[string]any{"servers": inv.Servers, "links": views, "exit_count": len(exits), "redundant": redundant, "failover_enabled": cfg.Failover.Enabled})
}
