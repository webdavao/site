package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tests"

	"github.com/webdavao/site/server/internal/catalog"
	"github.com/webdavao/site/server/internal/openajang"
	"github.com/webdavao/site/server/internal/siteconfig"
	_ "github.com/webdavao/site/server/migrations"
)

func newTestApp(t *testing.T) *tests.TestApp {
	t.Helper()
	t.Setenv("PUBLIC_ORIGIN", "https://webdavao.org")
	app, err := tests.NewTestApp(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Cleanup)
	registerSiteAPI(app)
	registerOpenAjang(app)
	return app
}

func newTestHandler(t *testing.T, app *tests.TestApp) http.Handler {
	t.Helper()
	r, err := apis.NewRouter(app)
	if err != nil {
		t.Fatal(err)
	}
	se := &core.ServeEvent{
		App:    app,
		Router: r,
	}
	var mux http.Handler
	if err := app.OnServe().Trigger(se, func(e *core.ServeEvent) error {
		var buildErr error
		mux, buildErr = r.BuildMux()
		return buildErr
	}); err != nil {
		t.Fatal(err)
	}
	if mux == nil {
		var buildErr error
		mux, buildErr = r.BuildMux()
		if buildErr != nil {
			t.Fatal(buildErr)
		}
	}
	return mux
}

func doRequest(t *testing.T, handler http.Handler, method, path string, expectedStatus int) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(method, path, nil)
	handler.ServeHTTP(rec, req)
	if rec.Code != expectedStatus {
		t.Fatalf("%s %s status = %d, want %d; body=%s", method, path, rec.Code, expectedStatus, rec.Body.String())
	}
	return rec
}

func TestOpenAjangJSONAndHooks(t *testing.T) {
	app := newTestApp(t)
	if err := runSeed(app, false); err != nil {
		t.Fatalf("runSeed failed: %v", err)
	}
	// Idempotent second run should succeed without duplicating records.
	if err := runSeed(app, false); err != nil {
		t.Fatalf("second runSeed failed: %v", err)
	}

	// Verify openajang_id auto-generated and immutable after publish.
	meetup, err := app.FindFirstRecordByData("events", "slug", "davao-web-meetup-sample")
	if err != nil {
		t.Fatalf("find meetup: %v", err)
	}
	if got, want := meetup.GetString("openajang_id"), "https://webdavao.org/events/davao-web-meetup-sample/"; got != want {
		t.Fatalf("openajang_id = %q, want %q", got, want)
	}
	meetup.Set("openajang_id", "https://webdavao.org/events/changed/")
	if err := app.Save(meetup); err == nil {
		t.Fatal("expected error changing openajang_id on published event, got nil")
	}

	// Create an unpublished draft event and verify it returns 404.
	eventsCol, err := app.FindCollectionByNameOrId("events")
	if err != nil {
		t.Fatal(err)
	}
	draft := core.NewRecord(eventsCol)
	draft.Set("slug", "secret-draft")
	draft.Set("title", "Unpublished Draft")
	draft.Set("status", "scheduled")
	draft.Set("starts_at", "2027-01-10T14:00:00+08:00")
	draft.Set("location_type", "virtual")
	draft.Set("online_url", "https://webdavao.org")
	draft.Set("published", false)
	if err := app.Save(draft); err != nil {
		t.Fatal(err)
	}

	h := newTestHandler(t, app)
	doRequest(t, h, http.MethodGet, "/events/secret-draft/event.openajang.json", http.StatusNotFound)

	// Verify published event OpenAjang JSON representation.
	rec := doRequest(t, h, http.MethodGet, "/events/davao-web-meetup-sample/event.openajang.json", http.StatusOK)
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, openajang.MediaType) {
		t.Fatalf("Content-Type = %q, want %s", ct, openajang.MediaType)
	}
	if cors := rec.Header().Get("Access-Control-Allow-Origin"); cors != "*" {
		t.Fatalf("Access-Control-Allow-Origin = %q, want *", cors)
	}

	var doc map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &doc); err != nil {
		t.Fatalf("unmarshal json: %v", err)
	}
	if doc["$schema"] != openajang.SchemaURL {
		t.Fatalf("$schema = %v, want %s", doc["$schema"], openajang.SchemaURL)
	}
	if doc["openajang"] != openajang.Version {
		t.Fatalf("openajang = %v, want %s", doc["openajang"], openajang.Version)
	}
	if doc["type"] != "event" {
		t.Fatalf("type = %v, want event", doc["type"])
	}
	for _, req := range []string{"openajang", "type", "url", "title", "status", "starts_at", "location", "organizer", "updated_at"} {
		if _, ok := doc[req]; !ok {
			t.Fatalf("missing required OpenAjang 0.1 field %q", req)
		}
	}
	if doc["id"] != "https://webdavao.org/events/davao-web-meetup-sample/" {
		t.Fatalf("id = %v", doc["id"])
	}
	if doc["status"] != "scheduled" {
		t.Fatalf("status = %v, want scheduled", doc["status"])
	}
	img, ok := doc["image"].(map[string]any)
	if !ok || !strings.HasPrefix(img["url"].(string), "https://webdavao.org/api/files/events/") {
		t.Fatalf("image = %#v, want absolute /api/files/events/ URL", doc["image"])
	}
	loc, ok := doc["location"].(map[string]any)
	if !ok || loc["type"] != "physical" || loc["physical"] == nil {
		t.Fatalf("location = %#v, want physical", doc["location"])
	}
	org, ok := doc["organizer"].(map[string]any)
	if !ok || org["name"] != "webDavao" {
		t.Fatalf("organizer = %#v", doc["organizer"])
	}
}

