package openajang

import (
	"bytes"
	"fmt"
	"net/url"
	"strings"

	"golang.org/x/net/html"
)

const (
	// AtomEssence is the bare media type for Atom 1.0 feeds.
	AtomEssence = "application/atom+xml"
	// MaxAtomFeedCandidates caps Atom feed links discovered from HTML <head>.
	MaxAtomFeedCandidates = 5
	// MaxRawURLLength caps raw URL strings accepted by discovery and redirect checks.
	MaxRawURLLength = 2048
)

// htmlDiscovery holds links extracted from an HTML document's <head>.
type htmlDiscovery struct {
	EventLinks    []string
	FeedLinks     []FeedLink
	CanonicalURL  string // non-empty only when exactly one distinct valid canonical URL exists
	CanonicalSeen int
}

// mediaTypeEssence returns the lowercased media type without parameters.
func mediaTypeEssence(raw string) string {
	base, _, _ := strings.Cut(raw, ";")
	return strings.ToLower(strings.TrimSpace(base))
}

func isJSONMediaType(essence string) bool {
	return essence == MediaType || essence == "application/json"
}

func hasRelToken(rel, target string) bool {
	for _, tok := range strings.FieldsFunc(rel, isASCIIWhitespace) {
		if strings.EqualFold(tok, target) {
			return true
		}
	}
	return false
}

func isASCIIWhitespace(r rune) bool {
	return r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == '\f'
}

func hasRawWhitespaceOrControl(s string) bool {
	for i := 0; i < len(s); i++ {
		b := s[i]
		if b <= 0x20 || b == 0x7f {
			return true
		}
	}
	return false
}

func hasMalformedPercentEscape(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] != '%' {
			continue
		}
		if i+2 >= len(s) || !isHexDigit(s[i+1]) || !isHexDigit(s[i+2]) {
			return true
		}
		i += 2
	}
	return false
}

func isHexDigit(b byte) bool {
	return (b >= '0' && b <= '9') || (b >= 'a' && b <= 'f') || (b >= 'A' && b <= 'F')
}

func splitAuthority(rest string) string {
	end := len(rest)
	for i := 0; i < len(rest); i++ {
		switch rest[i] {
		case '/', '?', '#':
			end = i
			return rest[:end]
		}
	}
	return rest[:end]
}

// extractRawScheme returns the lowercased scheme prefix if raw begins with a URI scheme.
func extractRawScheme(raw string) (scheme string, after string, ok bool) {
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		if c == ':' {
			if i == 0 {
				return "", "", false
			}
			return strings.ToLower(raw[:i]), raw[i+1:], true
		}
		if c == '/' || c == '?' || c == '#' {
			return "", "", false
		}
		isAlpha := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
		isDigit := c >= '0' && c <= '9'
		if i == 0 {
			if !isAlpha {
				return "", "", false
			}
		} else if !isAlpha && !isDigit && c != '+' && c != '-' && c != '.' {
			return "", "", false
		}
	}
	return "", "", false
}

