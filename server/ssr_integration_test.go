package main

import (
	"encoding/json"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/nedpals/pbssr"
	"github.com/pocketbase/pocketbase/core"

	"github.com/webdavao/site/server/internal/catalog"
	"github.com/webdavao/site/server/internal/openajang"
)

func requireBuiltWebDist(t *testing.T) string {
	t.Helper()
	distDir := filepath.Join("..", "web", "dist")
	required := []string{
		filepath.Join(distDir, "client", "index.html"),
		filepath.Join(distDir, "server", "ssr", "entry-server.cjs"),
		filepath.Join(distDir, "server", "email", "entry-email.cjs"),
		filepath.Join(distDir, "server", "ssr", "pbssr-manifest.json"),
		filepath.Join(distDir, "server", "email", "pbssr-manifest.json"),
	}
	for _, p := range required {
		info, err := os.Stat(p)
		if os.IsNotExist(err) {
			if os.Getenv("PBSSR_REQUIRE_FIXTURES") == "1" {
				t.Fatalf("missing required built asset %s; run pnpm --dir web build", p)
			}
			t.Skipf("built asset %s not found; run pnpm --dir web build", p)
		}
		if err != nil {
			t.Fatalf("stat %s: %v", p, err)
		}
		if !info.Mode().IsRegular() || info.Size() == 0 {
			t.Fatalf("built asset %s is empty or not a regular file", p)
		}
	}
	return distDir
}

type subrequestCounter struct {
	mu     sync.Mutex
	counts map[string]int
}

func attachSubrequestCounter(app core.App) *subrequestCounter {
	c := &subrequestCounter{counts: make(map[string]int)}
	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		se.Router.BindFunc(func(e *core.RequestEvent) error {
			if pbssr.IsSubrequest(e.Request) {
				c.mu.Lock()
				c.counts[e.Request.URL.Path]++
				c.mu.Unlock()
			}
			return e.Next()
		})
		return se.Next()
	})
	return c
}

func (c *subrequestCounter) Count(path string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.counts[path]
}

func doRequestWithHeaders(
	t *testing.T,
	handler http.Handler,
	method, target string,
	headers map[string]string,
	expectedStatus int,
) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(method, target, nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	handler.ServeHTTP(rec, req)
	if rec.Code != expectedStatus {
		t.Fatalf("%s %s status = %d, want %d; body=%s", method, target, rec.Code, expectedStatus, rec.Body.String())
	}
	return rec
}

func assertContainsAll(t *testing.T, label, body string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(body, want) {
			t.Errorf("%s missing expected substring %q", label, want)
		}
	}
}

func assertContainsNone(t *testing.T, label, body string, forbidden ...string) {
	t.Helper()
	for _, item := range forbidden {
		if strings.Contains(body, item) {
			t.Errorf("%s unexpectedly contained %q", label, item)
		}
	}
}

