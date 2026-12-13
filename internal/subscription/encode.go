// Package subscription renders per-user subscription content in the
// formats VPN clients expect: a base64-encoded list of share URIs (the
// universal baseline), Clash YAML, and sing-box JSON.
//
// Content negotiation lives in the HTTP handler (server.go); the encoders
// here are pure functions over already-generated link lists so they're
// trivially testable.
package subscription

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/amirrezakm/zeroone/internal/links"
)

// Format names the wire format requested by the client.
type Format int

const (
	FormatBase64  Format = iota // base64(text/plain "vless://...\n...")
	FormatClash                 // YAML, proxies block + proxy-groups
	FormatSingBox               // JSON, outbounds array
)

// String returns the canonical name for logging/Content-Type negotiation.
func (f Format) String() string {
	switch f {
	case FormatClash:
		return "clash"
	case FormatSingBox:
		return "sing-box"
	default:
		return "base64"
	}
}

// ContentType returns the MIME type to return for this format.
func (f Format) ContentType() string {
	switch f {
	case FormatClash:
		return "application/x-yaml; charset=utf-8"
	case FormatSingBox:
		return "application/json; charset=utf-8"
	default:
		return "text/plain; charset=utf-8"
	}
}

// Encode serializes the given links into the requested format. Returns
// the body bytes and the Content-Type to set on the response.
func Encode(format Format, all []links.Link) ([]byte, string) {
	switch format {
	case FormatClash:
		return EncodeClash(all), format.ContentType()
	case FormatSingBox:
		return EncodeSingBox(all), format.ContentType()
	default:
		return EncodeBase64(all), format.ContentType()
	}
}

// EncodeBase64 returns "vless://...\nvless://...\n..." base64-encoded.
// This is what classic v2rayN / V2RayNG / Streisand expect. Modern clients
// (Hiddify, sing-box, NekoBox) also accept it as a fallback.
func EncodeBase64(all []links.Link) []byte {
	var buf strings.Builder
	for _, l := range all {
		buf.WriteString(l.URL)
		buf.WriteByte('\n')
	}
	// Standard padding-included base64; some clients reject URL-safe variant.
	enc := base64.StdEncoding.EncodeToString([]byte(buf.String()))
	return []byte(enc)
}

// EncodeClash renders a minimal Clash Meta / Mihomo YAML with a `proxies:`
// list and a single `proxy-groups:` selector named "ZeroOne" so the user
// can pick which edge they want. Each proxy entry is decoded from its share
// URI into Clash's native schema (vless, vless+reality, hysteria2).
//
// Only fields that meaningfully change client behavior are emitted. Clash
// Meta tolerates missing optional fields (it applies its own defaults),
// which keeps the YAML compact.
func EncodeClash(all []links.Link) []byte {
	var buf strings.Builder
	buf.WriteString("proxies:\n")
	names := make([]string, 0, len(all))
	for _, l := range all {
		if l.URIOnly {
			continue
		}
		if l.Clash != nil {
			if b, err := json.Marshal(l.Clash); err == nil {
				fmt.Fprintf(&buf, "  - %s\n", b)
				names = append(names, l.Name)
			}
			continue
		}
		p := parseLink(l.URL)
		if p == nil {
			continue
		}
		name := yamlString(l.Name)
		names = append(names, l.Name)
		fmt.Fprintf(&buf, "  - name: %s\n", name)
		if p.scheme == "hysteria2" {
			fmt.Fprintf(&buf, "    type: hysteria2\n")
			fmt.Fprintf(&buf, "    server: %s\n", yamlString(p.host))
			fmt.Fprintf(&buf, "    port: %d\n", p.port)
			fmt.Fprintf(&buf, "    password: %s\n", p.uuid)
			if p.sni != "" {
				fmt.Fprintf(&buf, "    sni: %s\n", yamlString(p.sni))
			}
			if p.upMbps != "" {
				fmt.Fprintf(&buf, "    up: %s\n", p.upMbps)
			}
			if p.downMbps != "" {
				fmt.Fprintf(&buf, "    down: %s\n", p.downMbps)
			}
			continue
		}
		fmt.Fprintf(&buf, "    type: vless\n")
		fmt.Fprintf(&buf, "    server: %s\n", yamlString(p.host))
		fmt.Fprintf(&buf, "    port: %d\n", p.port)
		fmt.Fprintf(&buf, "    uuid: %s\n", p.uuid)
		fmt.Fprintf(&buf, "    network: %s\n", clashNetwork(p.transport))
		fmt.Fprintf(&buf, "    udp: true\n")
		if p.tls {
			fmt.Fprintf(&buf, "    tls: true\n")
			if p.sni != "" {
				fmt.Fprintf(&buf, "    servername: %s\n", yamlString(p.sni))
			}
			if p.standardWS {
				buf.WriteString("    alpn: [http/1.1]\n")
			} else {
				fmt.Fprintf(&buf, "    client-fingerprint: %s\n", p.fingerprint())
			}
			if p.reality {
				fmt.Fprintf(&buf, "    reality-opts:\n")
				fmt.Fprintf(&buf, "      public-key: %s\n", yamlString(p.pbk))
				if p.sid != "" {
					fmt.Fprintf(&buf, "      short-id: %s\n", yamlString(p.sid))
				}
			}
			if p.flow != "" {
				fmt.Fprintf(&buf, "    flow: %s\n", p.flow)
			}
		}
		switch p.transport {
		case "ws":
			fmt.Fprintf(&buf, "    ws-opts:\n")
			fmt.Fprintf(&buf, "      path: %s\n", yamlString(p.path))
			if p.hostHeader != "" {
				fmt.Fprintf(&buf, "      headers:\n        Host: %s\n", yamlString(p.hostHeader))
			}
		case "xhttp", "splithttp":
			// Clash Meta calls xhttp "h2" + chunked or grpc — there is no
			// 1:1 mapping. Emit as h2 with a path (closest behavior for
			// the most common case). Older Clash builds will ignore the
			// entry, which is acceptable: xhttp users typically run
			// xray-core or sing-box where the base64/json formats apply.
			fmt.Fprintf(&buf, "    h2-opts:\n")
			fmt.Fprintf(&buf, "      path: %s\n", yamlString(p.path))
			if p.hostHeader != "" {
				fmt.Fprintf(&buf, "      host: [%s]\n", yamlString(p.hostHeader))
			}
		}
	}
	buf.WriteString("\nproxy-groups:\n")
	buf.WriteString("  - name: ZeroOne\n")
	buf.WriteString("    type: select\n")
	buf.WriteString("    proxies:\n")
	for _, n := range names {
		fmt.Fprintf(&buf, "      - %s\n", yamlString(n))
	}
	buf.WriteString("\nrules:\n")
	buf.WriteString("  - MATCH,ZeroOne\n")
	return []byte(buf.String())
}

