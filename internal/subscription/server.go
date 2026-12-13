package subscription

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"html/template"
	"mime"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/amirrezakm/zeroone/internal/links"
	"github.com/amirrezakm/zeroone/internal/stack"
	"github.com/amirrezakm/zeroone/internal/usage"
)

// Deps lets the handler reach config + usage state without depending on
// the api package (avoids an import cycle — api imports us).
type Deps struct {
	Config        func() stack.Config
	LoadUsage     func() (usage.UserState, error)
	PortalBaseURL func(r *http.Request) string // e.g. "https://skhatar.runflare.run"
}

//go:embed portal.html
var portalHTML string

//go:embed qrcode.min.js
var qrcodeJS string

// qrLibMarker is the placeholder in portal.html where the vendored QR-code
// library is spliced in at startup.
const qrLibMarker = "<!-- qrcode-lib (injected at startup) -->"

// portalTmpl inlines the QR-code library into the page once, at startup.
// Keeping the library out of portal.html itself (the source only carries the
// marker comment above) means the .html file holds no inline JavaScript written
// as a Go-template action, so static analysers can parse the page's <script>
// blocks cleanly. qrcodeJS is a trusted, vendored asset that contains no
// template actions and no "</script" sequence, so this splice is safe.
var portalTmpl = template.Must(template.New("portal").Parse(
	strings.Replace(portalHTML, qrLibMarker, "<script>"+qrcodeJS+"</script>", 1),
))

// HandleSubscription is the GET /sub/{token} handler. It looks the user
// up by token, renders their links, and returns them in the format the
// client negotiated for via Accept / UA / ?format=.
func HandleSubscription(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := strings.TrimPrefix(r.URL.Path, "/sub/")
		token = strings.Trim(token, "/")
		cfg := d.Config()
		user, ok := cfg.UserBySubToken(token)
		if !ok {
			http.NotFound(w, r)
			return
		}

		all, mobile := selectedLinks(cfg, user, r)
		if mobile && len(all) == 0 {
			http.NotFound(w, r)
			return
		}
		format := NegotiateFormat(r)
		w.Header().Add("Vary", "Accept, Sec-Fetch-Dest, User-Agent")
		query := subscriptionQuery(r)
		if browserVisit(r) {
			renderPortal(w, r, d, user, token, all, query)
			return
		}
		var body []byte
		ct := format.ContentType()
		if mobile && format == FormatSingBox {
			body = encodeSingBox(all, true)
		} else {
			body, ct = Encode(format, all)
		}

		if os.Getenv("ZEROONE_BUNDLES") != "" {
			title := serviceTitle(user)
			switch format {
			case FormatSingBox:
				body = []byte(strings.ReplaceAll(string(body), `"ZeroOne"`, strconv.Quote(title)))
			case FormatClash:
				body = []byte(strings.ReplaceAll(strings.ReplaceAll(string(body), "  - name: ZeroOne\n", "  - name: "+strconv.Quote(title)+"\n"), "MATCH,ZeroOne", "MATCH,"+title))
			}
		}
		info := buildUserInfo(d, user)
		base := subscriptionBase(d.PortalBaseURL(r), query)
		WriteResponseHeaders(w.Header(), info, profileTitle(user), base+"/me/"+token+query, 24)
		w.Header().Set("Content-Type", ct)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		// Build the attachment filename from a sanitised email token so a
		// crafted address can't inject CR/LF or extra header parameters;
		// mime.FormatMediaType handles any remaining quoting.
		filename := safeAttachmentName(strings.ReplaceAll(profileTitle(user), " ", "")) + ".txt"
		w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": filename}))
		_, _ = w.Write(body)
	}
}

// HandlePortal serves the user-facing HTML page at /me/{token}.
func HandlePortal(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := strings.TrimPrefix(r.URL.Path, "/me/")
		token = strings.Trim(token, "/")
		cfg := d.Config()
		user, ok := cfg.UserBySubToken(token)
		if !ok {
			http.NotFound(w, r)
			return
		}
		all, mobile := selectedLinks(cfg, user, r)
		if mobile && len(all) == 0 {
			http.NotFound(w, r)
			return
		}
		renderPortal(w, r, d, user, token, all, subscriptionQuery(r))
	}
}

