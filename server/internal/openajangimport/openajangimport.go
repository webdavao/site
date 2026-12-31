package openajangimport

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/webdavao/site/server/internal/issuedoc"
	"github.com/webdavao/site/server/internal/timeutil"
)

const (
	// MaxBodyBytes caps OpenAjang JSON downloads (1 MiB).
	MaxBodyBytes = 1 << 20
	// RequestTimeout caps outbound OpenAjang fetch duration.
	RequestTimeout = 5 * time.Second
	// MaxRedirects caps redirect hops followed during fetch.
	MaxRedirects = 3
)

var (
	// ErrInvalidURL indicates a malformed or disallowed URL scheme/host.
	ErrInvalidURL = errors.New("invalid openajang url")
	// ErrBlockedAddress indicates the target resolved to a loopback, private, link-local, or reserved IP.
	ErrBlockedAddress = errors.New("target address is not allowed")
	// ErrInvalidDocument indicates the fetched payload is not a valid OpenAjang 0.1 event document.
	ErrInvalidDocument = errors.New("invalid openajang event document")
)

var blockedCIDRs = []*net.IPNet{
	mustParseCIDR("100.64.0.0/10"),   // RFC 6598 CGNAT
	mustParseCIDR("192.0.0.0/24"),   // IETF protocol assignments
	mustParseCIDR("192.0.2.0/24"),   // TEST-NET-1
	mustParseCIDR("198.18.0.0/15"),  // Benchmarking
	mustParseCIDR("198.51.100.0/24"), // TEST-NET-2
	mustParseCIDR("203.0.113.0/24"), // TEST-NET-3
	mustParseCIDR("240.0.0.0/4"),    // Reserved for future use
	mustParseCIDR("100::/64"),       // Discard-only IPv6
	mustParseCIDR("64:ff9b::/96"),   // NAT64 well-known prefix (embeds IPv4)
	mustParseCIDR("64:ff9b:1::/48"), // NAT64 local-use prefix
}

func mustParseCIDR(s string) *net.IPNet {
	_, n, err := net.ParseCIDR(s)
	if err != nil {
		panic(err)
	}
	return n
}

// DraftEvent holds prefilled issue_events fields imported from an OpenAjang 0.1 document.
type DraftEvent struct {
	Title         string `json:"title"`
	URL           string `json:"url"`
	WhenLabel     string `json:"whenLabel"`
	LocationLabel string `json:"locationLabel"`
	Scope         string `json:"scope"`
	Organizer     string `json:"organizer"`
	Note          string `json:"note"`
	OpenAjangURL  string `json:"openajangUrl"`
	IcsURL        string `json:"icsUrl,omitempty"`
}

// Importer fetches and parses remote OpenAjang 0.1 event JSON documents with SSRF protection.
type Importer struct {
	AllowHTTP bool
	Timeout   time.Duration
	Resolver  func(ctx context.Context, host string) ([]net.IP, error)
	Client    *http.Client
}

// NewImporter constructs a production SSRF-guarded OpenAjang importer.
func NewImporter() *Importer {
	return &Importer{
		AllowHTTP: false,
		Timeout:   RequestTimeout,
	}
}

// IsBlockedIP reports whether ip belongs to loopback, private, link-local, CGNAT,
// multicast, unspecified, or cloud-metadata ranges.
func IsBlockedIP(ip net.IP) bool {
	if ip == nil {
		return true
	}
	if v4 := ip.To4(); v4 != nil {
		ip = v4
	}
	if ip.IsLoopback() ||
		ip.IsPrivate() ||
		ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() ||
		ip.IsMulticast() ||
		ip.IsUnspecified() ||
		ip.IsInterfaceLocalMulticast() {
		return true
	}
	if v4 := ip.To4(); v4 != nil {
		if v4[0] == 0 {
			return true
		}
	}
	for _, n := range blockedCIDRs {
		if n.Contains(ip) {
			return true
		}
	}
	return false
}

