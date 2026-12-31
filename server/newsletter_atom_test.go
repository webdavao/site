package main

import (
	"strings"
	"testing"

	"github.com/webdavao/site/server/internal/catalog"
	"github.com/webdavao/site/server/internal/siteconfig"
)

func TestRenderNewsletterAtom(t *testing.T) {
	const origin = "https://events.example.org"
	atom := renderNewsletterAtom(origin, []catalog.IssueSummary{
		{
			Slug:        "issue-01",
			Title:       "First <Issue> & Notes",
			Summary:     "Links from the community.",
			PublishedAt: "2027-01-10T08:00:00+08:00",
		},
		{
			Slug:        "issue-02",
			Title:       "Second Issue",
			Summary:     "   ",
			PublishedAt: "2027-02-01",
		},
		{
			Slug:        "issue-03",
			Title:       "PocketBase Timestamp Issue",
			Summary:     "Uses PB datetime string.",
			PublishedAt: "2027-02-15 10:30:00.000Z",
		},
		{
			Slug:        "issue-04",
			Title:       "Naive Datetime Issue",
			Summary:     "Uses space-separated datetime.",
			PublishedAt: "2027-02-10 08:15:00",
		},
	})

	for _, want := range []string{
		"<id>" + origin + "/newsletter.atom</id>",
		"<title>" + siteconfig.NewsletterName + "</title>",
		"<updated>2027-02-15T10:30:00Z</updated>",
		"<author><name>" + siteconfig.BrandName + "</name><uri>" + origin + "</uri></author>",
		`<link rel="self" type="application/atom+xml" href="` + origin + `/newsletter.atom"/>`,
		`<link rel="alternate" type="text/html" href="` + origin + `/newsletter"/>`,
		"<id>" + origin + "/newsletter/issue-01</id>",
		"<title>First &lt;Issue&gt; &amp; Notes</title>",
		"<updated>2027-01-10T00:00:00Z</updated>",
		`<summary type="text">Links from the community.</summary>`,
		"<id>" + origin + "/newsletter/issue-02</id>",
		"<updated>2027-02-01T00:00:00Z</updated>",
		"<id>" + origin + "/newsletter/issue-03</id>",
		"<updated>2027-02-15T10:30:00Z</updated>",
		"<id>" + origin + "/newsletter/issue-04</id>",
		"<updated>2027-02-10T08:15:00Z</updated>",
	} {
		if !strings.Contains(atom, want) {
			t.Errorf("newsletter atom missing %q:\n%s", want, atom)
		}
	}
	if strings.Contains(atom, "1970-01-01T00:00:00Z") {
		t.Fatalf("newsletter atom emitted epoch fallback for valid timestamps:\n%s", atom)
	}
	if strings.Count(atom, "<summary ") != 3 {
		t.Fatalf("expected blank summary to be omitted:\n%s", atom)
	}
}