func TestGojaSSRContentMetadataAndRoutes(t *testing.T) {
	distDir := requireBuiltWebDist(t)
	app := newTestApp(t)
	if err := runSeed(app, false); err != nil {
		t.Fatalf("runSeed: %v", err)
	}
	const sourceURL = "https://example.org/original-meetup"
	meetup, err := app.FindFirstRecordByData("events", "slug", "davao-web-meetup-sample")
	if err != nil {
		t.Fatal(err)
	}
	meetup.Set("source_url", sourceURL)
	meetup.Set("source_published_at", "2026-01-02T03:04:05Z")
	if err := app.Save(meetup); err != nil {
		t.Fatal(err)
	}
	registerSEO(app)
	registerStatic(app, distDir)
	handler := newTestHandler(t, app)

	// 1. Homepage: real HTML, SEO metadata, template assets, JSON-LD, and TanStack bootstrap.
	homeRec := doRequest(t, handler, http.MethodGet, "/", http.StatusOK)
	if ct := homeRec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Fatalf("home Content-Type = %q, want text/html", ct)
	}
	homeBody := homeRec.Body.String()
	if !strings.HasPrefix(strings.ToLower(homeBody), "<!doctype html>") {
		t.Fatalf("home HTML missing doctype prefix: %.80q", homeBody)
	}
	assertContainsAll(t, "homepage", homeBody,
		`<html lang="en"`,
		`<title>webDavao · Web community in Davao City</title>`,
		`<meta name="description" content="Find web meetups and workshops in Davao City.`,
		`<link rel="canonical" href="https://webdavao.org/"`,
		`<link rel="alternate" type="application/atom+xml" href="/events.atom"`,
		`<meta property="og:image" content="https://webdavao.org/share/homepage.png"`,
		`"@type":"WebSite","name":"webDavao","url":"https://webdavao.org/"`,
		`<link rel="stylesheet" href="/assets/`,
		`type="module" src="/assets/`,
		`webdavao-theme`,
		`$_TSR`,
		`Davao Web Meetup: Local-First &amp; Modern CSS (Sample)`,
		`Local-first demos at the Davao Web Meetup (Sample)`,
	)
	assertContainsNone(t, "homepage", homeBody, `<div id="root"></div>`)

	// 2. Newsletter issue page: real picks, events, featured project, article SEO metadata, and bootstrap.
	issueRec := doRequest(t, handler, http.MethodGet, "/newsletter/issue-01-sample", http.StatusOK)
	issueBody := issueRec.Body.String()
	assertContainsAll(t, "newsletter issue", issueBody,
		`<title>Local-first demos at the Davao Web Meetup (Sample) · webDavao Newsletter</title>`,
		`<meta property="og:type" content="article"`,
		`<link rel="canonical" href="https://webdavao.org/newsletter/issue-01-sample"`,
		`<meta name="robots" content="noindex"`,
		`SQLite in the browser (Sample)`,
		`Davao Jeepney Route Explorer (Sample)`,
		`Davao Linux &amp; Open Source Study Night (Sample)`,
		`$_TSR`,
	)
	assertContainsNone(t, "newsletter issue", issueBody, `<div id="root"></div>`)
	assertContainsAll(t, "newsletter issue", issueBody, `<meta property="og:image" content="https://webdavao.org/share/newsletter.png"`)

	// 3. Event detail page (canonical trailing-slash URL and non-trailing-slash URL).
	for _, eventPath := range []string{"/events/davao-web-meetup-sample/", "/events/davao-web-meetup-sample"} {
		evRec := doRequest(t, handler, http.MethodGet, eventPath, http.StatusOK)
		evBody := evRec.Body.String()
		assertContainsAll(t, "event "+eventPath, evBody,
			`<title>Davao Web Meetup: Local-First &amp; Modern CSS (Sample) · webDavao Events</title>`,
			`<link rel="canonical" href="https://webdavao.org/events/davao-web-meetup-sample/"`,
			`<link rel="alternate" type="application/atom+xml" href="/events.atom"`,
			`type="application/vnd.openajang+json"`,
			`href="/events/davao-web-meetup-sample/event.openajang.json"`,
			`type="text/calendar"`,
			`href="/events/davao-web-meetup-sample/event.ics"`,
			`Davao Tech Hub (Sample Venue)`,
			`href="`+sourceURL+`"`,
			`View original event`,
			`RSVP (Sample)`,
			`<meta property="og:image" content="https://webdavao.org`+catalog.RecordFileURL("events", meetup, "cover_image")+`"`,
			`$_TSR`,
		)
		assertContainsNone(t, "event "+eventPath, evBody, `<div id="root"></div>`)
	}

	for _, page := range []struct{ path, card string }{
		{"/events", "event-fallback"},
		{"/events/openajang-workshop-sample/", "event-fallback"},
		{"/newsletter", "newsletter"},
		{"/submit", "homepage"},
		{"/tools/patterns", "homepage"},
	} {
		response := doRequest(t, handler, http.MethodGet, page.path, http.StatusOK)
		head, _, _ := strings.Cut(response.Body.String(), "</head>")
		assertContainsAll(t, page.path, head,
			`<meta property="og:image" content="https://webdavao.org/share/`+page.card+`.png"`,
			`<meta name="twitter:card" content="summary_large_image"`,
		)
		if count := strings.Count(head, `property="og:image"`); count != 1 {
			t.Errorf("%s returned %d og:image tags, want 1", page.path, count)
		}
	}
	for _, card := range []string{"homepage", "newsletter", "event-fallback"} {
		response := doRequest(t, handler, http.MethodGet, "/share/"+card+".png", http.StatusOK)
		if got := response.Header().Get("Content-Type"); got != "image/png" {
			t.Errorf("%s card Content-Type = %q, want image/png", card, got)
		}
		config, err := png.DecodeConfig(response.Body)
		if err != nil || config.Width != 1200 || config.Height != 630 {
			t.Errorf("%s card dimensions = %dx%d, error = %v", card, config.Width, config.Height, err)
		}
	}

	// 4. headOnly render mode emits doctype + head metadata + empty root without bootstrap.
	headRec := doRequest(t, handler, http.MethodGet, "/?headOnly=1", http.StatusOK)
	headBody := headRec.Body.String()
	if !strings.HasPrefix(strings.ToLower(headBody), "<!doctype html>") {
		t.Fatalf("headOnly HTML missing doctype: %.80q", headBody)
	}
	if cc := headRec.Header().Get("Cache-Control"); cc != "private, no-store" {
		t.Fatalf("headOnly Cache-Control = %q, want private, no-store", cc)
	}
	assertContainsAll(t, "headOnly", headBody,
		`<title>webDavao · Web community in Davao City</title>`,
		`<link rel="canonical" href="https://webdavao.org/"`,
		`<div id="root"></div>`,
	)
	assertContainsNone(t, "headOnly", headBody, `$_TSR`)

	// 5. Feeds, calendar/ICS, OpenAjang JSON, SEO endpoints, and Site API stay intact alongside SSR.
	eventsAtom := doRequest(t, handler, http.MethodGet, "/events.atom", http.StatusOK)
	if ct := eventsAtom.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/atom+xml") {
		t.Fatalf("/events.atom Content-Type = %q", ct)
	}
	assertContainsAll(t, "/events.atom", eventsAtom.Body.String(), "davao-web-meetup-sample")

	newsAtom := doRequest(t, handler, http.MethodGet, "/newsletter.atom", http.StatusOK)
	if ct := newsAtom.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/atom+xml") {
		t.Fatalf("/newsletter.atom Content-Type = %q", ct)
	}
	assertContainsAll(t, "/newsletter.atom", newsAtom.Body.String(), "issue-01-sample")

	eventsICS := doRequest(t, handler, http.MethodGet, "/events.ics", http.StatusOK)
	if ct := eventsICS.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/calendar") {
		t.Fatalf("/events.ics Content-Type = %q", ct)
	}
	assertContainsAll(t, "/events.ics", eventsICS.Body.String(), "BEGIN:VCALENDAR", "BEGIN:VEVENT")

	singleICS := doRequest(t, handler, http.MethodGet, "/events/davao-web-meetup-sample/event.ics", http.StatusOK)
	if ct := singleICS.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/calendar") {
		t.Fatalf("single event.ics Content-Type = %q", ct)
	}

	oaJSON := doRequest(t, handler, http.MethodGet, "/events/davao-web-meetup-sample/event.openajang.json", http.StatusOK)
	if ct := oaJSON.Header().Get("Content-Type"); !strings.HasPrefix(ct, openajang.MediaType) {
		t.Fatalf("openajang Content-Type = %q", ct)
	}
	assertContainsNone(t, "OpenAjang document", oaJSON.Body.String(), sourceURL, "2026-01-02T03:04:05Z")
	apiEvent := doRequest(t, handler, http.MethodGet, "/api/site/events/davao-web-meetup-sample", http.StatusOK)
	assertContainsAll(t, "event API", apiEvent.Body.String(), `"sourceUrl":"`+sourceURL+`"`, `"sourcePublishedAt":"2026-01-02T03:04:05Z"`)

	robots := doRequest(t, handler, http.MethodGet, "/robots.txt", http.StatusOK)
	assertContainsAll(t, "/robots.txt", robots.Body.String(), "Sitemap: https://webdavao.org/sitemap.xml")

	sitemapRec := doRequest(t, handler, http.MethodGet, "/sitemap.xml", http.StatusOK)
	if ct := sitemapRec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/xml") {
		t.Fatalf("/sitemap.xml Content-Type = %q", ct)
	}

	apiHome := doRequest(t, handler, http.MethodGet, "/api/site/home", http.StatusOK)
	var homePayload catalog.HomeResponse
	if err := json.Unmarshal(apiHome.Body.Bytes(), &homePayload); err != nil {
		t.Fatalf("decode /api/site/home: %v", err)
	}
	if homePayload.NextEvent == nil || homePayload.LatestIssue == nil {
		t.Fatalf("expected seeded nextEvent and latestIssue, got %+v", homePayload)
	}
}

