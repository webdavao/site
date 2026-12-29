package siteconfig

import (
	"net"
	"net/url"
	"os"
	"strings"

	"github.com/pocketbase/pocketbase/core"
)

const (
	DefaultOrigin     = "https://webdavao.org"
	BrandName         = "webDavao"
	NewsletterName    = "webDavao Newsletter"
	ICSProdID         = "-//webDavao//webdavao.org//EN"
	DefaultResendFrom = "webDavao Newsletter <newsletter@webdavao.org>"
)

// Config holds runtime environment and organization configuration.
type Config struct {
	Origin           string
	ContactEmail     string
	FacebookURL      string
	StateOfWebURL    string
	PWAPilipinasURL  string
	ResendAPIKey     string
	ResendAudienceID string
	ResendFrom       string
	AdminNotifyEmail string
}

// SiteInfo is the public subset of Config exposed to the web frontend.
type SiteInfo struct {
	Origin          string `json:"origin"`
	ContactEmail    string `json:"contactEmail"`
	FacebookURL     string `json:"facebookUrl"`
	StateOfWebURL   string `json:"stateOfWebUrl"`
	PWAPilipinasURL string `json:"pwaPilipinasUrl"`
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func normalizeOrigin(raw string) string {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimRight(raw, "/")
	if raw == "" {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil || (u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" || len(raw) > 512 {
		return ""
	}
	return u.Scheme + "://" + u.Host
}

func isLocalOrDefaultOrigin(origin string) bool {
	u, err := url.Parse(origin)
	if err != nil {
		return true
	}
	host := u.Hostname()
	if host == "" || host == "localhost" || host == "127.0.0.1" || host == "::1" {
		return true
	}
	if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
		return true
	}
	return false
}

// CanonicalOrigin resolves the canonical public origin from PUBLIC_ORIGIN,
// PocketBase's Meta.AppURL (when non-localhost), or DefaultOrigin.
func CanonicalOrigin(app core.App) string {
	if envOrigin := normalizeOrigin(os.Getenv("PUBLIC_ORIGIN")); envOrigin != "" {
		return envOrigin
	}
	if app != nil && app.Settings() != nil {
		if appURL := normalizeOrigin(app.Settings().Meta.AppURL); appURL != "" && !isLocalOrDefaultOrigin(appURL) {
			return appURL
		}
	}
	return DefaultOrigin
}

// AbsoluteURL joins origin and path into an absolute URL.
func AbsoluteURL(origin, path string) string {
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		return path
	}
	base := strings.TrimRight(strings.TrimSpace(origin), "/")
	if base == "" {
		base = DefaultOrigin
	}
	if path == "" {
		return base
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return base + path
}

// Load reads environment configuration and resolves the canonical origin from app.
func Load(app core.App) Config {
	contactEmail := envOr("CONTACT_EMAIL", "hello@webdavao.org")
	return Config{
		Origin:           CanonicalOrigin(app),
		ContactEmail:     contactEmail,
		FacebookURL:      envOr("FACEBOOK_URL", "https://www.facebook.com/webdavao"),
		StateOfWebURL:    envOr("STATE_OF_WEB_URL", "https://state.webdavao.org"),
		PWAPilipinasURL:  envOr("PWA_PILIPINAS_URL", "https://pwapilipinas.org"),
		ResendAPIKey:     strings.TrimSpace(os.Getenv("RESEND_API_KEY")),
		ResendAudienceID: strings.TrimSpace(os.Getenv("RESEND_AUDIENCE_ID")),
		ResendFrom:       envOr("RESEND_FROM", DefaultResendFrom),
		AdminNotifyEmail: envOr("ADMIN_NOTIFY_EMAIL", contactEmail),
	}
}
