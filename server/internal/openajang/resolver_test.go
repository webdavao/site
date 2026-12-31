package openajang

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestIsBlockedIP(t *testing.T) {
	blocked := []string{
		"127.0.0.1",
		"127.0.0.2",
		"10.0.0.1",
		"172.16.5.4",
		"192.168.1.10",
		"169.254.169.254",
		"100.64.0.1",
		"0.0.0.0",
		"224.0.0.1",
		"::1",
		"::",
		"fe80::1",
		"fc00::1",
		"fd00:ec2::254",
		"::ffff:127.0.0.1",
		"::ffff:169.254.169.254",
		"192.0.2.1",
		"198.18.0.1",
		"240.0.0.1",
		"64:ff9b::127.0.0.1",
		"64:ff9b::169.254.169.254",
		"100::1",
	}
	for _, raw := range blocked {
		ip := net.ParseIP(raw)
		if !IsBlockedIP(ip) {
			t.Errorf("IsBlockedIP(%s) = false, want true", raw)
		}
	}

	allowed := []string{
		"93.184.216.34",
		"1.1.1.1",
		"2606:4700:4700::1111",
	}
	for _, raw := range allowed {
		ip := net.ParseIP(raw)
		if IsBlockedIP(ip) {
			t.Errorf("IsBlockedIP(%s) = true, want false", raw)
		}
	}
}

func TestResolverSSRFRejections(t *testing.T) {
	res := NewResolver()
	cases := []struct {
		name string
		url  string
	}{
		{"http scheme", "http://example.com/event.openajang.json"},
		{"loopback ipv4", "https://127.0.0.1/event.openajang.json"},
		{"cloud metadata", "https://169.254.169.254/latest/meta-data/"},
		{"private rfc1918", "https://10.0.0.1/event.openajang.json"},
		{"loopback ipv6", "https://[::1]/event.openajang.json"},
		{"localhost hostname", "https://localhost/event.openajang.json"},
		{"localhost trailing dot", "https://localhost./event.openajang.json"},
		{"metadata hostname", "https://metadata.google.internal/computeMetadata/v1/"},
		{"metadata trailing dot", "https://metadata.google.internal./computeMetadata/v1/"},
		{"file scheme", "file:///etc/passwd"},
		{"userinfo", "https://user:pass@example.com/event.openajang.json"},
		{"user only", "https://user@example.com/event.openajang.json"},
		{"empty userinfo", "https://@example.com/event.openajang.json"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := res.Resolve(context.Background(), tc.url)
			if err == nil {
				t.Fatalf("expected SSRF rejection for %s", tc.url)
			}
			if !errors.Is(err, ErrInvalidURL) && !errors.Is(err, ErrBlockedAddress) {
				t.Fatalf("unexpected error type for %s: %v", tc.url, err)
			}
		})
	}

	t.Run("dns resolving to private ip is rejected", func(t *testing.T) {
		dnsRes := &Resolver{
			AllowHTTP: false,
			LookupIP: func(context.Context, string) ([]net.IP, error) {
				return []net.IP{net.ParseIP("10.20.30.40")}, nil
			},
		}
		_, err := dnsRes.Resolve(context.Background(), "https://evil.example/event.openajang.json")
		if !errors.Is(err, ErrBlockedAddress) {
			t.Fatalf("expected ErrBlockedAddress, got %v", err)
		}
	})
}