func TestGojaSSRCacheInvalidationAndNotFoundExclusion(t *testing.T) {
	distDir := requireBuiltWebDist(t)
	app := newTestApp(t)
	if err := runSeed(app, false); err != nil {
		t.Fatalf("runSeed: %v", err)
	}
	counter := attachSubrequestCounter(app)
	registerSEO(app)
	registerStatic(app, distDir)
	handler := newTestHandler(t, app)

	// 1. Homepage: miss -> hit (loader count stays 1 on hit).
	home1 := doRequest(t, handler, http.MethodGet, "/", http.StatusOK)
	if got := counter.Count("/api/site/home"); got != 1 {
		t.Fatalf("home subrequests after miss = %d, want 1", got)
	}
	home2 := doRequest(t, handler, http.MethodGet, "/", http.StatusOK)
	if got := counter.Count("/api/site/home"); got != 1 {
		t.Fatalf("home subrequests after cache hit = %d, want 1", got)
	}
	if home1.Body.String() != home2.Body.String() {
		t.Fatal("cached homepage HTML differed from initial render")
	}

	// 2. Newsletter issue: miss -> hit -> newsletter_issues update invalidates -> fresh render.
	issuePath := "/newsletter/issue-01-sample"
	issueAPI := "/api/site/issues/issue-01-sample"
	doRequest(t, handler, http.MethodGet, issuePath, http.StatusOK)
	if got := counter.Count(issueAPI); got != 1 {
		t.Fatalf("issue subrequests after miss = %d, want 1", got)
	}
	doRequest(t, handler, http.MethodGet, issuePath, http.StatusOK)
	if got := counter.Count(issueAPI); got != 1 {
		t.Fatalf("issue subrequests after cache hit = %d, want 1", got)
	}

	issueRec, err := app.FindFirstRecordByData("newsletter_issues", "slug", "issue-01-sample")
	if err != nil {
		t.Fatalf("find sample issue: %v", err)
	}
	const updatedIssueTitle = "Updated Davao Dispatch #01"
	issueRec.Set("title", updatedIssueTitle)
	issueRec.Set("is_sample", false)
	if err := app.Save(issueRec); err != nil {
		t.Fatalf("save updated issue: %v", err)
	}

	issueAfter := doRequest(t, handler, http.MethodGet, issuePath, http.StatusOK)
	if got := counter.Count(issueAPI); got != 2 {
		t.Fatalf("issue subrequests after invalidation = %d, want 2", got)
	}
	assertContainsAll(t, "invalidated issue", issueAfter.Body.String(), updatedIssueTitle)
	assertContainsNone(t, "non-sample issue", issueAfter.Body.String(), `<meta name="robots" content="noindex"`)

	homeAfterIssue := doRequest(t, handler, http.MethodGet, "/", http.StatusOK)
	if got := counter.Count("/api/site/home"); got != 2 {
		t.Fatalf("home subrequests after issue invalidation = %d, want 2", got)
	}
	assertContainsAll(t, "invalidated home", homeAfterIssue.Body.String(), updatedIssueTitle)

	// The application keeps metadata-only requests outside the public homepage cache.
	for want := 3; want <= 4; want++ {
		rec := doRequest(t, handler, http.MethodGet, "/?headOnly=1", http.StatusOK)
		if got := counter.Count("/api/site/home"); got != want {
			t.Fatalf("headOnly home subrequests = %d, want %d", got, want)
		}
		if cc := rec.Header().Get("Cache-Control"); cc != "private, no-store" {
			t.Fatalf("headOnly Cache-Control = %q, want private, no-store", cc)
		}
		assertContainsNone(t, "headOnly cache policy", rec.Body.String(), `$_TSR`)
	}
	publicHome := doRequest(t, handler, http.MethodGet, "/", http.StatusOK)
	if got := counter.Count("/api/site/home"); got != 4 || publicHome.Body.String() != homeAfterIssue.Body.String() {
		t.Fatalf("headOnly requests changed the cached homepage (subrequests = %d)", got)
	}

	// 3. Nested collection invalidation (issue_picks) purges issue cache.
	picks, err := app.FindRecordsByFilter("issue_picks", "issue = {:id}", "sort", 1, 0, map[string]any{"id": issueRec.Id})
	if err != nil || len(picks) == 0 {
		t.Fatalf("find sample pick: err=%v len=%d", err, len(picks))
	}
	const updatedPickTitle = "Updated WebAssembly Guide Pick"
	picks[0].Set("title", updatedPickTitle)
	if err := app.Save(picks[0]); err != nil {
		t.Fatalf("save updated pick: %v", err)
	}
	issueAfterPick := doRequest(t, handler, http.MethodGet, issuePath, http.StatusOK)
	if got := counter.Count(issueAPI); got != 3 {
		t.Fatalf("issue subrequests after issue_picks invalidation = %d, want 3", got)
	}
	assertContainsAll(t, "invalidated issue pick", issueAfterPick.Body.String(), updatedPickTitle)

	// 4. Event detail (canonical trailing-slash URL): miss -> hit -> events update invalidates -> fresh render.
	eventPath := "/events/davao-web-meetup-sample/"
	eventAPI := "/api/site/events/davao-web-meetup-sample"
	doRequest(t, handler, http.MethodGet, eventPath, http.StatusOK)
	if got := counter.Count(eventAPI); got != 1 {
		t.Fatalf("event subrequests after miss = %d, want 1", got)
	}
	doRequest(t, handler, http.MethodGet, eventPath, http.StatusOK)
	if got := counter.Count(eventAPI); got != 1 {
		t.Fatalf("event subrequests after cache hit = %d, want 1", got)
	}

	evRec, err := app.FindFirstRecordByData("events", "slug", "davao-web-meetup-sample")
	if err != nil {
		t.Fatalf("find sample event: %v", err)
	}
	const updatedEventTitle = "Updated Davao Web Meetup 2027"
	evRec.Set("title", updatedEventTitle)
	if err := app.Save(evRec); err != nil {
		t.Fatalf("save updated event: %v", err)
	}

	eventAfter := doRequest(t, handler, http.MethodGet, eventPath, http.StatusOK)
	if got := counter.Count(eventAPI); got != 2 {
		t.Fatalf("event subrequests after invalidation = %d, want 2", got)
	}
	assertContainsAll(t, "invalidated event", eventAfter.Body.String(), updatedEventTitle)

	// 5. webDavao's 404 policy excludes missing issue/event responses from shared caching.
	for i := 1; i <= 2; i++ {
		rec := doRequest(t, handler, http.MethodGet, "/newsletter/does-not-exist", http.StatusNotFound)
		assertContainsAll(t, "missing issue 404", rec.Body.String(), "Page not found")
		if got := counter.Count("/api/site/issues/does-not-exist"); got != i {
			t.Fatalf("404 issue subrequests on attempt %d = %d, want %d (404 must not be cached)", i, got, i)
		}
	}
	for i := 1; i <= 2; i++ {
		rec := doRequest(t, handler, http.MethodGet, "/events/does-not-exist/", http.StatusNotFound)
		assertContainsAll(t, "missing event 404", rec.Body.String(), "Page not found")
		if got := counter.Count("/api/site/events/does-not-exist"); got != i {
			t.Fatalf("404 event subrequests on attempt %d = %d, want %d (404 must not be cached)", i, got, i)
		}
	}
}

