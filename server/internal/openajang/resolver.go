package openajang

import (
	"bytes"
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
)

const (
	// AcceptHeader advertises OpenAjang JSON first, then JSON, Atom 1.0, and HTML.
	AcceptHeader = "application/vnd.openajang+json, application/json;q=0.9, application/atom+xml;q=0.8, text/html;q=0.7"
	// UserAgent identifies outbound OpenAjang resolver requests.
	UserAgent = "webDavao-Newsletter-Importer/1.0"
	// MaxJSONBodyBytes caps decompressed OpenAjang JSON event responses (1 MiB).
	MaxJSONBodyBytes = 1 << 20
	// MaxHTMLBodyBytes caps decompressed HTML discovery responses (2 MiB).
	MaxHTMLBodyBytes = 2 << 20
	// MaxAtomBodyBytes caps decompressed Atom 1.0 feed responses (2 MiB).
	MaxAtomBodyBytes = 2 << 20
	// MaxBodyBytes is the JSON document size cap (1 MiB).
	MaxBodyBytes = MaxJSONBodyBytes
	// RequestTimeout caps outbound OpenAjang fetch duration.
	RequestTimeout = 5 * time.Second
	// MaxRedirects caps redirect hops followed during fetch (OpenAjang 0.1 §8.3).
	MaxRedirects = 5

	// ResultKindEvent identifies a resolved single OpenAjang event.
	ResultKindEvent = "event"
	// ResultKindFeed identifies a resolved or discovered Atom 1.0 event feed.
	ResultKindFeed = "feed"
)

var (
	// ErrInvalidURL indicates a malformed or disallowed URL scheme/host/credentials.
	ErrInvalidURL = errors.New("invalid openajang url")
	// ErrBlockedAddress indicates the target resolved to a loopback, private, link-local, or reserved IP.
	ErrBlockedAddress = errors.New("target address is not allowed")
	// ErrInvalidDocument indicates the fetched payload is not a valid OpenAjang 0.1 document or Atom feed.
	ErrInvalidDocument = errors.New("invalid openajang event document")
	// ErrAmbiguousDiscovery indicates an HTML page advertised multiple distinct OpenAjang event documents.
	ErrAmbiguousDiscovery = errors.New("ambiguous openajang discovery")
	// ErrNoOpenAjangFound indicates no OpenAjang event document or Atom feed was discovered at the URL.
	ErrNoOpenAjangFound = errors.New("no openajang event or feed found")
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

// ResolveResult holds the outcome of resolving a user-supplied event, JSON, or Atom feed URL.
type ResolveResult struct {
	Kind            string          `json:"kind"`
	Event           *ResolvedEvent  `json:"event,omitempty"`
	Feed            *DiscoveredFeed `json:"feed,omitempty"`
	DiscoveredFeeds []FeedLink      `json:"discoveredFeeds,omitempty"`
	Warnings        []string        `json:"warnings,omitempty"`
	Provenance      Provenance      `json:"provenance"`
}

// ResolvedEvent holds prefilled issue_events fields imported from an OpenAjang 0.1 document.
type ResolvedEvent struct {
	Title           string   `json:"title"`
	URL             string   `json:"url"`
	WhenLabel       string   `json:"whenLabel"`
	LocationLabel   string   `json:"locationLabel"`
	Scope           string   `json:"scope"`
	Organizer       string   `json:"organizer"`
	Note            string   `json:"note"`
	OpenAjangURL    string   `json:"openajangUrl"`
	IcsURL          string   `json:"icsUrl,omitempty"`
	Status          string   `json:"status,omitempty"`
	StatusNote      string   `json:"statusNote,omitempty"`
	RegistrationURL string   `json:"registrationUrl,omitempty"`
	ImageURL        string   `json:"imageUrl,omitempty"`
	Tags            []string `json:"tags,omitempty"`
}

// DiscoveredFeed holds a parsed Atom 1.0 event feed and its entries.
type DiscoveredFeed struct {
	Title   string      `json:"title"`
	URL     string      `json:"url"`
	Entries []FeedEntry `json:"entries"`
}

// FeedEntry represents a single event entry inside an Atom 1.0 feed.
type FeedEntry struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	EventURL    string `json:"eventUrl,omitempty"`
	DocumentURL string `json:"documentUrl,omitempty"`
	UpdatedAt   string `json:"updatedAt,omitempty"`
	Summary     string `json:"summary,omitempty"`
}

