package subscription

import (
	"github.com/amirrezakm/zeroone/internal/links"
	"github.com/amirrezakm/zeroone/internal/stack"
	"net/url"
	"os"
	"strings"
)

// Reuse the account's existing WS identity on the two HTTPS routes served
// by the connector. Never use an unrelated client endpoint as a template.
func webAlternatives(cfg stack.Config, user stack.User, original []links.Link) []links.Link {
	host, _, ok := strings.Cut(os.Getenv("ZEROONE_MOBILE_ENDPOINT"), "=")
	if !ok || host == "" {
		return nil
	}
	if !user.Enabled || user.UUID == "" || user.BandwidthPort != 0 {
		return nil
	}
	for _, l := range original {
		v, e := url.Parse(l.URL)
		if e != nil || v.Scheme != "vless" || v.User == nil || v.User.Username() != user.UUID || v.Host != host+":443" {
			continue
		}
		q := v.Query()
		if q.Get("security") != "tls" || q.Get("type") != "ws" || q.Get("path") != "/connect" || q.Get("sni") != host || q.Get("host") != host {
			continue
		}
		q.Del("fp")
		v.RawQuery = q.Encode()
		v.Fragment = "VLESS WS HTTPS"
		out := []links.Link{{Name: v.Fragment, URL: v.String()}}
		in := cfg.Xray.Inbounds
		if in.VLESSXHTTPPort == 13002 && in.EffectiveVLESSXHTTPPath() == "/xhttp" && in.EffectiveVLESSXHTTPMode() == "auto" {
			q.Set("type", "xhttp")
			q.Set("path", "/xhttp")
			q.Set("mode", "auto")
			v.RawQuery = q.Encode()
			v.Fragment = "VLESS XHTTP Auto"
			out = append(out, links.Link{Name: v.Fragment, URL: v.String(), URIOnly: true})
		}
		return out
	}
	return nil
}