func (imp *Importer) validateTargetURL(ctx context.Context, rawURL string) (*url.URL, error) {
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" || len(trimmed) > 2048 || strings.ContainsAny(trimmed, " \t\r\n") {
		return nil, fmt.Errorf("%w: enter a valid URL", ErrInvalidURL)
	}
	u, err := url.Parse(trimmed)
	if err != nil || u.Host == "" || u.User != nil {
		return nil, fmt.Errorf("%w: enter a valid URL without credentials", ErrInvalidURL)
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "https" && !(imp.AllowHTTP && scheme == "http") {
		return nil, fmt.Errorf("%w: only https:// URLs are allowed", ErrInvalidURL)
	}

	host := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(u.Hostname())), ".")
	if host == "" {
		return nil, fmt.Errorf("%w: missing hostname", ErrInvalidURL)
	}
	if !imp.AllowHTTP && (host == "localhost" || strings.HasSuffix(host, ".local") || host == "metadata.google.internal") {
		return nil, fmt.Errorf("%w: hostname %q is not allowed", ErrBlockedAddress, host)
	}

	if ip := net.ParseIP(host); ip != nil {
		if IsBlockedIP(ip) && !imp.AllowHTTP {
			return nil, fmt.Errorf("%w: address %s is not allowed", ErrBlockedAddress, ip.String())
		}
		if IsBlockedIP(ip) && imp.AllowHTTP && !ip.IsLoopback() {
			return nil, fmt.Errorf("%w: address %s is not allowed", ErrBlockedAddress, ip.String())
		}
		return u, nil
	}

	resolve := imp.Resolver
	if resolve == nil {
		resolve = func(rctx context.Context, h string) ([]net.IP, error) {
			addrs, lerr := net.DefaultResolver.LookupIPAddr(rctx, h)
			if lerr != nil {
				return nil, lerr
			}
			ips := make([]net.IP, 0, len(addrs))
			for _, a := range addrs {
				ips = append(ips, a.IP)
			}
			return ips, nil
		}
	}

	ips, err := resolve(ctx, host)
	if err != nil || len(ips) == 0 {
		return nil, fmt.Errorf("%w: could not resolve host %q", ErrInvalidURL, host)
	}
	for _, ip := range ips {
		if IsBlockedIP(ip) {
			return nil, fmt.Errorf("%w: host %q resolved to blocked address", ErrBlockedAddress, host)
		}
	}
	return u, nil
}

func (imp *Importer) httpClient() *http.Client {
	if imp.Client != nil {
		return imp.Client
	}
	timeout := imp.Timeout
	if timeout <= 0 {
		timeout = RequestTimeout
	}

	dialer := &net.Dialer{
		Timeout:   timeout,
		KeepAlive: 15 * time.Second,
		Control: func(network, address string, _ syscall.RawConn) error {
			host, _, err := net.SplitHostPort(address)
			if err != nil {
				return fmt.Errorf("%w: invalid dial address", ErrBlockedAddress)
			}
			ip := net.ParseIP(host)
			if ip == nil || IsBlockedIP(ip) {
				if imp.AllowHTTP && ip != nil && ip.IsLoopback() {
					return nil
				}
				return fmt.Errorf("%w: dial to %s blocked", ErrBlockedAddress, host)
			}
			return nil
		},
	}

	transport := &http.Transport{
		Proxy:                 nil,
		DialContext:           dialer.DialContext,
		ForceAttemptHTTP2:     true,
		TLSHandshakeTimeout:   timeout,
		ResponseHeaderTimeout: timeout,
		MaxIdleConns:          4,
		IdleConnTimeout:       30 * time.Second,
	}

	return &http.Client{
		Timeout:   timeout,
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= MaxRedirects {
				return errors.New("too many redirects")
			}
			_, err := imp.validateTargetURL(req.Context(), req.URL.String())
			return err
		},
	}
}