// validateRawURLRef validates a raw URL reference (from Location headers, HTML <link href>,
// or Atom <link href>) BEFORE resolution against any base URL.
// It rejects empty values, raw whitespace/controls, malformed percent escapes,
// credentials including empty userinfo (e.g. https://@host, //@host, ///@host),
// backslashes in authority, and non-HTTP(S) schemes.
func validateRawURLRef(raw string) error {
	if raw == "" {
		return fmt.Errorf("%w: empty URL reference", ErrInvalidURL)
	}
	if len(raw) > MaxRawURLLength {
		return fmt.Errorf("%w: URL reference exceeds %d bytes", ErrInvalidURL, MaxRawURLLength)
	}
	if hasRawWhitespaceOrControl(raw) {
		return fmt.Errorf("%w: URL reference contains whitespace or control characters", ErrInvalidURL)
	}
	if hasMalformedPercentEscape(raw) {
		return fmt.Errorf("%w: URL reference contains malformed percent escape", ErrInvalidURL)
	}

	// Reject ///@host and deeper leading-slash authority confusion.
	if strings.HasPrefix(raw, "///") {
		trimmedSlashes := strings.TrimLeft(raw, "/")
		auth := splitAuthority(trimmedSlashes)
		if strings.Contains(auth, "@") {
			return fmt.Errorf("%w: URL reference must not contain credentials or userinfo", ErrInvalidURL)
		}
	}

	if scheme, after, hasScheme := extractRawScheme(raw); hasScheme {
		if scheme != "http" && scheme != "https" {
			return fmt.Errorf("%w: unsupported scheme %q", ErrInvalidURL, scheme)
		}
		if !strings.HasPrefix(after, "//") {
			return fmt.Errorf("%w: %s URL must include authority", ErrInvalidURL, scheme)
		}
		auth := splitAuthority(after[2:])
		if auth == "" {
			return fmt.Errorf("%w: missing host", ErrInvalidURL)
		}
		if strings.Contains(auth, "@") {
			return fmt.Errorf("%w: URL reference must not contain credentials or userinfo", ErrInvalidURL)
		}
		if strings.Contains(auth, `\`) {
			return fmt.Errorf("%w: URL authority must not contain backslashes", ErrInvalidURL)
		}
	} else if strings.HasPrefix(raw, "//") {
		auth := splitAuthority(raw[2:])
		if auth == "" {
			return fmt.Errorf("%w: missing host", ErrInvalidURL)
		}
		if strings.Contains(auth, "@") {
			return fmt.Errorf("%w: URL reference must not contain credentials or userinfo", ErrInvalidURL)
		}
		if strings.Contains(auth, `\`) {
			return fmt.Errorf("%w: URL authority must not contain backslashes", ErrInvalidURL)
		}
	}

	parsed, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("%w: malformed URL reference", ErrInvalidURL)
	}
	if parsed.User != nil {
		return fmt.Errorf("%w: URL reference must not contain credentials or userinfo", ErrInvalidURL)
	}
	return nil
}

// resolveAndNormalizeRef validates rawRef, resolves it against baseURL, and returns
// its OpenAjang 0.1 normalized form (lowercase scheme/host, default ports removed,
// dot segments incl. %2e/%2e%2e resolved, "/" for empty path, fragment removed,
// query order/path case/scheme/trailing slash preserved).
func resolveAndNormalizeRef(baseURL *url.URL, rawRef string) (string, error) {
	if err := validateRawURLRef(rawRef); err != nil {
		return "", err
	}
	ref, err := url.Parse(rawRef)
	if err != nil {
		return "", fmt.Errorf("%w: malformed URL reference", ErrInvalidURL)
	}
	if ref.User != nil {
		return "", fmt.Errorf("%w: URL reference must not contain credentials or userinfo", ErrInvalidURL)
	}
	resolved := baseURL.ResolveReference(ref)
	return normalizeDiscoveryURL(resolved)
}

// normalizeDiscoveryURL normalizes an absolute HTTP(S) URL for OpenAjang 0.1 discovery comparison.
func normalizeDiscoveryURL(u *url.URL) (string, error) {
	if u == nil {
		return "", fmt.Errorf("%w: nil URL", ErrInvalidURL)
	}
	if u.User != nil {
		return "", fmt.Errorf("%w: URL must not contain credentials or userinfo", ErrInvalidURL)
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return "", fmt.Errorf("%w: unsupported scheme %q", ErrInvalidURL, scheme)
	}
	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	if host == "" {
		return "", fmt.Errorf("%w: missing hostname", ErrInvalidURL)
	}
	port := u.Port()
	if (scheme == "http" && port == "80") || (scheme == "https" && port == "443") {
		port = ""
	}
	authority := host
	if strings.Contains(host, ":") {
		authority = "[" + host + "]"
	}
	if port != "" {
		authority += ":" + port
	}

	normPath := normalizeDotSegments(u.EscapedPath())
	var b strings.Builder
	b.Grow(len(scheme) + 3 + len(authority) + len(normPath) + len(u.RawQuery) + 1)
	b.WriteString(scheme)
	b.WriteString("://")
	b.WriteString(authority)
	b.WriteString(normPath)
	if u.RawQuery != "" {
		b.WriteByte('?')
		b.WriteString(u.RawQuery)
	}
	return b.String(), nil
}

func isSingleDotSegment(seg string) bool {
	return seg == "." || strings.EqualFold(seg, "%2e")
}

func isDoubleDotSegment(seg string) bool {
	lower := strings.ToLower(seg)
	return lower == ".." || lower == ".%2e" || lower == "%2e." || lower == "%2e%2e"
}

// normalizeDotSegments resolves "." and ".." segments (including percent-encoded %2e/%2e%2e)
// while preserving path case, trailing slashes, other percent-escapes, and returning "/" for empty paths.
func normalizeDotSegments(escapedPath string) string {
	if escapedPath == "" {
		return "/"
	}
	if !strings.HasPrefix(escapedPath, "/") {
		escapedPath = "/" + escapedPath
	}
	parts := strings.Split(escapedPath, "/")
	stack := make([]string, 0, len(parts))
	trailingSlash := false

	for i := 1; i < len(parts); i++ {
		seg := parts[i]
		isLast := i == len(parts)-1
		if isLast {
			switch {
			case seg == "":
				trailingSlash = true
			case isSingleDotSegment(seg):
				trailingSlash = true
			case isDoubleDotSegment(seg):
				if len(stack) > 0 {
					stack = stack[:len(stack)-1]
				}
				trailingSlash = true
			default:
				stack = append(stack, seg)
				trailingSlash = false
			}
		} else {
			switch {
			case isSingleDotSegment(seg):
				continue
			case isDoubleDotSegment(seg):
				if len(stack) > 0 {
					stack = stack[:len(stack)-1]
				}
			default:
				stack = append(stack, seg)
			}
		}
	}

	if len(stack) == 0 {
		return "/"
	}
	var b strings.Builder
	for _, seg := range stack {
		b.WriteByte('/')
		b.WriteString(seg)
	}
	if trailingSlash {
		b.WriteByte('/')
	}
	return b.String()
}

// discoverHTML extracts OpenAjang event JSON links, Atom feed links, and canonical links
// from an HTML5 document's <head> element ONLY (including implicit <head>).
// It ignores <body>, <template>, and <base> elements.
func discoverHTML(htmlBytes []byte, finalURL *url.URL) (htmlDiscovery, error) {
	doc, err := html.Parse(bytes.NewReader(htmlBytes))
	if err != nil {
		return htmlDiscovery{}, fmt.Errorf("%w: failed to parse HTML", ErrInvalidDocument)
	}
	head := findHTMLHead(doc)
	if head == nil {
		return htmlDiscovery{}, nil
	}

	var out htmlDiscovery
	seenEvents := make(map[string]struct{})
	seenFeeds := make(map[string]struct{})
	seenCanonicals := make(map[string]struct{})
	var canonicals []string

	var walkErr error
	var walk func(n *html.Node)
	walk = func(n *html.Node) {
		if walkErr != nil || n == nil {
			return
		}
		if n.Type == html.ElementNode && n.Namespace == "" {
			if n.Data == "template" || n.Data == "body" || n.Data == "base" {
				return
			}
			if n.Data == "link" {
				rel, hasRel := attrValue(n, "rel")
				href, hasHref := attrValue(n, "href")
				typ, _ := attrValue(n, "type")
				title, _ := attrValue(n, "title")

				if hasRel && hasHref && href != "" {
					essence := mediaTypeEssence(typ)
					if hasRelToken(rel, "alternate") && essence == MediaType {
						norm, err := resolveAndNormalizeRef(finalURL, href)
						if err != nil {
							walkErr = err
							return
						}
						if _, dup := seenEvents[norm]; !dup {
							seenEvents[norm] = struct{}{}
							out.EventLinks = append(out.EventLinks, norm)
						}
					} else if hasRelToken(rel, "alternate") && essence == AtomEssence {
						norm, err := resolveAndNormalizeRef(finalURL, href)
						if err != nil {
							walkErr = err
							return
						}
						if _, dup := seenFeeds[norm]; !dup && len(out.FeedLinks) < MaxAtomFeedCandidates {
							seenFeeds[norm] = struct{}{}
							out.FeedLinks = append(out.FeedLinks, FeedLink{
								Title: strings.TrimSpace(title),
								URL:   norm,
							})
						}
					}

					if hasRelToken(rel, "canonical") {
						if norm, err := resolveAndNormalizeRef(finalURL, href); err == nil {
							if _, dup := seenCanonicals[norm]; !dup {
								seenCanonicals[norm] = struct{}{}
								canonicals = append(canonicals, norm)
							}
						}
					}
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
			if walkErr != nil {
				return
			}
		}
	}

	for c := head.FirstChild; c != nil; c = c.NextSibling {
		walk(c)
		if walkErr != nil {
			return htmlDiscovery{}, walkErr
		}
	}

	out.CanonicalSeen = len(canonicals)
	if len(canonicals) == 1 {
		out.CanonicalURL = canonicals[0]
	}
	return out, nil
}

func findHTMLHead(doc *html.Node) *html.Node {
	for c := doc.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && c.Namespace == "" && c.Data == "html" {
			for hc := c.FirstChild; hc != nil; hc = hc.NextSibling {
				if hc.Type == html.ElementNode && hc.Namespace == "" && hc.Data == "head" {
					return hc
				}
			}
		}
	}
	return nil
}

func attrValue(n *html.Node, key string) (string, bool) {
	for _, a := range n.Attr {
		if a.Namespace == "" && strings.EqualFold(a.Key, key) {
			return a.Val, true
		}
	}
	return "", false
}

// checkDocumentRelationship compares doc.url against the final fetched HTML URL and
// optional unambiguous canonical URL, returning a warning when neither matches.
func checkDocumentRelationship(docURL string, finalHTMLURL *url.URL, canonicalURL string) string {
	parsedDoc, err := url.Parse(docURL)
	if err != nil {
		return fmt.Sprintf("Event document url (%s) could not be normalized for page comparison.", docURL)
	}
	docNorm, err := normalizeDiscoveryURL(parsedDoc)
	if err != nil {
		return fmt.Sprintf("Event document url (%s) could not be normalized for page comparison.", docURL)
	}
	htmlNorm, err := normalizeDiscoveryURL(finalHTMLURL)
	if err != nil {
		return ""
	}
	if docNorm == htmlNorm {
		return ""
	}
	if canonicalURL != "" && docNorm == canonicalURL {
		return ""
	}
	if canonicalURL != "" {
		return fmt.Sprintf("Event document url (%s) does not match the page URL (%s) or canonical URL (%s).", docURL, htmlNorm, canonicalURL)
	}
	return fmt.Sprintf("Event document url (%s) does not match the fetched page URL (%s).", docURL, htmlNorm)
}
