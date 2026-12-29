package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
	"github.com/pocketbase/pocketbase/tools/types"
)

func init() {
	m.Register(up, down)
}

func up(app core.App) error {
	autodates := func() []core.Field {
		return []core.Field{
			&core.AutodateField{Name: "created", OnCreate: true},
			&core.AutodateField{Name: "updated", OnCreate: true, OnUpdate: true},
		}
	}

	imageMimeTypes := []string{
		"image/png",
		"image/jpeg",
		"image/webp",
		"image/svg+xml",
	}

	events := core.NewBaseCollection("events")
	events.ListRule = types.Pointer("published = true")
	events.ViewRule = types.Pointer("published = true")
	events.Fields.Add(
		&core.TextField{Name: "slug", Required: true, Max: 120},
		&core.TextField{Name: "openajang_id", Max: 512},
		&core.TextField{Name: "title", Required: true, Max: 255},
		&core.TextField{Name: "summary", Max: 1000},
		&core.TextField{Name: "description", Max: 20000},
		&core.SelectField{
			Name:      "status",
			Required:  true,
			MaxSelect: 1,
			Values:    []string{"scheduled", "cancelled", "postponed", "rescheduled", "completed"},
		},
		&core.TextField{Name: "status_note", Max: 500},
		&core.TextField{Name: "starts_at", Required: true, Max: 64},
		&core.TextField{Name: "ends_at", Max: 64},
		&core.TextField{Name: "time_zone", Max: 64},
		&core.TextField{Name: "previous_starts_at", Max: 64},
		&core.SelectField{
			Name:      "location_type",
			Required:  true,
			MaxSelect: 1,
			Values:    []string{"physical", "virtual", "hybrid"},
		},
		&core.TextField{Name: "venue_name", Max: 255},
		&core.TextField{Name: "venue_address", Max: 255},
		&core.TextField{Name: "venue_locality", Max: 120},
		&core.TextField{Name: "venue_region", Max: 120},
		&core.TextField{Name: "venue_country", Max: 120},
		&core.TextField{Name: "venue_url", Max: 512},
		&core.TextField{Name: "venue_status", Max: 64},
		&core.TextField{Name: "venue_instructions", Max: 1000},
		&core.TextField{Name: "online_url", Max: 512},
		&core.TextField{Name: "online_platform", Max: 120},
		&core.TextField{Name: "online_instructions", Max: 1000},
		&core.TextField{Name: "registration_url", Max: 512},
		&core.TextField{Name: "registration_label", Max: 120},
		&core.TextField{Name: "registration_instructions", Max: 1000},
		&core.TextField{Name: "organizer_name", Max: 255},
		&core.TextField{Name: "organizer_url", Max: 512},
		&core.FileField{
			Name:      "cover_image",
			MaxSelect: 1,
			MaxSize:   5 * 1024 * 1024,
			MimeTypes: imageMimeTypes,
			Protected: false,
		},
		&core.TextField{Name: "tags", Max: 500},
		&core.BoolField{Name: "published"},
		&core.BoolField{Name: "is_sample"},
	)
	events.Fields.Add(autodates()...)
	events.AddIndex("idx_events_slug", true, "slug", "")
	events.AddIndex("idx_events_openajang_id", true, "openajang_id", "openajang_id != ''")
	if err := app.Save(events); err != nil {
		return err
	}

	featuredProjects := core.NewBaseCollection("featured_projects")
	featuredProjects.ListRule = types.Pointer("featured = true")
	featuredProjects.ViewRule = types.Pointer("featured = true")
	featuredProjects.Fields.Add(
		&core.TextField{Name: "name", Required: true, Max: 255},
		&core.URLField{Name: "url", Required: true},
		&core.URLField{Name: "repo_url"},
		&core.TextField{Name: "builder", Max: 255},
		&core.TextField{Name: "summary", Required: true, Max: 2000},
		&core.FileField{
			Name:      "screenshot",
			MaxSelect: 1,
			MaxSize:   5 * 1024 * 1024,
			MimeTypes: imageMimeTypes,
			Protected: false,
		},
		&core.BoolField{Name: "featured"},
		&core.BoolField{Name: "is_sample"},
		&core.NumberField{Name: "sort", OnlyInt: true},
	)
	featuredProjects.Fields.Add(autodates()...)
	if err := app.Save(featuredProjects); err != nil {
		return err
	}

	newsletterIssues := core.NewBaseCollection("newsletter_issues")
	newsletterIssues.Fields.Add(
		&core.TextField{Name: "slug", Required: true, Max: 120},
		&core.NumberField{Name: "issue_number", Required: true, OnlyInt: true, Min: types.Pointer(1.0)},
		&core.TextField{Name: "title", Required: true, Max: 255},
		&core.TextField{Name: "summary", Max: 1000},
		&core.TextField{Name: "intro", Max: 10000},
		&core.SelectField{
			Name:      "status",
			Required:  true,
			MaxSelect: 1,
			Values:    []string{"draft", "published"},
		},
		&core.TextField{Name: "published_at", Max: 64},
		&core.RelationField{
			Name:         "featured_projects",
			CollectionId: featuredProjects.Id,
			MaxSelect:    10,
		},
		&core.BoolField{Name: "is_sample"},
		&core.TextField{Name: "sent_at", Max: 64},
		&core.TextField{Name: "resend_broadcast_id", Max: 255},
	)
	newsletterIssues.Fields.Add(autodates()...)
	newsletterIssues.AddIndex("idx_newsletter_issues_slug", true, "slug", "")
	newsletterIssues.AddIndex("idx_newsletter_issues_number", true, "issue_number", "")
	if err := app.Save(newsletterIssues); err != nil {
		return err
	}

	issuePicks := core.NewBaseCollection("issue_picks")
	issuePicks.Fields.Add(
		&core.RelationField{
			Name:          "issue",
			CollectionId:  newsletterIssues.Id,
			Required:      true,
			CascadeDelete: true,
			MaxSelect:     1,
		},
		&core.SelectField{
			Name:      "kind",
			Required:  true,
			MaxSelect: 1,
			Values:    []string{"demo", "article", "launch", "link"},
		},
		&core.TextField{Name: "title", Required: true, Max: 255},
		&core.URLField{Name: "url", Required: true},
		&core.TextField{Name: "note", Max: 2000},
		&core.TextField{Name: "content", Max: 20000},
		&core.NumberField{Name: "sort", OnlyInt: true},
	)
	issuePicks.Fields.Add(autodates()...)
	issuePicks.AddIndex("idx_issue_picks_issue_sort", false, "issue, sort", "")
	if err := app.Save(issuePicks); err != nil {
		return err
	}

	issueEvents := core.NewBaseCollection("issue_events")
	issueEvents.Fields.Add(
		&core.RelationField{
			Name:          "issue",
			CollectionId:  newsletterIssues.Id,
			Required:      true,
			CascadeDelete: true,
			MaxSelect:     1,
		},
		&core.RelationField{
			Name:         "event",
			CollectionId: events.Id,
			MaxSelect:    1,
		},
		&core.TextField{Name: "title", Max: 255},
		&core.TextField{Name: "url", Max: 512},
		&core.TextField{Name: "when_label", Max: 255},
		&core.TextField{Name: "location_label", Max: 255},
		&core.SelectField{
			Name:      "scope",
			Required:  true,
			MaxSelect: 1,
			Values:    []string{"davao", "ph", "online"},
		},
		&core.TextField{Name: "organizer", Max: 255},
		&core.TextField{Name: "note", Max: 2000},
		&core.NumberField{Name: "sort", OnlyInt: true},
	)
	issueEvents.Fields.Add(autodates()...)
	issueEvents.AddIndex("idx_issue_events_issue_sort", false, "issue, sort", "")
	if err := app.Save(issueEvents); err != nil {
		return err
	}

	subscribers := core.NewBaseCollection("subscribers")
	subscribers.Fields.Add(
		&core.EmailField{Name: "email", Required: true},
		&core.TextField{Name: "source", Max: 120},
		&core.TextField{Name: "resend_contact_id", Max: 255},
		&core.SelectField{
			Name:      "status",
			Required:  true,
			MaxSelect: 1,
			Values:    []string{"active", "unsubscribed", "pending_sync"},
		},
	)
	subscribers.Fields.Add(autodates()...)
	subscribers.AddIndex("idx_subscribers_email", true, "email", "")
	if err := app.Save(subscribers); err != nil {
		return err
	}

	submissions := core.NewBaseCollection("submissions")
	submissions.Fields.Add(
		&core.SelectField{
			Name:      "kind",
			Required:  true,
			MaxSelect: 1,
			Values:    []string{"project", "event"},
		},
		&core.TextField{Name: "title", Required: true, Max: 255},
		&core.URLField{Name: "url", Required: true},
		&core.TextField{Name: "location_label", Max: 255},
		&core.TextField{Name: "when_label", Max: 255},
		&core.TextField{Name: "description", Required: true, Max: 5000},
		&core.TextField{Name: "submitter_name", Max: 255},
		&core.EmailField{Name: "submitter_email"},
		&core.SelectField{
			Name:      "status",
			Required:  true,
			MaxSelect: 1,
			Values:    []string{"new", "reviewed", "featured", "archived"},
		},
		&core.BoolField{Name: "notified"},
	)
	submissions.Fields.Add(autodates()...)
	return app.Save(submissions)
}

func down(app core.App) error {
	names := []string{
		"submissions",
		"subscribers",
		"issue_events",
		"issue_picks",
		"newsletter_issues",
		"featured_projects",
		"events",
	}
	for _, name := range names {
		c, err := app.FindCollectionByNameOrId(name)
		if err != nil {
			continue
		}
		if err := app.Delete(c); err != nil {
			return err
		}
	}
	return nil
}
