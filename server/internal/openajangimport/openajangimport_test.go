package openajangimport

import (
	"context"
	"errors"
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

func TestImporterSSRFRejections(t *testing.T) {
	imp := NewImporter()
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
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := imp.Import(context.Background(), tc.url)
			if err == nil {
				t.Fatalf("expected SSRF rejection for %s", tc.url)
			}
			if !errors.Is(err, ErrInvalidURL) && !errors.Is(err, ErrBlockedAddress) {
				t.Fatalf("unexpected error type for %s: %v", tc.url, err)
			}
		})
	}

	t.Run("dns resolving to private ip is rejected", func(t *testing.T) {
		dnsImp := &Importer{
			AllowHTTP: false,
			Resolver: func(context.Context, string) ([]net.IP, error) {
				return []net.IP{net.ParseIP("10.20.30.40")}, nil
			},
		}
		_, err := dnsImp.Import(context.Background(), "https://evil.example/event.openajang.json")
		if !errors.Is(err, ErrBlockedAddress) {
			t.Fatalf("expected ErrBlockedAddress, got %v", err)
		}
	})
}

func TestImporterValidAndInvalidPayloads(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/davao.json":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{
				"openajang": "0.1",
				"type": "event",
				"title": "Davao JS Meetup",
				"url": "https://davaojs.example/events/dec",
				"summary": "Monthly JavaScript lightning talks and networking in Davao.",
				"starts_at": "2026-12-20T18:00:00+08:00",
				"time_zone": "Asia/Manila",
				"ics_url": "https://davaojs.example/events/dec/event.ics",
				"location": {
					"type": "physical",
					"physical": {
						"name": "Matina Hub",
						"address": { "locality": "Davao City", "region": "Davao Region", "country": "PH" }
					}
				},
				"organizer": { "name": "Davao JS" }
			}`))
		case "/online.json":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{
				"type": "event",
				"title": "PH Accessibility Stream",
				"url": "https://a11y.example/live",
				"starts_at": "2027-01-10",
				"location": { "type": "virtual", "virtual": { "platform": "YouTube" } },
				"organizer": { "name": "A11y PH" }
			}`))
		case "/invalid-json":
			_, _ = w.Write([]byte(`{not json`))
		case "/wrong-type":
			_, _ = w.Write([]byte(`{"type":"article","title":"Nope","url":"https://a.example","starts_at":"2026-12-20"}`))
		case "/huge":
			_, _ = w.Write([]byte(strings.Repeat("a", MaxBodyBytes+10)))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	imp := &Importer{AllowHTTP: true}

	// Valid Davao physical event.
	got, err := imp.Import(context.Background(), srv.URL+"/davao.json")
	if err != nil {
		t.Fatalf("import davao.json failed: %v", err)
	}
	if got.Title != "Davao JS Meetup" || got.Scope != "davao" || got.Organizer != "Davao JS" {
		t.Fatalf("unexpected draft event: %+v", got)
	}
	if got.LocationLabel != "Matina Hub, Davao City" {
		t.Fatalf("LocationLabel = %q, want Matina Hub, Davao City", got.LocationLabel)
	}
	if got.IcsURL != "https://davaojs.example/events/dec/event.ics" {
		t.Fatalf("IcsURL = %q", got.IcsURL)
	}
	if !strings.Contains(got.WhenLabel, "Dec 20, 2026") {
		t.Fatalf("WhenLabel = %q", got.WhenLabel)
	}

	// Valid online event.
	online, err := imp.Import(context.Background(), srv.URL+"/online.json")
	if err != nil {
		t.Fatalf("import online.json failed: %v", err)
	}
	if online.Scope != "online" || online.LocationLabel != "Online (YouTube)" {
		t.Fatalf("unexpected online event: %+v", online)
	}

	// Invalid JSON rejected.
	if _, err := imp.Import(context.Background(), srv.URL+"/invalid-json"); !errors.Is(err, ErrInvalidDocument) {
		t.Fatalf("expected ErrInvalidDocument for invalid-json, got %v", err)
	}

	// Wrong type rejected.
	if _, err := imp.Import(context.Background(), srv.URL+"/wrong-type"); !errors.Is(err, ErrInvalidDocument) {
		t.Fatalf("expected ErrInvalidDocument for wrong-type, got %v", err)
	}

	// Oversized payload rejected.
	if _, err := imp.Import(context.Background(), srv.URL+"/huge"); err == nil {
		t.Fatal("expected error for oversized payload")
	}

	// Multi-byte UTF-8 summary truncation remains valid UTF-8.
	longSummary := strings.Repeat("₱", 290)
	utf8Doc := `{"type":"event","title":"UTF-8 Test","url":"https://a.example","starts_at":"2027-01-10","summary":"` + longSummary + `"}`
	parsed, err := ParseDocument([]byte(utf8Doc), "https://a.example/event.openajang.json")
	if err != nil {
		t.Fatalf("ParseDocument failed: %v", err)
	}
	if !strings.HasSuffix(parsed.Note, "...") || strings.ContainsRune(parsed.Note, '\uFFFD') {
		t.Fatalf("expected clean UTF-8 truncation, got %q", parsed.Note)
	}
}