func TestICalendarExportAndRules(t *testing.T) {
	app := newTestApp(t)
	if err := runSeed(app, false); err != nil {
		t.Fatal(err)
	}

	eventsCol, err := app.FindCollectionByNameOrId("events")
	if err != nil {
		t.Fatal(err)
	}

	// Postponed event must be omitted from /events.ics and 404 on /event.ics.
	postponed := core.NewRecord(eventsCol)
	postponed.Set("slug", "postponed-meetup")
	postponed.Set("title", "Postponed Meetup")
	postponed.Set("status", "postponed")
	postponed.Set("starts_at", "2027-02-10T14:00:00+08:00")
	postponed.Set("ends_at", "2027-02-10T16:00:00+08:00")
	postponed.Set("location_type", "virtual")
	postponed.Set("online_url", "https://webdavao.org")
	postponed.Set("published", true)
	if err := app.Save(postponed); err != nil {
		t.Fatal(err)
	}

	// Event missing ends_at must be omitted from /events.ics and 404 on /event.ics.
	noEnd := core.NewRecord(eventsCol)
	noEnd.Set("slug", "no-end-meetup")
	noEnd.Set("title", "No End Meetup")
	noEnd.Set("status", "scheduled")
	noEnd.Set("starts_at", "2027-02-15T14:00:00+08:00")
	noEnd.Set("location_type", "virtual")
	noEnd.Set("online_url", "https://webdavao.org")
	noEnd.Set("published", true)
	if err := app.Save(noEnd); err != nil {
		t.Fatal(err)
	}

	h := newTestHandler(t, app)
	doRequest(t, h, http.MethodGet, "/events/postponed-meetup/event.ics", http.StatusNotFound)
	doRequest(t, h, http.MethodGet, "/events/no-end-meetup/event.ics", http.StatusNotFound)

	// Valid timed event returns RFC 5545 calendar.
	rec := doRequest(t, h, http.MethodGet, "/events/davao-web-meetup-sample/event.ics", http.StatusOK)
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/calendar") {
		t.Fatalf("Content-Type = %q", ct)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "\r\n") {
		t.Fatal("expected CRLF line endings in ICS output")
	}
	if !strings.Contains(body, "BEGIN:VCALENDAR\r\n") || !strings.Contains(body, "BEGIN:VEVENT\r\n") {
		t.Fatalf("missing VCALENDAR/VEVENT markers:\n%s", body)
	}
	if !strings.Contains(body, "PRODID:"+siteconfig.ICSProdID+"\r\n") {
		t.Fatalf("missing PRODID %q:\n%s", siteconfig.ICSProdID, body)
	}

	// Multi-event calendar includes sample events but excludes postponed and no-end events.
	allICS := doRequest(t, h, http.MethodGet, "/events.ics", http.StatusOK)
	allBody := allICS.Body.String()
	if !strings.Contains(allBody, "davao-web-meetup-sample") || !strings.Contains(allBody, "openajang-workshop-sample") {
		t.Fatalf("expected seeded events in /events.ics:\n%s", allBody)
	}
	if strings.Contains(allBody, "postponed-meetup") || strings.Contains(allBody, "no-end-meetup") {
		t.Fatalf("unexpected postponed/no-end event in /events.ics:\n%s", allBody)
	}
}

