package catalog

import (
	"encoding/base64"
	"testing"

	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tests"
	"github.com/pocketbase/pocketbase/tools/filesystem"
	"github.com/webdavao/site/server/internal/issuedoc"
	_ "github.com/webdavao/site/server/migrations"
)

func TestLoadPublishedIssuesBulkCounts(t *testing.T) {
	app, err := tests.NewTestApp(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Cleanup)

	projCol, _ := app.FindCollectionByNameOrId("featured_projects")
	proj := core.NewRecord(projCol)
	proj.Set("name", "Davao Tool")
	proj.Set("url", "https://tool.davao.example")
	proj.Set("summary", "A handy tool.")
	proj.Set("featured", true)
	if err := app.Save(proj); err != nil {
		t.Fatal(err)
	}

	issuesCol, _ := app.FindCollectionByNameOrId("newsletter_issues")
	i1 := core.NewRecord(issuesCol)
	i1.Set("slug", "issue-01")
	i1.Set("issue_number", 1)
	i1.Set("title", "Issue One")
	i1.Set("status", "published")
	i1.Set("published_at", "2027-01-01")
	i1.Set("featured_projects", []string{proj.Id})
	if err := app.Save(i1); err != nil {
		t.Fatal(err)
	}

	i2 := core.NewRecord(issuesCol)
	i2.Set("slug", "issue-02")
	i2.Set("issue_number", 2)
	i2.Set("title", "Issue Two")
	i2.Set("status", "published")
	i2.Set("published_at", "2027-01-08")
	if err := app.Save(i2); err != nil {
		t.Fatal(err)
	}

	picksCol, _ := app.FindCollectionByNameOrId("issue_picks")
	for idx := range 2 {
		p := core.NewRecord(picksCol)
		p.Set("issue", i1.Id)
		p.Set("kind", "link")
		p.Set("title", "Pick")
		p.Set("url", "https://example.org")
		p.Set("sort", idx)
		if err := app.Save(p); err != nil {
			t.Fatal(err)
		}
	}

	eventsCol, _ := app.FindCollectionByNameOrId("issue_events")
	ev := core.NewRecord(eventsCol)
	ev.Set("issue", i1.Id)
	ev.Set("title", "Meetup")
	ev.Set("scope", "davao")
	if err := app.Save(ev); err != nil {
		t.Fatal(err)
	}

	items, err := LoadPublishedIssues(app)
	if err != nil {
		t.Fatalf("LoadPublishedIssues failed: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("got %d issues, want 2", len(items))
	}
	// Sorted newest first: issue-02 then issue-01
	if items[0].Slug != "issue-02" || items[0].PicksCount != 0 || items[0].EventsCount != 0 || items[0].ProjectsCount != 0 {
		t.Fatalf("unexpected issue-02 summary: %+v", items[0])
	}
	if items[1].Slug != "issue-01" || items[1].PicksCount != 2 || items[1].EventsCount != 1 || items[1].ProjectsCount != 1 {
		t.Fatalf("unexpected issue-01 summary: %+v", items[1])
	}
}

func TestBuildIssueDetailBlocksPostersAndOpenAjang(t *testing.T) {
	app, err := tests.NewTestApp(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Cleanup)

	rawPNG, err := base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==")
	if err != nil {
		t.Fatal(err)
	}
	rawWebP, err := base64.StdEncoding.DecodeString("UklGRh4AAABXRUJQVlA4TBEAAAAvAAAAAAfQ//73v/+BiOh/AAA=")
	if err != nil {
		t.Fatal(err)
	}

	eventsCol, _ := app.FindCollectionByNameOrId("events")
	ev1 := core.NewRecord(eventsCol)
	ev1.Set("slug", "ev-png")
	ev1.Set("title", "PNG Event")
	ev1.Set("status", "scheduled")
	ev1.Set("starts_at", "2027-02-01T10:00:00+08:00")
	ev1.Set("ends_at", "2027-02-01T12:00:00+08:00")
	ev1.Set("location_type", "physical")
	ev1.Set("published", true)
	f1, _ := filesystem.NewFileFromBytes(rawPNG, "one.png")
	ev1.Set("cover_image", f1)
	if err := app.Save(ev1); err != nil {
		t.Fatal(err)
	}

	ev2 := core.NewRecord(eventsCol)
	ev2.Set("slug", "ev-webp")
	ev2.Set("title", "WebP Event")
	ev2.Set("status", "scheduled")
	ev2.Set("starts_at", "2027-02-08T10:00:00+08:00")
	ev2.Set("location_type", "physical")
	ev2.Set("published", true)
	f2, _ := filesystem.NewFileFromBytes(rawWebP, "two.webp")
	ev2.Set("cover_image", f2)
	if err := app.Save(ev2); err != nil {
		t.Fatal(err)
	}

	issuesCol, _ := app.FindCollectionByNameOrId("newsletter_issues")
	issue := core.NewRecord(issuesCol)
	issue.Set("slug", "legacy-issue")
	issue.Set("issue_number", 10)
	issue.Set("title", "Legacy Issue")
	issue.Set("intro", "Opening para.\n\nSecond para.")
	issue.Set("status", "published")
	issue.Set("email_subject", "Custom subject override")
	if err := app.Save(issue); err != nil {
		t.Fatal(err)
	}

	picksCol, _ := app.FindCollectionByNameOrId("issue_picks")
	p := core.NewRecord(picksCol)
	p.Set("issue", issue.Id)
	p.Set("kind", "article")
	p.Set("title", "Great Article")
	p.Set("url", "https://example.org/article")
	p.Set("note", "Worth reading.")
	if err := app.Save(p); err != nil {
		t.Fatal(err)
	}

	ieCol, _ := app.FindCollectionByNameOrId("issue_events")
	for idx, rec := range []*core.Record{ev1, ev2} {
		ie := core.NewRecord(ieCol)
		ie.Set("issue", issue.Id)
		ie.Set("event", rec.Id)
		ie.Set("scope", "davao")
		ie.Set("sort", idx)
		if err := app.Save(ie); err != nil {
			t.Fatal(err)
		}
	}
	ext := core.NewRecord(ieCol)
	ext.Set("issue", issue.Id)
	ext.Set("title", "Partner Conf")
	ext.Set("url", "https://partner.example/conf")
	ext.Set("scope", "ph")
	ext.Set("openajang_url", "https://partner.example/conf/event.openajang.json")
	ext.Set("ics_url", "https://partner.example/conf/event.ics")
	ext.Set("sort", 2)
	if err := app.Save(ext); err != nil {
		t.Fatal(err)
	}

	detail, _, err := LoadIssueBySlug(app, "legacy-issue", false)
	if err != nil {
		t.Fatalf("LoadIssueBySlug: %v", err)
	}
	if detail.SendState != "unsent" {
		t.Fatalf("default SendState = %q, want unsent", detail.SendState)
	}
	if detail.EmailSubject != "Custom subject override" {
		t.Fatalf("EmailSubject = %q", detail.EmailSubject)
	}
	if detail.Document.Version != 1 || len(detail.Document.Blocks) != 4 {
		t.Fatalf("expected 4 normalized blocks (2 intro + heading + 1 pick), got %+v", detail.Document)
	}
	if detail.Events[0].PosterURL == "" || detail.Events[1].PosterURL == "" {
		t.Fatalf("expected posters on ALL linked events, got ev0=%q ev1=%q", detail.Events[0].PosterURL, detail.Events[1].PosterURL)
	}
	if detail.Events[0].LocalEventOpenAjangURL != "/events/ev-png/event.openajang.json" ||
		detail.Events[0].LocalEventIcsURL != "/events/ev-png/event.ics" {
		t.Fatalf("unexpected local event links: %+v", detail.Events[0])
	}
	if detail.Events[2].OpenAjangURL != "https://partner.example/conf/event.openajang.json" ||
		detail.Events[2].IcsURL != "https://partner.example/conf/event.ics" {
		t.Fatalf("unexpected external OpenAjang links: %+v", detail.Events[2])
	}

	// Stored blocks take precedence over legacy intro/picks.
	explicit := issuedoc.Document{
		Version: 1,
		Blocks:  []issuedoc.Block{{ID: "only", Type: "heading", Level: 2, Text: "Structured"}},
	}
	issue.Set("blocks", explicit)
	if err := app.Save(issue); err != nil {
		t.Fatal(err)
	}
	detail2, _, err := LoadIssueBySlug(app, "legacy-issue", false)
	if err != nil {
		t.Fatal(err)
	}
	if len(detail2.Document.Blocks) != 1 || detail2.Document.Blocks[0].ID != "only" {
		t.Fatalf("expected explicit blocks verbatim, got %+v", detail2.Document)
	}
}
