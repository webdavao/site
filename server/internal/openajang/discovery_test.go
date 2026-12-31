package openajang

import (
	"errors"
	"net/url"
	"strings"
	"testing"
)

func TestValidateRawURLRef(t *testing.T) {
	valid := []string{
		"https://example.com/event.openajang.json",
		"http://example.com/event.openajang.json",
		"/events/davao-js/event.openajang.json",
		"../other/event.openajang.json",
		"/@alice/event.openajang.json",
		"//cdn.example.com/event.openajang.json",
		"https://example.com/path?a=1&b=2#frag",
		"https://example.com/a%2Fb/%2e%2e/c",
	}
	for _, raw := range valid {
		if err := validateRawURLRef(raw); err != nil {
			t.Errorf("validateRawURLRef(%q) unexpected error: %v", raw, err)
		}
	}

	invalid := []struct {
		name string
		raw  string
	}{
		{"empty", ""},
		{"leading space", " https://example.com/event.json"},
		{"internal space", "https://example.com/my event.json"},
		{"tab", "https://example.com/\tevent.json"},
		{"newline", "https://example.com/\nevent.json"},
		{"carriage return", "https://example.com/\revent.json"},
		{"empty userinfo", "https://@example.com/event.json"},
		{"user only", "https://user@example.com/event.json"},
		{"user pass", "https://user:pass@example.com/event.json"},
		{"scheme-relative userinfo", "//@example.com/event.json"},
		{"triple-slash at host", "///@example.com/event.json"},
		{"triple-slash user host", "///user@example.com/event.json"},
		{"backslash authority", `https://evil.com\@example.com/event.json`},
		{"bad percent escape", "https://example.com/event%ZZ.json"},
		{"truncated percent escape", "https://example.com/event%2"},
		{"javascript scheme", "javascript:alert(1)"},
		{"data scheme", "data:application/json,{}"},
		{"file scheme", "file:///etc/passwd"},
		{"ftp scheme", "ftp://example.com/event.json"},
		{"too long", "https://example.com/" + strings.Repeat("a", MaxRawURLLength)},
	}
	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			err := validateRawURLRef(tc.raw)
			if !errors.Is(err, ErrInvalidURL) {
				t.Fatalf("validateRawURLRef(%q) = %v, want ErrInvalidURL", tc.raw, err)
			}
		})
	}
}

func TestNormalizeDiscoveryURL(t *testing.T) {
	cases := []struct {
		base string
		href string
		want string
	}{
		{
			base: "https://EXAMPLE.COM:443/events/2026/meetup/",
			href: "./event.openajang.json#section",
			want: "https://example.com/events/2026/meetup/event.openajang.json",
		},
		{
			base: "https://example.com/a/b/c/",
			href: "../%2e%2e/D/Event.openajang.json?z=1&a=2#top",
			want: "https://example.com/a/D/Event.openajang.json?z=1&a=2",
		},
		{
			base: "https://example.com/a/b/c",
			href: "/a/%2E/b/%2e%2E/final/",
			want: "https://example.com/a/final/",
		},
		{
			base: "https://example.com/",
			href: "/a/b/%2e%2e",
			want: "https://example.com/a/",
		},
		{
			base: "http://Example.ORG:80",
			href: "http://EXAMPLE.org:80",
			want: "http://example.org/",
		},
		{
			base: "https://example.com:8443/events/",
			href: "event.json",
			want: "https://example.com:8443/events/event.json",
		},
		{
			base: "https://example.com/events/",
			href: "/a%2Fb/event.json",
			want: "https://example.com/a%2Fb/event.json",
		},
		{
			base: "https://example.com/events/",
			href: "https://example.com./events/event.json",
			want: "https://example.com/events/event.json",
		},
	}
	for _, tc := range cases {
		base, err := url.Parse(tc.base)
		if err != nil {
			t.Fatal(err)
		}
		got, err := resolveAndNormalizeRef(base, tc.href)
		if err != nil {
			t.Fatalf("resolveAndNormalizeRef(%q, %q) failed: %v", tc.base, tc.href, err)
		}
		if got != tc.want {
			t.Errorf("resolveAndNormalizeRef(%q, %q) = %q, want %q", tc.base, tc.href, got, tc.want)
		}
	}
}

