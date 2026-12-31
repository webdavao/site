package openajang

import (
	"errors"
	"strings"
	"testing"
)

func TestParseAtomFeedValid(t *testing.T) {
	raw := `<?xml version="1.0" encoding="utf-8"?>
<feed xmlns="http://www.w3.org/2005/Atom">
  <id>https://community.example/events.atom</id>
  <title>Davao Tech Events</title>
  <entry>
    <id>https://community.example/events/rust-night/</id>
    <title>Davao Rust Night</title>
    <updated>2027-01-10T08:00:00Z</updated>
    <link rel="alternate" type="application/vnd.openajang+json; charset=utf-8" href="/events/rust-night/event.openajang.json"/>
    <link rel="alternate" type="text/html" href="/events/rust-night/"/>
    <summary type="text">Evening Rust lightning talks &amp; demos.</summary>
  </entry>
  <entry>
    <id>https://community.example/events/html-only/</id>
    <title>HTML Only Event</title>
    <updated>2027-01-05T08:00:00Z</updated>
    <link rel="alternate" type="text/html" href="https://community.example/events/html-only/"/>
    <summary>No JSON link yet.</summary>
  </entry>
</feed>`

	feed, err := ParseAtomFeed([]byte(raw), "https://community.example/events.atom")
	if err != nil {
		t.Fatalf("ParseAtomFeed failed: %v", err)
	}
	if feed.Title != "Davao Tech Events" {
		t.Fatalf("Title = %q", feed.Title)
	}
	if len(feed.Entries) != 2 {
		t.Fatalf("Entries len = %d, want 2", len(feed.Entries))
	}
	first := feed.Entries[0]
	if first.DocumentURL != "https://community.example/events/rust-night/event.openajang.json" {
		t.Fatalf("DocumentURL = %q", first.DocumentURL)
	}
	if first.EventURL != "https://community.example/events/rust-night/" {
		t.Fatalf("EventURL = %q", first.EventURL)
	}
	if first.Summary != "Evening Rust lightning talks & demos." {
		t.Fatalf("Summary = %q", first.Summary)
	}
	if !feedHasOpenAjangEntries(feed) {
		t.Fatal("expected feedHasOpenAjangEntries = true")
	}
}

func TestParseAtomFeedSecurityRejections(t *testing.T) {
	cases := []struct {
		name string
		xml  string
	}{
		{
			name: "doctype rejected",
			xml:  `<?xml version="1.0"?><!DOCTYPE feed SYSTEM "http://evil.example/a.dtd"><feed xmlns="http://www.w3.org/2005/Atom"><title>x</title></feed>`,
		},
		{
			name: "entity declaration rejected",
			xml:  `<?xml version="1.0"?><!DOCTYPE feed [<!ENTITY boom "aaaa">]><feed xmlns="http://www.w3.org/2005/Atom"><title>&boom;</title></feed>`,
		},
		{
			name: "unknown entity rejected",
			xml:  `<?xml version="1.0"?><feed xmlns="http://www.w3.org/2005/Atom"><title>&custom;</title></feed>`,
		},
		{
			name: "non-atom root rejected",
			xml:  `<?xml version="1.0"?><rss version="2.0"><channel><title>Not Atom</title></channel></rss>`,
		},
		{
			name: "wrong namespace rejected",
			xml:  `<?xml version="1.0"?><feed xmlns="http://example.com/other"><title>Wrong NS</title></feed>`,
		},
		{
			name: "excessive nesting depth rejected",
			xml: `<?xml version="1.0"?><feed xmlns="http://www.w3.org/2005/Atom">` +
				strings.Repeat("<a>", MaxAtomNestingDepth+5) +
				strings.Repeat("</a>", MaxAtomNestingDepth+5) +
				`</feed>`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := ParseAtomFeed([]byte(tc.xml), "https://community.example/events.atom"); !errors.Is(err, ErrInvalidDocument) {
				t.Fatalf("expected ErrInvalidDocument, got %v", err)
			}
		})
	}
}

func TestParseAtomFeedXMLBase(t *testing.T) {
	raw := `<?xml version="1.0" encoding="utf-8"?>
<feed xmlns="http://www.w3.org/2005/Atom" xml:base="https://events.example/v1/">
  <title>Scoped Base Feed</title>
  <entry>
    <id>https://events.example/v1/meetup-1</id>
    <title>Feed-scoped entry</title>
    <link rel="alternate" type="application/vnd.openajang+json" href="meetup-1/event.openajang.json"/>
  </entry>
  <entry xml:base="archive/">
    <id>https://events.example/v1/archive/meetup-2</id>
    <title>Entry-scoped entry</title>
    <link rel="alternate" type="text/html" href="meetup-2/"/>
  </entry>
</feed>`

	feed, err := ParseAtomFeed([]byte(raw), "https://other.example/events.atom")
	if err != nil {
		t.Fatalf("ParseAtomFeed with xml:base failed: %v", err)
	}
	if len(feed.Entries) != 2 {
		t.Fatalf("Entries len = %d, want 2", len(feed.Entries))
	}
	if got := feed.Entries[0].DocumentURL; got != "https://events.example/v1/meetup-1/event.openajang.json" {
		t.Fatalf("Entries[0].DocumentURL = %q", got)
	}
	if got := feed.Entries[1].EventURL; got != "https://events.example/v1/archive/meetup-2/" {
		t.Fatalf("Entries[1].EventURL = %q", got)
	}

	badBase := `<?xml version="1.0" encoding="utf-8"?>
<feed xmlns="http://www.w3.org/2005/Atom" xml:base="javascript:alert(1)">
  <title>Bad Base</title>
</feed>`
	if _, err := ParseAtomFeed([]byte(badBase), "https://other.example/events.atom"); !errors.Is(err, ErrInvalidDocument) {
		t.Fatalf("expected ErrInvalidDocument for invalid xml:base, got %v", err)
	}
}

func TestLooksLikeAtomFeed(t *testing.T) {
	if !looksLikeAtomFeed([]byte("  \n<?xml version=\"1.0\"?><!-- c --><feed xmlns=\"http://www.w3.org/2005/Atom\"></feed>")) {
		t.Fatal("expected Atom feed to be detected")
	}
	if looksLikeAtomFeed([]byte(`<?xml version="1.0"?><rss version="2.0"></rss>`)) {
		t.Fatal("did not expect RSS to be detected as Atom")
	}
	if looksLikeAtomFeed([]byte(`{"type":"event"}`)) {
		t.Fatal("did not expect JSON to be detected as Atom")
	}
}