func TestSiteCacheUsesAllowedRoutesAndCurrentOrigin(t *testing.T) {
	dir := stubSiteDir(t, `globalThis.__PB_SSR__ = {async fetch(req) {
		await fetch("/api/site/info");
		return new Response(new URL(req.url).origin);
	}};`)
	app := newTestApp(t)
	counter := attachSubrequestCounter(app)
	registerStatic(app, dir)
	handler := newTestHandler(t, app)
	for _, tc := range []struct {
		path string
		want int
	}{
		{"/events", 1},
		{"/events", 1},
		{"/events?", 2},
		{"/events?", 3},
		{"/submit", 4},
		{"/submit", 5},
		{"/events", 5},
	} {
		doRequest(t, handler, http.MethodGet, tc.path, http.StatusOK)
		if got := counter.Count("/api/site/info"); got != tc.want {
			t.Fatalf("after GET %s, subrequests = %d, want %d", tc.path, got, tc.want)
		}
	}
	const origin = "https://updated.example"
	t.Setenv("PUBLIC_ORIGIN", origin)
	rec := doRequest(t, handler, http.MethodGet, "/events", http.StatusOK)
	if got := rec.Body.String(); got != origin {
		t.Fatalf("rendered origin = %q, want %q", got, origin)
	}
}
