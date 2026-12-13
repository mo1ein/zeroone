package links

import (
	"encoding/base64"
	"encoding/json"
	"net/url"
	"os"
	"strings"
)

// Labels distinguish routes that use the same exit.
// Use distinct protocol aliases to avoid collisions in selector-based clients.
func Labels(all []Link) {
	prefix := os.Getenv("ZEROONE_PROFILE_PREFIX")
	for i := range all {
		l := &all[i]
		var label string
		if raw, ok := strings.CutPrefix(l.URL, "vmess://"); ok {
			buf, e := base64.StdEncoding.DecodeString(raw)
			var vm map[string]any
			if e != nil || json.Unmarshal(buf, &vm) != nil {
				continue
			}
			label = prefix + "VMess WS"
			vm["ps"] = label
			data, _ := json.Marshal(vm)
			l.URL = "vmess://" + base64.StdEncoding.EncodeToString(data)
		} else {
			u, e := url.Parse(l.URL)
			if e != nil {
				continue
			}
			q := u.Query()
			switch u.Scheme {
			case "hysteria2":
				label = "Hysteria2"
				if u.Port() == "8449" {
					label = "Hysteria2 BBR"
				}
				if strings.Contains(l.Name, "HY2") {
					label = "HY2"
				}
			case "vless":
				switch q.Get("type") {
				case "ws":
					label = "VLESS WS"
					if u.Port() == "443" && q.Get("path") == "/connect" && strings.HasSuffix(l.Name, "WS HTTPS") {
						label = "VLESS WS HTTPS"
					}
					if q.Get("path") == "/alternate" {
						label = "VLESS WebSocket"
					}
					if strings.HasSuffix(l.Name, " CDN") {
						label += " CDN"
					}
					if u.Port() == "8443" && q.Get("alpn") == "http/1.1" {
						label += " TLS"
					}
				case "grpc":
					label = "VLESS gRPC"
				case "xhttp":
					label = "VLESS XHTTP " + q.Get("mode")
					if q.Get("mode") == "auto" {
						label = "VLESS XHTTP Auto"
					}
				default:
					label = "VLESS Vision"
				}
			case "tuic":
				label = "TUIC v5"
			case "anytls":
				label = "AnyTLS"
			case "ss":
				label = "Shadowsocks 2022"
			case "trojan":
				label = "Trojan TLS"
			default:
				continue
			}
			label = prefix + strings.TrimSpace(label)
			u.Fragment = label
			u.RawFragment = ""
			l.URL = u.String()
		}
		l.Name = label
		if l.SingBox != nil {
			l.SingBox["tag"] = label
		}
		if l.Clash != nil {
			l.Clash["name"] = label
		}
	}
}
