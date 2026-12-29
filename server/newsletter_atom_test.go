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
	})

	for _, want := range []string{
		"<id>" + origin + "/newsletter.atom</id>",
		"<title>" + siteconfig.NewsletterName + "</title>",
		"<updated>2027-02-01T00:00:00Z</updated>",
		"<author><name>" + siteconfig.BrandName + "</name><uri>" + origin + "</uri></author>",
		`<link rel="self" type="application/atom+xml" href="` + origin + `/newsletter.atom"/>`,
		`<link rel="alternate" type="text/html" href="` + origin + `/newsletter"/>`,
		"<id>" + origin + "/newsletter/issue-01</id>",
		"<title>First &lt;Issue&gt; &amp; Notes</title>",
		"<updated>2027-01-10T00:00:00Z</updated>",
		`<summary type="text">Links from the community.</summary>`,
		"<id>" + origin + "/newsletter/issue-02</id>",
	} {
		if !strings.Contains(atom, want) {
			t.Errorf("newsletter atom missing %q:\n%s", want, atom)
		}
	}
	if strings.Count(atom, "<summary ") != 1 {
		t.Fatalf("expected blank summary to be omitted:\n%s", atom)
	}
}