// EncodeSingBox returns a sing-box config with outbounds for every link
// plus a `selector` outbound named "ZeroOne" wired as the default route.
// This is what Hiddify and modern sing-box clients prefer.
func EncodeSingBox(all []links.Link) []byte {
	return encodeSingBox(all, false)
}
func encodeSingBox(all []links.Link, mobile bool) []byte {
	outbounds := []map[string]any{}
	tags := []string{}
	for _, l := range all {
		if l.URIOnly {
			continue
		}
		if l.SingBox != nil {
			tags = append(tags, l.Name)
			outbounds = append(outbounds, l.SingBox)
			continue
		}
		p := parseLink(l.URL)
		if p == nil {
			continue
		}
		tags = append(tags, l.Name)
		if p.scheme == "hysteria2" {
			ob := map[string]any{
				"type":        "hysteria2",
				"tag":         l.Name,
				"server":      p.host,
				"server_port": p.port,
				"password":    p.uuid,
				"tls":         map[string]any{"enabled": true, "server_name": p.sni},
			}
			if n, err := strconv.Atoi(p.upMbps); err == nil && n > 0 {
				ob["up_mbps"] = n
			}
			if n, err := strconv.Atoi(p.downMbps); err == nil && n > 0 {
				ob["down_mbps"] = n
			}
			outbounds = append(outbounds, ob)
			continue
		}
		ob := map[string]any{
			"type":            "vless",
			"tag":             l.Name,
			"server":          p.host,
			"server_port":     p.port,
			"uuid":            p.uuid,
			"flow":            p.flow,
			"packet_encoding": "xudp",
		}
		switch p.transport {
		case "ws":
			ob["transport"] = map[string]any{
				"type":    "ws",
				"path":    p.path,
				"headers": headerMap(p.hostHeader),
			}
		case "xhttp", "splithttp":
			t := map[string]any{
				"type": "xhttp",
				"path": p.path,
			}
			if p.hostHeader != "" {
				t["host"] = []string{p.hostHeader}
			}
			if p.mode != "" {
				t["mode"] = p.mode
			}
			ob["transport"] = t
		}
		if p.tls {
			tls := map[string]any{
				"enabled":     true,
				"server_name": p.sni,
				"utls": map[string]any{
					"enabled":     true,
					"fingerprint": p.fingerprint(),
				},
			}
			if p.standardWS {
				delete(tls, "utls")
				tls["alpn"] = []string{"http/1.1"}
			}
			if p.reality {
				tls["reality"] = map[string]any{"enabled": true, "public_key": p.pbk, "short_id": p.sid}
			}
			ob["tls"] = tls
		}
		outbounds = append(outbounds, ob)
	}
	// Selector outbound = user-pickable group. Routes default to it.
	outbounds = append(outbounds,
		map[string]any{"type": "selector", "tag": "ZeroOne", "outbounds": tags, "default": defaultTag(tags)},
		map[string]any{"type": "direct", "tag": "direct"},
		map[string]any{"type": "block", "tag": "block"},
	)
	cfg := map[string]any{
		"outbounds": outbounds,
		"route": map[string]any{
			"rules":                 []map[string]any{{"protocol": "dns", "outbound": "direct"}},
			"final":                 "ZeroOne",
			"auto_detect_interface": true,
		},
	}
	// IP-based profiles have no hostname bootstrap dependency. The default
	// route should carry DNS traffic too, even on a broken mobile resolver.
	if mobile {
		delete(cfg["route"].(map[string]any), "rules")
	}
	b, _ := json.MarshalIndent(cfg, "", "  ")
	return b
}