func TestResolverHeadersAndDirectJSON(t *testing.T) {
	var gotAccept, gotUA string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAccept = r.Header.Get("Accept")
		gotUA = r.Header.Get("User-Agent")
		switch r.URL.Path {
		case "/davao.json":
			w.Header().Set("Content-Type", "application/vnd.openajang+json; charset=utf-8")
			_, _ = w.Write([]byte(`{
				"openajang": "0.1",
				"type": "event",
				"title": "Davao JS Meetup",
				"url": "https://davaojs.example/events/dec",
				"summary": "Monthly JavaScript lightning talks and networking in Davao.",
				"status": "cancelled",
				"status_note": "Moved due to typhoon.",
				"starts_at": "2026-12-20T18:00:00+08:00",
				"time_zone": "Asia/Manila",
				"location": {
					"type": "physical",
					"physical": {
						"name": "Matina Hub",
						"address": { "locality": "Davao City", "region": "Davao Region", "country": "ph" }
					}
				},
				"organizer": { "name": "Davao JS" },
				"registration": { "url": "https://davaojs.example/rsvp" },
				"image": { "url": "https://davaojs.example/cover.png" },
				"tags": ["Davao", "davao", "JS", "  "]
			}`))
		case "/concat.json":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"openajang":"0.1","type":"event","title":"One","url":"https://a.example","starts_at":"2027-01-10"}{"extra":true}`))
		case "/missing-version.json":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"type":"event","title":"No Version","url":"https://a.example","starts_at":"2027-01-10"}`))
		case "/invalid-json":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{not json`))
		case "/wrong-type":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"openajang":"0.1","type":"article","title":"Nope","url":"https://a.example","starts_at":"2026-12-20"}`))
		case "/dup-key.json":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"openajang":"0.1","type":"event","title":"First","title":"Second","url":"https://a.example","starts_at":"2027-01-10"}`))
		case "/huge":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(strings.Repeat("a", MaxJSONBodyBytes+10)))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	res := &Resolver{AllowHTTP: true}
	got, err := res.Resolve(context.Background(), srv.URL+"/davao.json")
	if err != nil {
		t.Fatalf("Resolve davao.json failed: %v", err)
	}
	if gotAccept != AcceptHeader {
		t.Fatalf("Accept = %q, want %q", gotAccept, AcceptHeader)
	}
	if gotUA != UserAgent {
		t.Fatalf("User-Agent = %q, want %q", gotUA, UserAgent)
	}
	if got.Kind != ResultKindEvent || got.Event == nil {
		t.Fatalf("unexpected result: %+v", got)
	}
	ev := got.Event
	if ev.Title != "Davao JS Meetup" || ev.Scope != "davao" || ev.Organizer != "Davao JS" {
		t.Fatalf("unexpected event: %+v", ev)
	}
	if ev.LocationLabel != "Matina Hub, Davao City" {
		t.Fatalf("LocationLabel = %q", ev.LocationLabel)
	}
	if ev.Status != "cancelled" || ev.StatusNote != "Moved due to typhoon." {
		t.Fatalf("status = %q / %q", ev.Status, ev.StatusNote)
	}
	if ev.RegistrationURL != "https://davaojs.example/rsvp" || ev.ImageURL != "https://davaojs.example/cover.png" {
		t.Fatalf("reg/img = %q / %q", ev.RegistrationURL, ev.ImageURL)
	}
	if strings.Join(ev.Tags, "|") != "Davao|JS" {
		t.Fatalf("tags = %v, want [Davao JS]", ev.Tags)
	}
	if len(got.Warnings) < 3 {
		t.Fatalf("expected normalization + cancelled warnings, got %v", got.Warnings)
	}
	if got.Provenance.SuppliedURL != srv.URL+"/davao.json" || got.Provenance.DocumentURL != srv.URL+"/davao.json" {
		t.Fatalf("unexpected provenance: %+v", got.Provenance)
	}

	for _, path := range []string{"/concat.json", "/dup-key.json", "/missing-version.json", "/invalid-json", "/wrong-type", "/huge"} {
		if _, err := res.Resolve(context.Background(), srv.URL+path); !errors.Is(err, ErrInvalidDocument) {
			t.Errorf("%s: got err %v, want ErrInvalidDocument", path, err)
		}
	}

	// UTF-8 safe 280-char truncation.
	longSummary := strings.Repeat("₱", 290)
	utf8Doc := `{"openajang":"0.1","type":"event","title":"UTF-8 Test","url":"https://a.example","starts_at":"2027-01-10","summary":"` + longSummary + `"}`
	parsed, _, err := ParseEventDocument([]byte(utf8Doc), "https://a.example/event.openajang.json")
	if err != nil {
		t.Fatalf("ParseEventDocument failed: %v", err)
	}
	if !strings.HasSuffix(parsed.Note, "...") || strings.ContainsRune(parsed.Note, '\uFFFD') {
		t.Fatalf("expected clean UTF-8 truncation, got %q", parsed.Note)
	}

	// Rescheduled status surfaces previous_starts_at or warns when omitted.
	reschedWithPrev := `{"openajang":"0.1","type":"event","title":"Moved","url":"https://a.example","status":"rescheduled","starts_at":"2027-02-01T18:00:00+08:00","previous_starts_at":["2027-01-25T18:00:00+08:00"]}`
	_, rWarn, err := ParseEventDocument([]byte(reschedWithPrev), "https://a.example/event.openajang.json")
	if err != nil {
		t.Fatalf("rescheduled doc failed: %v", err)
	}
	if len(rWarn) != 1 || !strings.Contains(rWarn[0], "2027-01-25T18:00:00+08:00") {
		t.Fatalf("expected previous_starts_at warning, got %v", rWarn)
	}
	reschedNoPrev := `{"openajang":"0.1","type":"event","title":"Moved","url":"https://a.example","status":"rescheduled","starts_at":"2027-02-01T18:00:00+08:00"}`
	_, rWarn2, err := ParseEventDocument([]byte(reschedNoPrev), "https://a.example/event.openajang.json")
	if err != nil {
		t.Fatalf("rescheduled doc without previous_starts_at failed: %v", err)
	}
	if len(rWarn2) != 1 || !strings.Contains(rWarn2[0], "previous_starts_at") {
		t.Fatalf("expected missing previous_starts_at warning, got %v", rWarn2)
	}
}

func TestResolverHTMLDiscoveryAndAtomFallback(t *testing.T) {
	var srvURL string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/event-match":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			fmt.Fprintf(w, `<!doctype html><html><head>
				<link rel="canonical" href="%s/event-match">
				<link rel="alternate" type="application/vnd.openajang+json" href="/event.json">
			</head><body>Event</body></html>`, srvURL)
		case "/event-mismatch":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			fmt.Fprintf(w, `<!doctype html><html><head>
				<link rel="canonical" href="%s/event-mismatch">
				<link rel="alternate" type="application/vnd.openajang+json" href="/event.json">
			</head><body>Mismatch</body></html>`, srvURL)
		case "/event.json":
			w.Header().Set("Content-Type", "application/vnd.openajang+json")
			fmt.Fprintf(w, `{
				"openajang": "0.1",
				"type": "event",
				"title": "Discovered Meetup",
				"url": "%s/event-match",
				"starts_at": "2027-02-01T18:00:00+08:00",
				"location": { "type": "hybrid", "physical": { "name": "Hub", "address": { "locality": "Davao City" } }, "virtual": { "platform": "Zoom" } }
			}`, srvURL)
		case "/recursive-html":
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(`<html><head><link rel="alternate" type="application/vnd.openajang+json" href="/event-match"></head></html>`))
		case "/ambiguous":
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(`<html><head>
				<link rel="alternate" type="application/vnd.openajang+json" href="/a.json">
				<link rel="alternate" type="application/vnd.openajang+json" href="/b.json">
			</head></html>`))
		case "/with-atom":
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(`<html><head>
				<link rel="alternate" type="application/atom+xml" title="Events Feed" href="/events.atom">
			</head></html>`))
		case "/events.atom":
			w.Header().Set("Content-Type", "application/atom+xml")
			fmt.Fprintf(w, `<?xml version="1.0" encoding="utf-8"?>