func TestDiscoverHTMLHeadRules(t *testing.T) {
	base, _ := url.Parse("https://community.example/events/meetup/")

	t.Run("explicit head with params, rel tokens, deduped equivalent URLs, and ignores body/template/base", func(t *testing.T) {
		raw := `<!doctype html>
<html>
<head>
  <base href="https://evil-base.example/wrong/">
  <link rel="ALTERNATE stylesheet" type="application/vnd.openajang+json; charset=utf-8" href="event.openajang.json#v1">
  <link rel="alternate" type="APPLICATION/VND.OPENAJANG+JSON" href="https://COMMUNITY.EXAMPLE:443/events/meetup/%2e/event.openajang.json#v2">
  <link rel="canonical" href="https://community.example/events/meetup/">
  <template>
    <link rel="alternate" type="application/vnd.openajang+json" href="https://evil-template.example/event.json">
  </template>
</head>
<body>
  <link rel="alternate" type="application/vnd.openajang+json" href="https://evil-body.example/event.json">
  <h1>Meetup</h1>
</body>
</html>`
		disc, err := discoverHTML([]byte(raw), base)
		if err != nil {
			t.Fatalf("discoverHTML failed: %v", err)
		}
		if len(disc.EventLinks) != 1 {
			t.Fatalf("EventLinks = %v, want 1 deduped link", disc.EventLinks)
		}
		want := "https://community.example/events/meetup/event.openajang.json"
		if disc.EventLinks[0] != want {
			t.Fatalf("EventLinks[0] = %q, want %q", disc.EventLinks[0], want)
		}
		if disc.CanonicalURL != "https://community.example/events/meetup/" {
			t.Fatalf("CanonicalURL = %q", disc.CanonicalURL)
		}
	})

	t.Run("implicit head works", func(t *testing.T) {
		raw := `<!doctype html>
<link rel="alternate" type="application/vnd.openajang+json" href="/events/implicit/event.openajang.json">
<h1>Implicit Head</h1>`
		disc, err := discoverHTML([]byte(raw), base)
		if err != nil {
			t.Fatalf("discoverHTML failed: %v", err)
		}
		if len(disc.EventLinks) != 1 || disc.EventLinks[0] != "https://community.example/events/implicit/event.openajang.json" {
			t.Fatalf("unexpected EventLinks: %v", disc.EventLinks)
		}
	})

	t.Run("distinct candidates preserved for ambiguity detection", func(t *testing.T) {
		raw := `<html><head>
  <link rel="alternate" type="application/vnd.openajang+json" href="/a.openajang.json">
  <link rel="alternate" type="application/vnd.openajang+json" href="/b.openajang.json">
</head></html>`
		disc, err := discoverHTML([]byte(raw), base)
		if err != nil {
			t.Fatalf("discoverHTML failed: %v", err)
		}
		if len(disc.EventLinks) != 2 {
			t.Fatalf("EventLinks = %v, want 2", disc.EventLinks)
		}
	})

	t.Run("atom feed candidates capped at 5", func(t *testing.T) {
		var b strings.Builder
		b.WriteString("<html><head>")
		for i := 1; i <= 7; i++ {
			b.WriteString(`<link rel="alternate" type="application/atom+xml" title="Feed ` + string(rune('0'+i)) + `" href="/feed-` + string(rune('0'+i)) + `.atom">`)
		}
		b.WriteString("</head></html>")
		disc, err := discoverHTML([]byte(b.String()), base)
		if err != nil {
			t.Fatalf("discoverHTML failed: %v", err)
		}
		if len(disc.FeedLinks) != MaxAtomFeedCandidates {
			t.Fatalf("FeedLinks len = %d, want %d", len(disc.FeedLinks), MaxAtomFeedCandidates)
		}
	})

	t.Run("invalid href rejected before resolution", func(t *testing.T) {
		badHrefs := []string{
			"https://@example.com/event.json",
			"///@example.com/event.json",
			"https://example.com/bad%ZZ.json",
			"https://example.com/has space.json",
			"javascript:alert(1)",
		}
		for _, href := range badHrefs {
			raw := `<html><head><link rel="alternate" type="application/vnd.openajang+json" href="` + href + `"></head></html>`
			if _, err := discoverHTML([]byte(raw), base); !errors.Is(err, ErrInvalidURL) {
				t.Errorf("href %q: got err %v, want ErrInvalidURL", href, err)
			}
		}
	})

	t.Run("ambiguous canonical URLs are ignored", func(t *testing.T) {
		raw := `<html><head>
  <link rel="canonical" href="https://community.example/a/">
  <link rel="canonical" href="https://community.example/b/">
</head></html>`
		disc, err := discoverHTML([]byte(raw), base)
		if err != nil {
			t.Fatalf("discoverHTML failed: %v", err)
		}
		if disc.CanonicalURL != "" || disc.CanonicalSeen != 2 {
			t.Fatalf("CanonicalURL=%q CanonicalSeen=%d, want empty / 2", disc.CanonicalURL, disc.CanonicalSeen)
		}
	})
}

func TestCheckDocumentRelationship(t *testing.T) {
	pageURL, _ := url.Parse("https://community.example/events/meetup/?utm=1")

	if w := checkDocumentRelationship("https://community.example/events/meetup/", pageURL, "https://community.example/events/meetup/"); w != "" {
		t.Fatalf("expected match against canonical URL, got warning: %q", w)
	}
	if w := checkDocumentRelationship("https://community.example/events/meetup/?utm=1", pageURL, ""); w != "" {
		t.Fatalf("expected match against final HTML URL, got warning: %q", w)
	}
	if w := checkDocumentRelationship("https://other.example/hijack/", pageURL, "https://community.example/events/meetup/"); w == "" {
		t.Fatal("expected warning when doc.url matches neither page nor canonical URL")
	}
}