// FeedLink represents an Atom feed advertised in an HTML page's <head>.
type FeedLink struct {
	Title string `json:"title,omitempty"`
	URL   string `json:"url"`
}

// Provenance records the URLs traversed while resolving an OpenAjang target.
type Provenance struct {
	SuppliedURL   string   `json:"suppliedUrl"`
	FinalURL      string   `json:"finalUrl"`
	DocumentURL   string   `json:"documentUrl,omitempty"`
	SourceHost    string   `json:"sourceHost"`
	RedirectChain []string `json:"redirectChain,omitempty"`
}

// Resolver fetches, discovers, and parses remote OpenAjang 0.1 event documents and Atom 1.0 feeds
// with strict SSRF protection.
type Resolver struct {
	AllowHTTP      bool
	Timeout        time.Duration
	LookupIP       func(ctx context.Context, host string) ([]net.IP, error)
	Client         *http.Client
	MaxRedirects   int
}

// NewResolver constructs a production SSRF-guarded OpenAjang 0.1 resolver.
func NewResolver() *Resolver {
	return &Resolver{
		AllowHTTP:    false,
		Timeout:      RequestTimeout,
		MaxRedirects: MaxRedirects,
	}
}

// IsBlockedIP reports whether ip belongs to loopback, private, link-local, CGNAT,
// multicast, unspecified, reserved, TEST-NET, NAT64, or cloud-metadata ranges.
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
	if v4 := ip.To4(); v4 != nil && v4[0] == 0 {
		return true
	}
	for _, n := range blockedCIDRs {
		if n.Contains(ip) {
			return true
		}
	}
	return false
}

func (r *Resolver) maxRedirects() int {
	if r.MaxRedirects > 0 {
		return r.MaxRedirects
	}
	return MaxRedirects
}

func (r *Resolver) timeout() time.Duration {
	if r.Timeout > 0 {
		return r.Timeout
	}
	return RequestTimeout
}