<feed xmlns="http://www.w3.org/2005/Atom">
  <title>Davao Events</title>
  <entry>
    <id>%s/event-match</id>
    <title>Discovered Meetup</title>
    <updated>2027-01-10T00:00:00Z</updated>
    <link rel="alternate" type="application/vnd.openajang+json" href="/event.json"/>
    <link rel="alternate" type="text/html" href="/event-match"/>
    <summary>Hybrid meetup</summary>
  </entry>
</feed>`, srvURL)
		case "/no-openajang":
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(`<html><head><title>Plain Page</title></head><body>No links</body></html>`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	srvURL = srv.URL

	res := &Resolver{AllowHTTP: true}

	// Matching canonical/page URL has no relationship warning.
	matched, err := res.Resolve(context.Background(), srv.URL+"/event-match")
	if err != nil {
		t.Fatalf("event-match failed: %v", err)
	}
	if matched.Kind != ResultKindEvent || matched.Event == nil || matched.Event.Title != "Discovered Meetup" {
		t.Fatalf("unexpected event-match result: %+v", matched)
	}
	if matched.Event.LocationLabel != "Hub, Davao City · Online (Zoom)" {
		t.Fatalf("hybrid LocationLabel = %q", matched.Event.LocationLabel)
	}
	if len(matched.Warnings) != 0 {
		t.Fatalf("expected no warnings on canonical match, got %v", matched.Warnings)
	}

	// Mismatch emits relationship warning.
	mismatched, err := res.Resolve(context.Background(), srv.URL+"/event-mismatch")
	if err != nil {
		t.Fatalf("event-mismatch failed: %v", err)
	}
	if len(mismatched.Warnings) == 0 || !strings.Contains(mismatched.Warnings[0], "does not match") {
		t.Fatalf("expected relationship warning, got %v", mismatched.Warnings)
	}

	// Recursive HTML discovery forbidden.
	if _, err := res.Resolve(context.Background(), srv.URL+"/recursive-html"); !errors.Is(err, ErrInvalidDocument) {
		t.Fatalf("expected ErrInvalidDocument for recursive HTML, got %v", err)
	}

	// Ambiguous discovery returns ErrAmbiguousDiscovery.
	if _, err := res.Resolve(context.Background(), srv.URL+"/ambiguous"); !errors.Is(err, ErrAmbiguousDiscovery) {
		t.Fatalf("expected ErrAmbiguousDiscovery, got %v", err)
	}

	// HTML Atom autodiscovery returns feed.
	atomRes, err := res.Resolve(context.Background(), srv.URL+"/with-atom")
	if err != nil {
		t.Fatalf("with-atom failed: %v", err)
	}
	if atomRes.Kind != ResultKindFeed || atomRes.Feed == nil || len(atomRes.Feed.Entries) != 1 {
		t.Fatalf("unexpected with-atom result: %+v", atomRes)
	}
	if len(atomRes.DiscoveredFeeds) != 1 {
		t.Fatalf("expected DiscoveredFeeds populated: %+v", atomRes.DiscoveredFeeds)
	}

	// Plain HTML returns ErrNoOpenAjangFound.
	if _, err := res.Resolve(context.Background(), srv.URL+"/no-openajang"); !errors.Is(err, ErrNoOpenAjangFound) {
		t.Fatalf("expected ErrNoOpenAjangFound, got %v", err)
	}
}

func TestResolverRedirectsAndDowngrade(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/hop/") {
			var n int
			_, _ = fmt.Sscanf(r.URL.Path, "/hop/%d", &n)
			if n > 0 {
				http.Redirect(w, r, fmt.Sprintf("/hop/%d", n-1), http.StatusFound)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"openajang":"0.1","type":"event","title":"After Hops","url":"https://a.example","starts_at":"2027-02-01"}`))
			return
		}
		if r.URL.Path == "/bad-loc-cred" {
			w.Header().Set("Location", "https://@example.com/event.json")
			w.WriteHeader(http.StatusFound)
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()

	res := &Resolver{AllowHTTP: true}

	// 5 redirects allowed and recorded in redirectChain.
	got, err := res.Resolve(context.Background(), srv.URL+"/hop/5")
	if err != nil {
		t.Fatalf("expected 5 redirects to succeed, got %v", err)
	}
	if len(got.Provenance.RedirectChain) != 5 {
		t.Fatalf("RedirectChain len = %d, want 5: %v", len(got.Provenance.RedirectChain), got.Provenance.RedirectChain)
	}

	// 6th redirect rejected.
	if _, err := res.Resolve(context.Background(), srv.URL+"/hop/6"); !errors.Is(err, ErrInvalidURL) {
		t.Fatalf("expected 6th redirect to fail with ErrInvalidURL, got %v", err)
	}

	// Empty userinfo in Location rejected.
	if _, err := res.Resolve(context.Background(), srv.URL+"/bad-loc-cred"); !errors.Is(err, ErrInvalidURL) {
		t.Fatalf("expected credential redirect to fail with ErrInvalidURL, got %v", err)
	}

	// HTTPS -> HTTP downgrade rejected even when AllowHTTP is true.
	httpTarget := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"openajang":"0.1","type":"event","title":"Downgraded","url":"https://a.example","starts_at":"2027-02-01"}`))
	}))
	defer httpTarget.Close()

	tlsSrv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, httpTarget.URL, http.StatusFound)
	}))
	defer tlsSrv.Close()

	tlsRes := &Resolver{AllowHTTP: true, Client: tlsSrv.Client()}
	if _, err := tlsRes.Resolve(context.Background(), tlsSrv.URL); !errors.Is(err, ErrInvalidURL) {
		t.Fatalf("expected HTTPS->HTTP downgrade to fail with ErrInvalidURL, got %v", err)
	}
}
