package main

import (
	"encoding/xml"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/webdavao/site/server/internal/catalog"
)

func TestRenderSitemapFiltersSamplesAndSorts(t *testing.T) {
	const origin = "https://www.example.org"
	raw, err := renderSitemap(
		origin,
		[]catalog.EventDetail{
			{EventSummary: catalog.EventSummary{Slug: "sample-ev", IsSample: true}},
			{EventSummary: catalog.EventSummary{Slug: "zeta-ev", IsSample: false}},
			{EventSummary: catalog.EventSummary{Slug: "alpha-ev", IsSample: false}},
		},
		[]catalog.IssueSummary{
			{Slug: "issue-sample", IsSample: true},
			{Slug: "issue-02", IsSample: false},
			{Slug: "issue-01", IsSample: false},
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	var doc sitemap
	if err := xml.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	want := []sitemapURL{
		{Loc: origin + "/"},
		{Loc: origin + "/events"},
		{Loc: origin + "/newsletter"},
		{Loc: origin + "/submit"},
		{Loc: origin + "/tools/patterns"},
		{Loc: origin + "/events/alpha-ev/"},
		{Loc: origin + "/events/zeta-ev/"},
		{Loc: origin + "/newsletter/issue-01"},
		{Loc: origin + "/newsletter/issue-02"},
	}
	if !slices.Equal(doc.Pages, want) {
		t.Fatalf("sitemap pages = %v, want %v", doc.Pages, want)
	}
}

func TestSEOEndpoints(t *testing.T) {
	app := newTestApp(t)
	registerSEO(app)
	const origin = "https://www.example.org"
	t.Setenv("PUBLIC_ORIGIN", origin)
	if err := runSeed(app, false); err != nil {
		t.Fatal(err)
	}

	handler := newTestHandler(t, app)
	robots := doRequest(t, handler, http.MethodGet, "/robots.txt", http.StatusOK)
	if !strings.Contains(robots.Body.String(), "Sitemap: "+origin+"/sitemap.xml\n") {
		t.Fatalf("robots.txt does not advertise the configured sitemap: %s", robots.Body.String())
	}

	assertSitemap := func(want []sitemapURL) {
		t.Helper()
		response := doRequest(t, handler, http.MethodGet, "/sitemap.xml", http.StatusOK)
		if got := response.Header().Get("Content-Type"); got != "application/xml; charset=utf-8" {
			t.Fatalf("sitemap Content-Type = %q", got)
		}
		var doc sitemap
		if err := xml.Unmarshal(response.Body.Bytes(), &doc); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(doc.Pages, want) {
			t.Fatalf("sitemap pages = %v, want %v", doc.Pages, want)
		}
	}

	landingPages := []sitemapURL{
		{Loc: origin + "/"},
		{Loc: origin + "/events"},
		{Loc: origin + "/newsletter"},
		{Loc: origin + "/submit"},
		{Loc: origin + "/tools/patterns"},
	}
	assertSitemap(landingPages)

	event, err := app.FindFirstRecordByData("events", "slug", "davao-web-meetup-sample")
	if err != nil {
		t.Fatal(err)
	}
	issue, err := app.FindFirstRecordByData("newsletter_issues", "slug", "issue-01-sample")
	if err != nil {
		t.Fatal(err)
	}
	event.Set("is_sample", false)
	issue.Set("is_sample", false)
	if err := app.Save(event); err != nil {
		t.Fatal(err)
	}
	if err := app.Save(issue); err != nil {
		t.Fatal(err)
	}
	assertSitemap(append(landingPages,
		sitemapURL{Loc: origin + "/events/davao-web-meetup-sample/"},
		sitemapURL{Loc: origin + "/newsletter/issue-01-sample"},
	))

	event.Set("published", false)
	issue.Set("status", "draft")
	if err := app.Save(event); err != nil {
		t.Fatal(err)
	}
	if err := app.Save(issue); err != nil {
		t.Fatal(err)
	}
	assertSitemap(landingPages)
}
