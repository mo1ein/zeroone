package subscription

import (
	"encoding/base64"
	"encoding/json"
	"maps"
	"net"
	"net/netip"
	"net/url"
	"os"
	"strings"

	"github.com/amirrezakm/zeroone/internal/links"
)

// Use only provisioned transports for the configured mobile entry point.
// Preserve the original Host and TLS name even when dialing the IP.
func mobileLinks(all []links.Link) []links.Link {
	host, addr, ok := strings.Cut(os.Getenv("ZEROONE_MOBILE_ENDPOINT"), "=")
	ip, err := netip.ParseAddr(addr)
	if !ok || host == "" || err != nil || !ip.Is4() {
		return nil
	}
	var out []links.Link
	for _, l := range all {
		l.Name = "Mobile " + l.Name
		if raw, vmess := strings.CutPrefix(l.URL, "vmess://"); vmess {
			b, err := base64.StdEncoding.DecodeString(raw)
			var obj map[string]any
			if err != nil || json.Unmarshal(b, &obj) != nil || obj["add"] != host || obj["sni"] != host || obj["host"] != host || obj["tls"] != "tls" {
				continue
			}
			obj["add"], obj["ps"] = addr, l.Name
			b, err = json.Marshal(obj)
			if err != nil {
				continue
			}
			l.URL = "vmess://" + base64.StdEncoding.EncodeToString(b)
		} else {
			u, err := url.Parse(l.URL)
			if err != nil || u.Hostname() != host || u.Port() == "" || u.User == nil {
				continue
			}
			q := u.Query()
			switch u.Scheme {
			case "vless", "trojan", "hysteria2", "tuic", "anytls":
				if q.Get("sni") != host {
					continue
				}
				if q.Get("type") == "ws" && q.Get("host") != host {
					continue
				}
			case "ss":
				if l.SingBox["type"] != "shadowsocks" {
					continue
				}
			default:
				continue
			}
			u.Host = net.JoinHostPort(ip.String(), u.Port())
			u.Fragment = l.Name
			l.URL = u.String()
		}
		if l.SingBox != nil {
			l.SingBox = maps.Clone(l.SingBox)
			l.SingBox["server"] = addr
			l.SingBox["tag"] = l.Name
		}
		if l.Clash != nil {
			l.Clash = maps.Clone(l.Clash)
			l.Clash["server"] = addr
			l.Clash["name"] = l.Name
		}
		out = append(out, l)
	}
	return out
}

// mobileEdge derives a second path only from a user's existing WS entry.
// The edge terminates TLS and forwards /connect to the same managed inbound.
func mobileEdge(all []links.Link) []links.Link {
	host, addr, ok := strings.Cut(os.Getenv("ZEROONE_MOBILE_WS"), "=")
	ip, err := netip.ParseAddr(addr)
	if !ok || host == "" || err != nil || !ip.Is4() {
		return nil
	}
	for _, l := range all {
		u, e := url.Parse(l.URL)
		if e != nil || u.Scheme != "vless" || u.Port() != "443" || u.User == nil {
			continue
		}
		q := u.Query()
		if q.Get("type") != "ws" || q.Get("path") != "/connect" || q.Get("security") != "tls" {
			continue
		}
		q.Set("host", host)
		q.Set("sni", host)
		u.Host = net.JoinHostPort(ip.String(), "443")
		u.RawQuery = q.Encode()
		u.Fragment = "VLESS WS CDN"
		return []links.Link{{Name: u.Fragment, URL: u.String()}}
	}
	return nil
}