func TestAtomFeeds(t *testing.T) {
	app := newTestApp(t)
	if err := runSeed(app, false); err != nil {
		t.Fatal(err)
	}

	h := newTestHandler(t, app)
	eventsAtom := doRequest(t, h, http.MethodGet, "/events.atom", http.StatusOK)
	if ct := eventsAtom.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/atom+xml") {
		t.Fatalf("/events.atom Content-Type = %q", ct)
	}
	eb := eventsAtom.Body.String()
	if !strings.Contains(eb, `type="application/vnd.openajang+json"`) || !strings.Contains(eb, `https://webdavao.org/events/davao-web-meetup-sample/event.openajang.json`) {
		t.Fatalf("/events.atom missing openajang alternate link:\n%s", eb)
	}

	newsAtom := doRequest(t, h, http.MethodGet, "/newsletter.atom", http.StatusOK)
	if ct := newsAtom.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/atom+xml") {
		t.Fatalf("/newsletter.atom Content-Type = %q", ct)
	}
	nb := newsAtom.Body.String()
	if !strings.Contains(nb, "https://webdavao.org/newsletter/issue-01-sample") {
		t.Fatalf("/newsletter.atom missing sample issue link:\n%s", nb)
	}
}

func TestSiteAPIEndpoints(t *testing.T) {
	app := newTestApp(t)
	if err := runSeed(app, false); err != nil {
		t.Fatal(err)
	}

	h := newTestHandler(t, app)
	homeRec := doRequest(t, h, http.MethodGet, "/api/site/home", http.StatusOK)
	var home catalog.HomeResponse
	if err := json.Unmarshal(homeRec.Body.Bytes(), &home); err != nil {
		t.Fatal(err)
	}
	if home.Site.Origin != "https://webdavao.org" || home.Site.ContactEmail != "hello@webdavao.org" {
		t.Fatalf("unexpected site info: %#v", home.Site)
	}
	if home.NextEvent == nil || home.NextEvent.Slug != "davao-web-meetup-sample" {
		t.Fatalf("unexpected nextEvent: %#v", home.NextEvent)
	}
	if home.LatestIssue == nil || home.LatestIssue.Slug != "issue-01-sample" {
		t.Fatalf("unexpected latestIssue: %#v", home.LatestIssue)
	}

	issuesRec := doRequest(t, h, http.MethodGet, "/api/site/issues", http.StatusOK)
	var issuesBody struct {
		Items []catalog.IssueSummary `json:"items"`
	}
	if err := json.Unmarshal(issuesRec.Body.Bytes(), &issuesBody); err != nil {
		t.Fatal(err)
	}
	if len(issuesBody.Items) != 1 {
		t.Fatalf("issues count = %d, want 1", len(issuesBody.Items))
	}

	issueRec := doRequest(t, h, http.MethodGet, "/api/site/issues/issue-01-sample", http.StatusOK)
	var issueBody struct {
		Issue catalog.IssueDetail `json:"issue"`
		Prev  *catalog.IssueNav   `json:"prev"`
		Next  *catalog.IssueNav   `json:"next"`
	}
	if err := json.Unmarshal(issueRec.Body.Bytes(), &issueBody); err != nil {
		t.Fatal(err)
	}
	if len(issueBody.Issue.Picks) != 3 || len(issueBody.Issue.Events) != 3 || len(issueBody.Issue.FeaturedProjects) != 1 {
		t.Fatalf("unexpected issue counts: picks=%d events=%d projects=%d",
			len(issueBody.Issue.Picks), len(issueBody.Issue.Events), len(issueBody.Issue.FeaturedProjects))
	}
	if issueBody.Issue.Events[0].LocalEventSlug != "davao-web-meetup-sample" {
		t.Fatalf("expected linked localEventSlug on first issue event, got %q", issueBody.Issue.Events[0].LocalEventSlug)
	}

	eventsRec := doRequest(t, h, http.MethodGet, "/api/site/events", http.StatusOK)
	var eventsBody struct {
		Items []catalog.EventDetail `json:"items"`
	}
	if err := json.Unmarshal(eventsRec.Body.Bytes(), &eventsBody); err != nil {
		t.Fatal(err)
	}
	if len(eventsBody.Items) != 2 {
		t.Fatalf("events count = %d, want 2", len(eventsBody.Items))
	}

	doRequest(t, h, http.MethodGet, "/api/site/events/openajang-workshop-sample", http.StatusOK)
}