// Import fetches rawURL, validates it against OpenAjang 0.1 event fields, and returns prefilled draft fields.
func (imp *Importer) Import(ctx context.Context, rawURL string) (DraftEvent, error) {
	timeout := imp.Timeout
	if timeout <= 0 {
		timeout = RequestTimeout
	}
	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	target, err := imp.validateTargetURL(reqCtx, rawURL)
	if err != nil {
		return DraftEvent{}, err
	}

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, target.String(), nil)
	if err != nil {
		return DraftEvent{}, fmt.Errorf("%w: %v", ErrInvalidURL, err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "webDavao-Newsletter-Importer/1.0")

	resp, err := imp.httpClient().Do(req)
	if err != nil {
		return DraftEvent{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return DraftEvent{}, fmt.Errorf("remote server returned HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, MaxBodyBytes+1))
	if err != nil {
		return DraftEvent{}, fmt.Errorf("failed to read response body: %w", err)
	}
	if len(body) > MaxBodyBytes {
		return DraftEvent{}, errors.New("openajang document exceeds 1 MiB limit")
	}

	finalURL := target.String()
	if resp.Request != nil && resp.Request.URL != nil {
		finalURL = resp.Request.URL.String()
	}
	return ParseDocument(body, finalURL)
}

type rawOpenAjangDoc struct {
	Type        string `json:"type"`
	Title       string `json:"title"`
	URL         string `json:"url"`
	Summary     string `json:"summary"`
	StartsAt    string `json:"starts_at"`
	EndsAt      string `json:"ends_at"`
	TimeZone    string `json:"time_zone"`
	IcsURL      string `json:"ics_url"`
	Location    *struct {
		Type     string `json:"type"`
		Physical *struct {
			Name    string `json:"name"`
			Address *struct {
				Locality string `json:"locality"`
				Region   string `json:"region"`
				Country  string `json:"country"`
			} `json:"address"`
		} `json:"physical"`
		Virtual *struct {
			Platform string `json:"platform"`
		} `json:"virtual"`
	} `json:"location"`
	Organizer *struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"organizer"`
}

// ParseDocument validates OpenAjang 0.1 JSON bytes and maps them into DraftEvent fields.
func ParseDocument(data []byte, sourceURL string) (DraftEvent, error) {
	var doc rawOpenAjangDoc
	if err := json.Unmarshal(data, &doc); err != nil {
		return DraftEvent{}, fmt.Errorf("%w: invalid JSON", ErrInvalidDocument)
	}
	if strings.ToLower(strings.TrimSpace(doc.Type)) != "event" {
		return DraftEvent{}, fmt.Errorf("%w: expected type \"event\"", ErrInvalidDocument)
	}
	title := strings.TrimSpace(doc.Title)
	if title == "" {
		return DraftEvent{}, fmt.Errorf("%w: missing title", ErrInvalidDocument)
	}
	eventURL := strings.TrimSpace(doc.URL)
	if !issuedoc.IsSafeHTTPURL(eventURL) {
		return DraftEvent{}, fmt.Errorf("%w: missing or invalid url", ErrInvalidDocument)
	}
	startsAt := strings.TrimSpace(doc.StartsAt)
	if startsAt == "" {
		return DraftEvent{}, fmt.Errorf("%w: missing starts_at", ErrInvalidDocument)
	}

	tz := strings.TrimSpace(doc.TimeZone)
	if tz == "" {
		tz = "Asia/Manila"
	}
	whenLabel := startsAt
	if t, ok := timeutil.ParseIssueTimestamp(startsAt, tz); ok {
		if len(startsAt) == 10 {
			whenLabel = t.Format("Mon, Jan 2, 2006")
		} else {
			if loc, err := time.LoadLocation(tz); err == nil {
				t = t.In(loc)
			}
			whenLabel = t.Format("Mon, Jan 2, 2006 · 3:04 PM")
		}
	}

	locationLabel := ""
	scope := "ph"
	if doc.Location != nil {
		locType := strings.ToLower(strings.TrimSpace(doc.Location.Type))
		var locality, region, country, venueName string
		if doc.Location.Physical != nil {
			venueName = strings.TrimSpace(doc.Location.Physical.Name)
			if doc.Location.Physical.Address != nil {
				locality = strings.TrimSpace(doc.Location.Physical.Address.Locality)
				region = strings.TrimSpace(doc.Location.Physical.Address.Region)
				country = strings.TrimSpace(doc.Location.Physical.Address.Country)
			}
		}
		if locType == "virtual" {
			scope = "online"
			locationLabel = "Online"
			if doc.Location.Virtual != nil && strings.TrimSpace(doc.Location.Virtual.Platform) != "" {
				locationLabel = "Online (" + strings.TrimSpace(doc.Location.Virtual.Platform) + ")"
			}
		} else {
			parts := make([]string, 0, 2)
			if venueName != "" {
				parts = append(parts, venueName)
			}
			if locality != "" && !strings.EqualFold(locality, venueName) {
				parts = append(parts, locality)
			}
			locationLabel = strings.Join(parts, ", ")
			if locationLabel == "" && region != "" {
				locationLabel = region
			}
			scope = inferScope(locType, venueName, locality, region, country, title)
		}
	} else {
		scope = inferScope("", "", "", "", "", title)
	}

	organizer := ""
	if doc.Organizer != nil {
		organizer = strings.TrimSpace(doc.Organizer.Name)
	}

	icsURL := strings.TrimSpace(doc.IcsURL)
	if icsURL != "" && !issuedoc.IsSafeHTTPURL(icsURL) {
		icsURL = ""
	}

	note := strings.TrimSpace(doc.Summary)
	if utf8.RuneCountInString(note) > 280 {
		runes := []rune(note)
		note = strings.TrimSpace(string(runes[:277])) + "..."
	}

	return DraftEvent{
		Title:         title,
		URL:           eventURL,
		WhenLabel:     whenLabel,
		LocationLabel: locationLabel,
		Scope:         scope,
		Organizer:     organizer,
		Note:          note,
		OpenAjangURL:  strings.TrimSpace(sourceURL),
		IcsURL:        icsURL,
	}, nil
}

func inferScope(locType, venueName, locality, region, country, title string) string {
	if locType == "virtual" {
		return "online"
	}
	combined := strings.ToLower(strings.Join([]string{venueName, locality, region, country, title}, " "))
	if strings.Contains(combined, "davao") {
		return "davao"
	}
	if strings.Contains(combined, "online") || strings.Contains(combined, "virtual") || strings.Contains(combined, "zoom") {
		return "online"
	}
	return "ph"
}
