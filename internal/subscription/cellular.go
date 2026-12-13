package subscription

import (
	"github.com/amirrezakm/zeroone/internal/links"
	"net"
	"net/netip"
	"net/url"
	"os"
	"strings"
)

// Only offer a second exit when the account already has its authorized WS route.
// The mobile TLS listener uses the original SNI and a standard TLS client.
func cellularLinks(all []links.Link) []links.Link {
	edge := mobileEdge(all)
	host, _, ok := strings.Cut(os.Getenv("ZEROONE_MOBILE_WS"), "=")
	if !ok || host == "" || len(edge) == 0 {
		return edge
	}
	var primary, backup []links.Link
	for _, l := range all {
		u, err := url.Parse(l.URL)
		if err != nil || u.Scheme != "vless" || u.User == nil || u.Port() != "443" {
			continue
		}
		q := u.Query()
		if q.Get("type") != "ws" || q.Get("security") != "tls" || q.Get("sni") == "" || q.Get("host") != q.Get("sni") {
			continue
		}
		path := q.Get("path")
		if path != "/connect" && path != "/alternate" {
			continue
		}
		if path == "/alternate" {
			if ip, e := netip.ParseAddr(os.Getenv("ZEROONE_CELL_EDGE")); e == nil && ip.Is4() {
				v := *u
				qs := v.Query()
				qs.Set("sni", host)
				qs.Set("host", host)
				v.Host = net.JoinHostPort(ip.String(), "443")
				v.Fragment = "VLESS WebSocket CDN"
				v.RawQuery = qs.Encode()
				primary = append(primary, links.Link{Name: v.Fragment, URL: v.String()})
			}
		}
		if ip, e := netip.ParseAddr(os.Getenv("ZEROONE_CELL_TLS")); e == nil && ip.Is4() {
			u.Host = net.JoinHostPort(ip.String(), "8443")
			q.Del("fp")
			q.Set("alpn", "http/1.1")
			u.RawQuery = q.Encode()
			u.Fragment = "VLESS WS TLS"
			if path == "/alternate" {
				u.Fragment = "VLESS WebSocket TLS"
			}
			l = links.Link{Name: u.Fragment, URL: u.String()}
			if path == "/alternate" {
				backup = append([]links.Link{l}, backup...)
			} else {
				backup = append(backup, l)
			}
		}
	}
	return append(append(primary, edge...), backup...)
}

func subscriptionBase(rBase, query string) string {
	if strings.Contains(query, "mobile=") && os.Getenv("ZEROONE_CELL_EDGE") != "" {
		if h, _, ok := strings.Cut(os.Getenv("ZEROONE_MOBILE_WS"), "="); ok && h != "" {
			return "https://" + h
		}
	}
	return rBase
}