// Keep only the options that select a feed. Do not copy arbitrary browser
// query parameters into the QR code or into a client's saved profile.
func subscriptionQuery(r *http.Request) string {
	q := r.URL.Query()
	out := url.Values{}
	if v := q.Get("format"); v != "" {
		out.Set("format", v)
	}
	if v := q.Get("mobile"); v == "irancell" || v == "1" {
		out.Set("mobile", v)
	}
	if len(out) == 0 {
		return ""
	}
	return "?" + out.Encode()
}

// Browser navigations get the existing HTML portal. Non-navigation requests
// (including VPN refreshes with */*) retain their negotiated wire format.
func browserVisit(r *http.Request) bool {
	if r.URL.Query().Get("download") == "1" {
		return false
	}
	dest := r.Header.Get("Sec-Fetch-Dest")
	if dest != "" && dest != "document" {
		return false
	}
	for _, v := range strings.Split(r.Header.Get("Accept"), ",") {
		mt, params, err := mime.ParseMediaType(strings.TrimSpace(v))
		if q, ok := params["q"]; ok {
			weight, e := strconv.ParseFloat(q, 64)
			if e != nil || weight <= 0 {
				continue
			}
		}
		if err == nil && mt == "text/html" && (dest == "document" || strings.HasPrefix(r.UserAgent(), "Mozilla/")) {
			return true
		}
	}
	return false
}

func renderPortal(w http.ResponseWriter, r *http.Request, d Deps, user stack.User, token string, all []links.Link, query string) {
	info := buildUserInfo(d, user)
	data := portalData{
		Branded:         os.Getenv("ZEROONE_BUNDLES") != "",
		Email:           profileTitle(user),
		Token:           token,
		Enabled:         user.Enabled,
		BannedUntil:     user.BannedUntil,
		Quota:           user.QuotaBytes,
		DownloadMbps:    user.DownloadMbps,
		UploadMbps:      user.UploadMbps,
		Used:            info.UploadBytes + info.DownloadBytes,
		Upload:          info.UploadBytes,
		Download:        info.DownloadBytes,
		BaseURL:         d.PortalBaseURL(r),
		SubscriptionURL: subscriptionBase(d.PortalBaseURL(r), query) + "/sub/" + token + query,
		Links:           all,
	}
	// Serialize the portal data for the embedded
	// <script type="application/json"> block, which the page reads via
	// JSON.parse(el.textContent). encoding/json HTML-escapes the angle
	// brackets and ampersand to their \u00XX forms by default, so the
	// payload can never break out of the script element; template.JS then
	// emits that already-safe JSON verbatim. The value is parsed as data,
	// never eval'd, so this is XSS-safe.
	if b, err := json.Marshal(data); err == nil {
		data.AllJSON = template.JS(b)
	}
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("X-Frame-Options", "DENY")
	// The portal is fully self-contained: inline <style>, inline <script>
	// (incl. the vendored QR lib), a JSON data island, and a canvas QR.
	// It fetches nothing and embeds no external origins.
	h.Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src data:; connect-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'none'")
	_ = portalTmpl.Execute(w, data)
}

type portalData struct {
	Branded         bool
	Email           string
	Token           string
	Enabled         bool
	BannedUntil     int64
	Quota           int64
	DownloadMbps    int
	UploadMbps      int
	Used            int64
	Upload          int64
	Download        int64
	BaseURL         string
	SubscriptionURL string
	Links           []links.Link
	AllJSON         template.JS
}

// safeAttachmentName turns an arbitrary user label (typically an email
// address) into a filename token safe to embed in a Content-Disposition
// header. It keeps only [A-Za-z0-9._-]; every other byte — including CR, LF,
// quotes, semicolons, and path separators — becomes "_", which blocks header
// injection and path tricks. The result is trimmed of leading/trailing
// "._-", capped at 80 bytes, and falls back to "subscription" when nothing
// usable remains.
func safeAttachmentName(s string) string {
	var b strings.Builder
	for i := 0; i < len(s) && b.Len() < 80; i++ {
		c := s[i]
		switch {
		case c >= 'A' && c <= 'Z', c >= 'a' && c <= 'z', c >= '0' && c <= '9',
			c == '.', c == '_', c == '-':
			b.WriteByte(c)
		default:
			b.WriteByte('_')
		}
	}
	out := strings.Trim(b.String(), "._-")
	if out == "" {
		return "subscription"
	}
	return out
}

