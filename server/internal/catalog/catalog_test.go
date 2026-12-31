package catalog

import (
	"testing"

	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tests"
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