func (r *Resolver) validateTargetURL(ctx context.Context, rawURL string) (*url.URL, error) {
	if err := validateRawURLRef(rawURL); err != nil {
		return nil, err
	}
	u, err := url.Parse(rawURL)
	if err != nil || u.Host == "" || u.User != nil {
		return nil, fmt.Errorf("%w: enter a valid URL without credentials", ErrInvalidURL)
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "https" && !(r.AllowHTTP && scheme == "http") {
		return nil, fmt.Errorf("%w: only https:// URLs are allowed", ErrInvalidURL)
	}

	host := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(u.Hostname())), ".")
	if host == "" {
		return nil, fmt.Errorf("%w: missing hostname", ErrInvalidURL)
	}
	if !r.AllowHTTP && (host == "localhost" || strings.HasSuffix(host, ".local") || host == "metadata.google.internal") {
		return nil, fmt.Errorf("%w: hostname %q is not allowed", ErrBlockedAddress, host)
	}

	if ip := net.ParseIP(host); ip != nil {
		if IsBlockedIP(ip) && !r.AllowHTTP {
			return nil, fmt.Errorf("%w: address %s is not allowed", ErrBlockedAddress, ip.String())
		}
		if IsBlockedIP(ip) && r.AllowHTTP && !ip.IsLoopback() {
			return nil, fmt.Errorf("%w: address %s is not allowed", ErrBlockedAddress, ip.String())
		}
		return u, nil
	}

	lookup := r.LookupIP
	if lookup == nil {
		lookup = func(lctx context.Context, h string) ([]net.IP, error) {
			addrs, lerr := net.DefaultResolver.LookupIPAddr(lctx, h)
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

	ips, err := lookup(ctx, host)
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

func (r *Resolver) httpClient(redirectChain *[]string) *http.Client {
	if r.Client != nil {
		clone := *r.Client
		clone.Jar = nil
		origCheck := clone.CheckRedirect
		clone.CheckRedirect = func(req *http.Request, via []*http.Request) error {
			if err := r.checkRedirect(req, via, redirectChain); err != nil {
				return err
			}
			if origCheck != nil {
				return origCheck(req, via)
			}
			return nil
		}
		return &clone
	}

	timeout := r.timeout()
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
				if r.AllowHTTP && ip != nil && ip.IsLoopback() {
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
		Jar:       nil,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return r.checkRedirect(req, via, redirectChain)
		},
	}
}

func (r *Resolver) checkRedirect(req *http.Request, via []*http.Request, redirectChain *[]string) error {
	if len(via) > r.maxRedirects() {
		return fmt.Errorf("%w: exceeded %d redirects", ErrInvalidURL, r.maxRedirects())
	}
	if len(via) > 0 && via[len(via)-1].URL != nil {
		prevScheme := strings.ToLower(via[len(via)-1].URL.Scheme)
		nextScheme := strings.ToLower(req.URL.Scheme)
		if prevScheme == "https" && nextScheme == "http" {
			return fmt.Errorf("%w: redirect from https to http is not allowed", ErrInvalidURL)
		}
	}
	if req.Response != nil {
		rawLoc := req.Response.Header.Get("Location")
		if err := validateRawURLRef(rawLoc); err != nil {
			return fmt.Errorf("invalid redirect Location: %w", err)
		}
	}
	if _, err := r.validateTargetURL(req.Context(), req.URL.String()); err != nil {
		return err
	}
	if redirectChain != nil {
		*redirectChain = append(*redirectChain, req.URL.String())
	}
	return nil
}

type fetchedResource struct {
	Body        []byte
	ContentType string
	FinalURL    *url.URL
}

func (r *Resolver) fetch(ctx context.Context, rawURL string, maxBytes int64, redirectChain *[]string) (fetchedResource, error) {
	target, err := r.validateTargetURL(ctx, rawURL)
	if err != nil {
		return fetchedResource{}, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
	if err != nil {
		return fetchedResource{}, fmt.Errorf("%w: %v", ErrInvalidURL, err)
	}
	req.Header.Set("Accept", AcceptHeader)
	req.Header.Set("User-Agent", UserAgent)

	resp, err := r.httpClient(redirectChain).Do(req)
	if err != nil {
		return fetchedResource{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fetchedResource{}, fmt.Errorf("remote server returned HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if err != nil {
		return fetchedResource{}, fmt.Errorf("failed to read response body: %w", err)
	}
	if int64(len(body)) > maxBytes {
		return fetchedResource{}, fmt.Errorf("%w: response exceeds %d byte limit", ErrInvalidDocument, maxBytes)
	}

	finalURL := target
	if resp.Request != nil && resp.Request.URL != nil {
		finalURL = resp.Request.URL
	}

	return fetchedResource{
		Body:        body,
		ContentType: mediaTypeEssence(resp.Header.Get("Content-Type")),
		FinalURL:    finalURL,
	}, nil
}

// Resolve fetches rawURL, dispatches by Content-Type (OpenAjang JSON, HTML <head> discovery,
// or Atom 1.0 feed), and returns a ResolveResult with provenance and warnings.
func (r *Resolver) Resolve(ctx context.Context, rawURL string) (ResolveResult, error) {
	supplied := strings.TrimSpace(rawURL)
	if err := validateRawURLRef(supplied); err != nil {
		return ResolveResult{}, err
	}

	reqCtx, cancel := context.WithTimeout(ctx, r.timeout())
	defer cancel()

	var redirectChain []string
	// Fetch initial URL with HTML/Atom cap (2 MiB); enforce 1 MiB cap if JSON.
	res, err := r.fetch(reqCtx, supplied, MaxHTMLBodyBytes, &redirectChain)
	if err != nil {
		return ResolveResult{}, err
	}

	finalStr := res.FinalURL.String()
	host := strings.TrimSuffix(strings.ToLower(res.FinalURL.Hostname()), ".")
	prov := Provenance{
		SuppliedURL:   supplied,
		FinalURL:      finalStr,
		SourceHost:    host,
		RedirectChain: redirectChain,
	}

	switch {
	case isJSONMediaType(res.ContentType):
		if len(res.Body) > MaxJSONBodyBytes {
			return ResolveResult{}, fmt.Errorf("%w: openajang document exceeds 1 MiB limit", ErrInvalidDocument)
		}
		ev, warnings, err := ParseEventDocument(res.Body, finalStr)
		if err != nil {
			return ResolveResult{}, err
		}
		prov.DocumentURL = finalStr
		return ResolveResult{
			Kind:       ResultKindEvent,
			Event:      &ev,
			Warnings:   warnings,
			Provenance: prov,
		}, nil

	case res.ContentType == AtomEssence || ((res.ContentType == "application/xml" || res.ContentType == "text/xml") && looksLikeAtomFeed(res.Body)):
		feed, err := ParseAtomFeed(res.Body, finalStr)
		if err != nil {
			return ResolveResult{}, err
		}
		return ResolveResult{
			Kind:       ResultKindFeed,
			Feed:       feed,
			Provenance: prov,
		}, nil

	case res.ContentType == "text/html":
		disc, err := discoverHTML(res.Body, res.FinalURL)
		if err != nil {
			return ResolveResult{}, err
		}
		if len(disc.EventLinks) > 1 {
			return ResolveResult{}, fmt.Errorf("%w: page advertises %d distinct OpenAjang event documents", ErrAmbiguousDiscovery, len(disc.EventLinks))
		}
		if len(disc.EventLinks) == 1 {
			docTarget := disc.EventLinks[0]
			docRes, err := r.fetch(reqCtx, docTarget, MaxJSONBodyBytes, &redirectChain)
			if err != nil {
				return ResolveResult{}, err
			}
			prov.RedirectChain = redirectChain
			if !isJSONMediaType(docRes.ContentType) {
				return ResolveResult{}, fmt.Errorf("%w: discovered event link must return JSON (got %q)", ErrInvalidDocument, docRes.ContentType)
			}
			docFinalURL := docRes.FinalURL.String()
			ev, warnings, err := ParseEventDocument(docRes.Body, docFinalURL)
			if err != nil {
				return ResolveResult{}, err
			}
			if relWarn := checkDocumentRelationship(ev.URL, res.FinalURL, disc.CanonicalURL); relWarn != "" {
				warnings = append([]string{relWarn}, warnings...)
			}
			prov.DocumentURL = docFinalURL
			return ResolveResult{
				Kind:       ResultKindEvent,
				Event:      &ev,
				Warnings:   warnings,
				Provenance: prov,
			}, nil
		}

		// 0 event links — fall back to Atom feed autodiscovery (up to 5 candidates).
		if len(disc.FeedLinks) > 0 {
			var firstParsed *DiscoveredFeed
			var feedWarnings []string
			for _, fl := range disc.FeedLinks {
				fRes, ferr := r.fetch(reqCtx, fl.URL, MaxAtomBodyBytes, &redirectChain)
				if ferr != nil {
					feedWarnings = append(feedWarnings, fmt.Sprintf("Could not fetch discovered feed %s: %s", fl.URL, safeFeedWarningReason(ferr)))
					continue
				}
				if fRes.ContentType != AtomEssence && !((fRes.ContentType == "application/xml" || fRes.ContentType == "text/xml") && looksLikeAtomFeed(fRes.Body)) {
					feedWarnings = append(feedWarnings, fmt.Sprintf("Discovered feed %s returned unexpected Content-Type %q.", fl.URL, fRes.ContentType))
					continue
				}
				parsed, perr := ParseAtomFeed(fRes.Body, fRes.FinalURL.String())
				if perr != nil {
					feedWarnings = append(feedWarnings, fmt.Sprintf("Discovered feed %s failed validation.", fl.URL))
					continue
				}
				if feedHasOpenAjangEntries(parsed) {
					prov.RedirectChain = redirectChain
					return ResolveResult{
						Kind:            ResultKindFeed,
						Feed:            parsed,
						DiscoveredFeeds: disc.FeedLinks,
						Warnings:        feedWarnings,
						Provenance:      prov,
					}, nil
				}
				if firstParsed == nil {
					firstParsed = parsed
				}
			}
			prov.RedirectChain = redirectChain
			return ResolveResult{
				Kind:            ResultKindFeed,
				Feed:            firstParsed,
				DiscoveredFeeds: disc.FeedLinks,
				Warnings:        feedWarnings,
				Provenance:      prov,
			}, nil
		}

		return ResolveResult{}, fmt.Errorf("%w: no OpenAjang event document or Atom feed link found in page head", ErrNoOpenAjangFound)

	default:
		return ResolveResult{}, fmt.Errorf("%w: unsupported Content-Type %q", ErrInvalidDocument, res.ContentType)
	}
}

type rawOpenAjangDoc struct {
	OpenAjang  string `json:"openajang"`
	Type       string `json:"type"`
	Title      string `json:"title"`
	URL        string `json:"url"`
	Summary    string `json:"summary"`
	Status           string   `json:"status"`
	StatusNote       string   `json:"status_note"`
	StartsAt         string   `json:"starts_at"`
	EndsAt           string   `json:"ends_at"`
	TimeZone         string   `json:"time_zone"`
	PreviousStartsAt []string `json:"previous_starts_at"`
	Location   *struct {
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
	Registration *struct {
		URL string `json:"url"`
	} `json:"registration"`
	Image *struct {
		URL string `json:"url"`
	} `json:"image"`
	Tags []string `json:"tags"`
}

func safeFeedWarningReason(err error) string {
	switch {
	case errors.Is(err, ErrBlockedAddress):
		return "address is blocked"
	case errors.Is(err, ErrInvalidURL):
		return "invalid URL"
	case errors.Is(err, ErrInvalidDocument):
		return "invalid or oversized response"
	default:
		return "fetch failed"
	}
}

func checkNoDuplicateJSONKeys(dec *json.Decoder) error {
	tok, err := dec.Token()
	if err != nil {
		return err
	}
	return walkJSONToken(dec, tok)
}

func walkJSONToken(dec *json.Decoder, tok json.Token) error {
	delim, ok := tok.(json.Delim)
	if !ok {
		return nil
	}
	switch delim {
	case '{':
		seen := make(map[string]struct{})
		for dec.More() {
			keyTok, err := dec.Token()
			if err != nil {
				return err
			}
			key, ok := keyTok.(string)
			if !ok {
				return fmt.Errorf("expected string object key")
			}
			if _, dup := seen[key]; dup {
				return fmt.Errorf("duplicate JSON key %q", key)
			}
			seen[key] = struct{}{}
			valTok, err := dec.Token()
			if err != nil {
				return err
			}
			if err := walkJSONToken(dec, valTok); err != nil {
				return err
			}
		}
		// consume closing '}'
		_, err := dec.Token()
		return err
	case '[':
		for dec.More() {
			elemTok, err := dec.Token()
			if err != nil {
				return err
			}
			if err := walkJSONToken(dec, elemTok); err != nil {
				return err
			}
		}
		// consume closing ']'
		_, err := dec.Token()
		return err
	default:
		return nil
	}
}

// ParseEventDocument parses and validates exactly one OpenAjang 0.1 event JSON document
// with resilient lossless normalization before strict checks.
func ParseEventDocument(data []byte, sourceURL string) (ResolvedEvent, []string, error) {
	trimmedBytes := bytes.TrimSpace(data)
	if len(trimmedBytes) == 0 || trimmedBytes[0] != '{' {
		return ResolvedEvent{}, nil, fmt.Errorf("%w: expected a single JSON object", ErrInvalidDocument)
	}

	dupDec := json.NewDecoder(bytes.NewReader(trimmedBytes))
	if err := checkNoDuplicateJSONKeys(dupDec); err != nil {
		return ResolvedEvent{}, nil, fmt.Errorf("%w: invalid JSON", ErrInvalidDocument)
	}
	if _, err := dupDec.Token(); err != io.EOF {
		return ResolvedEvent{}, nil, fmt.Errorf("%w: expected exactly one JSON document", ErrInvalidDocument)
	}

	dec := json.NewDecoder(bytes.NewReader(trimmedBytes))
	var doc rawOpenAjangDoc
	if err := dec.Decode(&doc); err != nil {
		return ResolvedEvent{}, nil, fmt.Errorf("%w: invalid JSON", ErrInvalidDocument)
	}
	var trailing any
	if err := dec.Decode(&trailing); err != io.EOF {
		return ResolvedEvent{}, nil, fmt.Errorf("%w: expected exactly one JSON document", ErrInvalidDocument)
	}

	var warnings []string

	// Resilient lossless normalization before strict checks.
	version := strings.TrimSpace(doc.OpenAjang)
	if version != Version {
		return ResolvedEvent{}, nil, fmt.Errorf("%w: expected openajang version %q (got %q)", ErrInvalidDocument, Version, version)
	}

	docType := strings.ToLower(strings.TrimSpace(doc.Type))
	if doc.Type != "" && doc.Type != docType {
		warnings = append(warnings, fmt.Sprintf("Normalized type %q to %q.", doc.Type, docType))
	}
	if docType != "event" {
		return ResolvedEvent{}, nil, fmt.Errorf("%w: expected type \"event\"", ErrInvalidDocument)
	}

	title := strings.TrimSpace(doc.Title)
	if title == "" {
		return ResolvedEvent{}, nil, fmt.Errorf("%w: missing title", ErrInvalidDocument)
	}

	eventURL := strings.TrimSpace(doc.URL)
	if !isSafeAbsoluteHTTPURL(eventURL) {
		return ResolvedEvent{}, nil, fmt.Errorf("%w: missing or invalid url", ErrInvalidDocument)
	}

	startsAt := strings.TrimSpace(doc.StartsAt)
	if startsAt == "" {
		return ResolvedEvent{}, nil, fmt.Errorf("%w: missing starts_at", ErrInvalidDocument)
	}
	startTime, startDateOnly, ok := parseEventTimestamp(startsAt, strings.TrimSpace(doc.TimeZone))
	if !ok {
		return ResolvedEvent{}, nil, fmt.Errorf("%w: invalid starts_at timestamp %q", ErrInvalidDocument, startsAt)
	}

	tz := strings.TrimSpace(doc.TimeZone)
	if tz == "" {
		tz = "Asia/Manila"
	}
	whenLabel := formatEventWhenLabel(startTime, startDateOnly, tz)

	// Normalize optional empty fields.
	var strippedEmpty bool
	stripIfEmpty := func(raw string) string {
		if raw != "" && strings.TrimSpace(raw) == "" {
			strippedEmpty = true
			return ""
		}
		return strings.TrimSpace(raw)
	}

	status := strings.ToLower(stripIfEmpty(doc.Status))
	statusNote := stripIfEmpty(doc.StatusNote)
	summary := stripIfEmpty(doc.Summary)
	if strippedEmpty {
		warnings = append(warnings, "Removed whitespace-only optional fields.")
	}

	if status == "cancelled" || status == "postponed" {
		if statusNote != "" {
			warnings = append(warnings, fmt.Sprintf("Event is %s: %s", status, statusNote))
		} else {
			warnings = append(warnings, fmt.Sprintf("Event is %s.", status))
		}
	} else if status == "rescheduled" {
		prev := cleanPreviousStartsAt(doc.PreviousStartsAt)
		if len(prev) > 0 {
			warnings = append(warnings, fmt.Sprintf("Event was rescheduled (previous start: %s).", prev[0]))
		} else {
			warnings = append(warnings, "Event is marked rescheduled without previous_starts_at.")
		}
	}

	locationLabel := ""
	scope := "ph"
	if doc.Location != nil {
		locType := strings.ToLower(strings.TrimSpace(doc.Location.Type))
		var venueName, locality, region, country string
		if doc.Location.Physical != nil {
			venueName = strings.TrimSpace(doc.Location.Physical.Name)
			if doc.Location.Physical.Address != nil {
				locality = strings.TrimSpace(doc.Location.Physical.Address.Locality)
				region = strings.TrimSpace(doc.Location.Physical.Address.Region)
				rawCountry := strings.TrimSpace(doc.Location.Physical.Address.Country)
				country = normalizeISOCountry(rawCountry)
				if rawCountry != "" {
					if country == "" {
						warnings = append(warnings, fmt.Sprintf("Removed invalid country code %q.", rawCountry))
					} else if rawCountry != country {
						warnings = append(warnings, fmt.Sprintf("Normalized country code %q to %q.", rawCountry, country))
					}
				}
			}
		}

		platform := ""
		if doc.Location.Virtual != nil {
			platform = strings.TrimSpace(doc.Location.Virtual.Platform)
		}
		onlineLabel := "Online"
		if platform != "" {
			onlineLabel = "Online (" + platform + ")"
		}

		switch locType {
		case "virtual":
			scope = "online"
			locationLabel = onlineLabel
		case "hybrid":
			parts := make([]string, 0, 2)
			if venueName != "" {
				parts = append(parts, venueName)
			}
			if locality != "" && !strings.EqualFold(locality, venueName) {
				parts = append(parts, locality)
			}
			physLabel := strings.Join(parts, ", ")
			if physLabel == "" && region != "" {
				physLabel = region
			}
			if physLabel != "" {
				locationLabel = physLabel + " · " + onlineLabel
			} else {
				locationLabel = onlineLabel
			}
			scope = inferScope(locType, venueName, locality, region, country, title)
		default:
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

	regURL := ""
	if doc.Registration != nil {
		rawReg := strings.TrimSpace(doc.Registration.URL)
		if rawReg != "" {
			if isSafeAbsoluteHTTPURL(rawReg) {
				regURL = rawReg
			} else {
				warnings = append(warnings, "Removed invalid registration.url.")
			}
		}
	}

	imageURL := ""
	if doc.Image != nil {
		rawImg := strings.TrimSpace(doc.Image.URL)
		if rawImg != "" {
			if isSafeAbsoluteHTTPURL(rawImg) {
				imageURL = rawImg
			} else {
				warnings = append(warnings, "Removed invalid image.url.")
			}
		}
	}

	tags, tagWarn := dedupeTagsCaseFolded(doc.Tags)
	if tagWarn != "" {
		warnings = append(warnings, tagWarn)
	}

	note := summary
	if utf8.RuneCountInString(note) > 280 {
		runes := []rune(note)
		note = strings.TrimSpace(string(runes[:277])) + "..."
	}

	return ResolvedEvent{
		Title:           title,
		URL:             eventURL,
		WhenLabel:       whenLabel,
		LocationLabel:   locationLabel,
		Scope:           scope,
		Organizer:       organizer,
		Note:            note,
		OpenAjangURL:    strings.TrimSpace(sourceURL),
		Status:          status,
		StatusNote:      statusNote,
		RegistrationURL: regURL,
		ImageURL:        imageURL,
		Tags:            tags,
	}, warnings, nil
}

func dedupeTagsCaseFolded(tags []string) ([]string, string) {
	if len(tags) == 0 {
		return nil, ""
	}
	out := make([]string, 0, len(tags))
	seen := make(map[string]struct{}, len(tags))
	removedBlank := false
	removedDup := false
	for _, raw := range tags {
		t := oneLine(raw)
		if t == "" {
			removedBlank = true
			continue
		}
		key := strings.ToLower(t)
		if _, ok := seen[key]; ok {
			removedDup = true
			continue
		}
		seen[key] = struct{}{}
		out = append(out, t)
	}
	var notes []string
	if removedBlank {
		notes = append(notes, "Removed empty tags.")
	}
	if removedDup {
		notes = append(notes, "Removed duplicate tags (case-insensitive).")
	}
	if len(out) == 0 {
		return nil, strings.Join(notes, " ")
	}
	return out, strings.Join(notes, " ")
}

func isSafeAbsoluteHTTPURL(raw string) bool {
	if err := validateRawURLRef(raw); err != nil {
		return false
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.User != nil {
		return false
	}
	scheme := strings.ToLower(u.Scheme)
	return scheme == "http" || scheme == "https"
}

func parseEventTimestamp(raw, tz string) (t time.Time, dateOnly bool, ok bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return time.Time{}, false, false
	}
	if parsed, err := time.Parse(time.RFC3339Nano, trimmed); err == nil {
		return parsed, false, true
	}
	if parsed, err := time.Parse(time.RFC3339, trimmed); err == nil {
		return parsed, false, true
	}
	loc := time.UTC
	if tz != "" {
		if loaded, err := time.LoadLocation(tz); err == nil {
			loc = loaded
		}
	}
	if len(trimmed) == 10 {
		if parsed, err := time.ParseInLocation("2006-01-02", trimmed, loc); err == nil {
			return parsed, true, true
		}
	}
	return time.Time{}, false, false
}

func formatEventWhenLabel(t time.Time, dateOnly bool, tz string) string {
	if dateOnly {
		return t.Format("Mon, Jan 2, 2006")
	}
	if loc, err := time.LoadLocation(tz); err == nil {
		t = t.In(loc)
	}
	return t.Format("Mon, Jan 2, 2006 · 3:04 PM")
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