func buildUserInfo(d Deps, user stack.User) UserInfo {
	info := UserInfo{TotalBytes: user.QuotaBytes}
	if user.BannedUntil > 0 {
		info.ExpireUnix = user.BannedUntil
	}
	if d.LoadUsage != nil {
		if st, err := d.LoadUsage(); err == nil {
			if p, ok := st.Totals[user.Email]; ok {
				info.UploadBytes = p.Uplink
				info.DownloadBytes = p.Downlink
			}
		}
	}
	return info
}

// Keep timed plan labels. A manual subscription is identified by the
// panel name. Limits are supplied separately in subscription-userinfo.
// Native routing selectors stay independent of free-form account names.
func profileTitle(u stack.User) string {
	if u.ServiceDays == 0 && strings.TrimSpace(u.Email) != "" {
		return u.Email
	}
	return serviceTitle(u)
}

func serviceTitle(u stack.User) string {
	if os.Getenv("ZEROONE_BUNDLES") == "" {
		return u.Email
	}
	if u.ServiceGB > 0 && u.ServiceDays > 0 {
		return fmt.Sprintf("%dgb-%ddays", u.ServiceGB, u.ServiceDays)
	}
	if u.QuotaBytes == 0 {
		return "Unlimited - No expiry"
	}
	return fmt.Sprintf("%gGB - No expiry", float64(u.QuotaBytes)/(1<<30))
}

func selectedLinks(cfg stack.Config, user stack.User, r *http.Request) ([]links.Link, bool) {
	mode := r.URL.Query().Get("mobile")
	mobile := mode == "1" || mode == "irancell"
	if !mobile && !useDirectDial(user) {
		return links.VLESS(cfg, user), false
	}
	return publishedLinks(cfg, user, mode == "irancell"), true
}

// The panel and the subscription must use the same dial addresses when
// the web hostname is behind an HTTPS-only reverse proxy.
func PanelLinks(cfg stack.Config, user stack.User) []links.Link {
	var profiles []links.Link
	if useDirectDial(user) {
		profiles = publishedLinks(cfg, user, false)
	} else {
		profiles = links.VLESS(cfg, user)
	}
	// The panel expects an array even when no connection links are available.
	if profiles == nil {
		return []links.Link{}
	}
	return profiles
}

func useDirectDial(user stack.User) bool {
	return os.Getenv("ZEROONE_DIRECT_DIAL") == "1" && user.BandwidthPort == 0
}

func publishedLinks(cfg stack.Config, user stack.User, cellularOnly bool) []links.Link {
	if !user.Enabled {
		return nil
	}
	original := links.VLESS(cfg, user)
	all := mobileLinks(original)
	edge := cellularLinks(all)
	if os.Getenv("ZEROONE_DIRECT_DIAL") == "1" {
		for i, l := range edge {
			if l.Name == "VLESS WS TLS" {
				edge[0], edge[i] = edge[i], edge[0]
				break
			}
		}
	}
	if os.Getenv("ZEROONE_WEB_ALTERNATIVES") == "1" && useDirectDial(user) {
		extras := webAlternatives(cfg, user, original)
		// Keep the tested WS TLS entry first and the pinned CDN fallback last.
		if len(edge) > 0 && edge[0].Name == "VLESS WS TLS" {
			edge = append(edge[:1:1], append(extras, edge[1:]...)...)
		} else {
			edge = append(extras, edge...)
		}
	}
	if cellularOnly {
		all = edge
	} else {
		all = append(edge, all...)
	}
	if os.Getenv("ZEROONE_BUNDLES") != "" {
		links.Labels(all)
	}
	return all
}