// parsed holds the subset of share-URI fields the encoders care about.
type parsed struct {
	scheme     string // vless | hysteria2
	uuid       string // VLESS id, or the hysteria2 password
	host       string
	port       int
	transport  string // ws | xhttp | splithttp | tcp
	path       string
	hostHeader string
	sni        string
	tls        bool
	reality    bool
	mode       string
	flow       string
	fp         string
	standardWS bool
	pbk        string
	sid        string
	upMbps     string
	downMbps   string
}

func (p *parsed) fingerprint() string {
	if p.fp != "" {
		return p.fp
	}
	return "chrome"
}

// parseLink extracts the fields we need from a vless:// or hysteria2:// URL.
// Returns nil on parse failure rather than erroring — the caller skips
// malformed entries silently so one bad link doesn't poison the whole
// subscription.
func parseLink(raw string) *parsed {
	u, err := url.Parse(raw)
	if err != nil {
		return nil
	}
	if u.Scheme != "vless" && u.Scheme != "hysteria2" {
		return nil
	}
	portInt := 0
	if p := u.Port(); p != "" {
		portInt, _ = strconv.Atoi(p)
	}
	q := u.Query()
	p := &parsed{
		scheme: u.Scheme,
		uuid:   u.User.Username(),
		host:   u.Hostname(),
		port:   portInt,
		sni:    q.Get("sni"),
	}
	if u.Scheme == "hysteria2" {
		p.tls = true
		p.upMbps = q.Get("upmbps")
		p.downMbps = q.Get("downmbps")
		return p
	}
	tr := q.Get("type")
	if tr == "" {
		tr = "tcp"
	}
	p.transport = tr
	p.path = q.Get("path")
	p.hostHeader = q.Get("host")
	p.mode = q.Get("mode")
	p.flow = q.Get("flow")
	p.fp = q.Get("fp")
	p.standardWS = q.Get("type") == "ws" && u.Port() == "8443" && q.Get("alpn") == "http/1.1"
	if tr == "ws" && u.Port() == "443" && p.hostHeader == p.host && p.sni == p.host && p.path == "/connect" && p.fp == "" && q.Get("security") == "tls" {
		p.standardWS = true
	}
	p.pbk = q.Get("pbk")
	p.sid = q.Get("sid")
	switch q.Get("security") {
	case "tls":
		p.tls = true
	case "reality":
		p.tls = true
		p.reality = true
	}
	return p
}

// yamlString quotes a value if it contains characters that would confuse
// a YAML scalar parser (colons, leading/trailing whitespace, etc.). Keeps
// the output readable for safe values, safe for unsafe ones.
func yamlString(s string) string {
	if s == "" {
		return `""`
	}
	if strings.ContainsAny(s, ":#{}[]&*!|>'\"%@`,?\n\t") || strings.HasPrefix(s, "-") || strings.HasPrefix(s, " ") || strings.HasSuffix(s, " ") {
		return strconv.Quote(s)
	}
	return s
}

func clashNetwork(t string) string {
	switch t {
	case "ws":
		return "ws"
	case "xhttp", "splithttp":
		return "h2"
	default:
		return "tcp"
	}
}

func headerMap(host string) map[string]string {
	if host == "" {
		return map[string]string{}
	}
	return map[string]string{"Host": host}
}

func defaultTag(tags []string) string {
	if len(tags) == 0 {
		return ""
	}
	return tags[0]
}
