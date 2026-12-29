package main

import (
	_ "embed"
	"fmt"
	"time"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tools/filesystem"
	"github.com/spf13/cobra"

	"github.com/webdavao/site/server/internal/siteconfig"
)

//go:embed seed-assets/meetup-poster.png
var sampleMeetupPoster []byte

func registerSeedCommand(app *pocketbase.PocketBase) {
	var reset bool
	cmd := &cobra.Command{
		Use:   "seed",
		Short: "Seed idempotent sample events, featured project, and newsletter issue for local development",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.Bootstrap(); err != nil {
				return err
			}
			return runSeed(app, reset)
		},
	}
	cmd.Flags().BoolVar(&reset, "reset", false, "Delete existing sample records before seeding")
	app.RootCmd.AddCommand(cmd)
}

func deleteSampleRecords(app core.App) error {
	for _, col := range []string{"newsletter_issues", "featured_projects", "events"} {
		records, err := app.FindRecordsByFilter(col, "is_sample = true", "", 0, 0)
		if err != nil {
			return err
		}
		for _, r := range records {
			if err := app.Delete(r); err != nil {
				return err
			}
		}
	}
	return nil
}

func findOrNewBySlug(app core.App, collectionName, slug string) (*core.Record, bool, error) {
	records, err := app.FindRecordsByFilter(
		collectionName,
		"slug = {:slug}",
		"",
		1,
		0,
		dbx.Params{"slug": slug},
	)
	if err != nil {
		return nil, false, err
	}
	if len(records) > 0 {
		return records[0], true, nil
	}
	col, err := app.FindCollectionByNameOrId(collectionName)
	if err != nil {
		return nil, false, err
	}
	return core.NewRecord(col), false, nil
}

func runSeed(app core.App, reset bool) error {
	if reset {
		if err := deleteSampleRecords(app); err != nil {
			return fmt.Errorf("reset sample records: %w", err)
		}
	}

	manila, err := time.LoadLocation("Asia/Manila")
	if err != nil {
		manila = time.FixedZone("PST", 8*3600)
	}
	now := time.Now().In(manila)

	meetupDay := now.AddDate(0, 0, 14)
	meetupStart := time.Date(meetupDay.Year(), meetupDay.Month(), meetupDay.Day(), 14, 0, 0, 0, manila)
	meetupEnd := time.Date(meetupDay.Year(), meetupDay.Month(), meetupDay.Day(), 17, 0, 0, 0, manila)

	workshopDay := now.AddDate(0, 0, 35)
	workshopStart := time.Date(workshopDay.Year(), workshopDay.Month(), workshopDay.Day(), 18, 0, 0, 0, manila)
	workshopEnd := time.Date(workshopDay.Year(), workshopDay.Month(), workshopDay.Day(), 20, 0, 0, 0, manila)

	// 1. Sample Event 1: Physical meetup with 1:1 SVG poster
	meetupSlug := "davao-web-meetup-sample"
	meetup, exists, err := findOrNewBySlug(app, "events", meetupSlug)
	if err != nil {
		return err
	}
	if !exists {
		meetup.Set("slug", meetupSlug)
		meetup.Set("title", "Davao Web Meetup: Local-First & Modern CSS (Sample)")
		meetup.Set("summary", "Sample afternoon meetup in Davao City covering local-first sync patterns, modern CSS layout primitives, and lightning demos from local builders.")
		meetup.Set("description", "This is a sample event seeded for local testing.\n\nWe will walk through practical local-first web architecture, CSS subgrid and container queries, and open the floor for 5-minute lightning demos from Davao developers and students.")
		meetup.Set("status", "scheduled")
		meetup.Set("starts_at", meetupStart.Format(time.RFC3339))
		meetup.Set("ends_at", meetupEnd.Format(time.RFC3339))
		meetup.Set("time_zone", "Asia/Manila")
		meetup.Set("location_type", "physical")
		meetup.Set("venue_name", "Davao Tech Hub (Sample Venue)")
		meetup.Set("venue_address", "J.P. Laurel Ave, Bajada")
		meetup.Set("venue_locality", "Davao City")
		meetup.Set("venue_region", "Davao Region")
		meetup.Set("venue_country", "PH")
		meetup.Set("venue_status", "confirmed")
		meetup.Set("venue_instructions", "Check in at the ground floor lobby. Doors open 20 minutes before the first talk.")
		meetup.Set("registration_url", "https://webdavao.org/submit")
		meetup.Set("registration_label", "RSVP (Sample)")
		meetup.Set("registration_instructions", "Sample registration link for local preview.")
		meetup.Set("organizer_name", "webDavao")
		meetup.Set("organizer_url", siteconfig.CanonicalOrigin(app))
		meetup.Set("tags", "meetup, local-first, css, davao")
		meetup.Set("published", true)
		meetup.Set("is_sample", true)

		posterFile, err := filesystem.NewFileFromBytes(sampleMeetupPoster, "davao-web-meetup-sample.png")
		if err != nil {
			return fmt.Errorf("create sample poster file: %w", err)
		}
		meetup.Set("cover_image", posterFile)
		if err := app.Save(meetup); err != nil {
			return fmt.Errorf("save sample meetup: %w", err)
		}
	}

	// 2. Sample Event 2: Hybrid workshop without cover image
	workshopSlug := "openajang-workshop-sample"
	workshop, exists, err := findOrNewBySlug(app, "events", workshopSlug)
	if err != nil {
		return err
	}
	if !exists {
		workshop.Set("slug", workshopSlug)
		workshop.Set("title", "OpenAjang & Community Feeds Workshop (Sample)")
		workshop.Set("summary", "Sample hybrid workshop on publishing machine-readable community event pages with OpenAjang, Atom, and iCalendar.")
		workshop.Set("description", "This is a sample hybrid event without a cover image to test the compact event card layout.\n\nBring a laptop if you want to test publishing your own community event feed.")
		workshop.Set("status", "scheduled")
		workshop.Set("starts_at", workshopStart.Format(time.RFC3339))
		workshop.Set("ends_at", workshopEnd.Format(time.RFC3339))
		workshop.Set("time_zone", "Asia/Manila")
		workshop.Set("location_type", "hybrid")
		workshop.Set("venue_name", "Ateneo de Davao University (Sample)")
		workshop.Set("venue_address", "E. Jacinto St")
		workshop.Set("venue_locality", "Davao City")
		workshop.Set("venue_region", "Davao Region")
		workshop.Set("venue_country", "PH")
		workshop.Set("venue_status", "confirmed")
		workshop.Set("online_url", "https://webdavao.org/events")
		workshop.Set("online_platform", "Google Meet")
		workshop.Set("online_instructions", "Meeting link is shared with registered attendees before the session.")
		workshop.Set("registration_url", "https://webdavao.org/submit")
		workshop.Set("registration_label", "Register (Sample)")
		workshop.Set("organizer_name", "webDavao")
		workshop.Set("organizer_url", siteconfig.CanonicalOrigin(app))
		workshop.Set("tags", "openajang, workshop, feeds")
		workshop.Set("published", true)
		workshop.Set("is_sample", true)
		if err := app.Save(workshop); err != nil {
			return fmt.Errorf("save sample workshop: %w", err)
		}
	}

	// 3. Sample Featured Project
	projectName := "Davao Jeepney Route Explorer (Sample)"
	projRecords, err := app.FindRecordsByFilter(
		"featured_projects",
		"name = {:name}",
		"",
		1,
		0,
		dbx.Params{"name": projectName},
	)
	if err != nil {
		return err
	}
	var project *core.Record
	if len(projRecords) > 0 {
		project = projRecords[0]
	} else {
		col, err := app.FindCollectionByNameOrId("featured_projects")
		if err != nil {
			return err
		}
		project = core.NewRecord(col)
		project.Set("name", projectName)
		project.Set("url", "https://state.webdavao.org")
		project.Set("repo_url", "https://github.com/webdavao")
		project.Set("builder", "Davao Web Builders (Sample)")
		project.Set("summary", "Look up Davao City jeepney routes on an interactive map that works offline. Sample project.")
		project.Set("featured", true)
		project.Set("is_sample", true)
		project.Set("sort", 1)
		if err := app.Save(project); err != nil {
			return fmt.Errorf("save sample featured project: %w", err)
		}
	}

	// 4. Sample Newsletter Issue
	issueSlug := "issue-01-sample"
	issue, exists, err := findOrNewBySlug(app, "newsletter_issues", issueSlug)
	if err != nil {
		return err
	}
	if !exists {
		issue.Set("slug", issueSlug)
		issue.Set("issue_number", 1)
		issue.Set("title", "Local-first demos at the Davao Web Meetup (Sample)")
		issue.Set("summary", "SQLite in the browser, a Davao Linux study night, and a jeepney route explorer built in Davao.")
		issue.Set("intro", "Bring a five-minute demo to the Davao Web Meetup if you have one. We also picked a guide to running SQLite in the browser and a jeepney route explorer built in Davao.")
		issue.Set("status", "published")
		issue.Set("published_at", now.UTC().Format(time.RFC3339))
		issue.Set("featured_projects", []string{project.Id})
		issue.Set("is_sample", true)
		if err := app.Save(issue); err != nil {
			return fmt.Errorf("save sample newsletter issue: %w", err)
		}

		picksCol, err := app.FindCollectionByNameOrId("issue_picks")
		if err != nil {
			return err
		}
		samplePicks := []struct {
			kind    string
			title   string
			url     string
			note    string
			content string
			sort    int
		}{
			{
				kind:    "demo",
				title:   "SQLite in the browser (Sample)",
				url:     "https://sqlite.org/wasm",
				note:    "Building for spotty mobile connections? SQLite can store and query data locally in the browser.",
				content: "The guide covers the Origin Private File System (OPFS), which lets compatible browsers keep the database between visits.",
				sort:    1,
			},
			{
				kind:  "article",
				title: "MDN’s guide to HTML forms (Sample)",
				url:   "https://developer.mozilla.org/en-US/docs/Learn_web_development/Extensions/Forms",
				note:  "Start with the browser’s built-in controls and validation if you’re building a form from scratch.",
				sort:  2,
			},
			{
				kind:  "launch",
				title: "OpenAjang: open JSON, Atom, and iCal feeds for community events (Sample)",
				url:   siteconfig.AbsoluteURL(siteconfig.CanonicalOrigin(app), "/events/davao-web-meetup-sample/"),
				note:  "OpenAjang lets local tech groups publish event data that people can follow in a calendar or feed reader.",
				sort:  3,
			},
		}
		for _, p := range samplePicks {
			rec := core.NewRecord(picksCol)
			rec.Set("issue", issue.Id)
			rec.Set("kind", p.kind)
			rec.Set("title", p.title)
			rec.Set("url", p.url)
			rec.Set("note", p.note)
			rec.Set("content", p.content)
			rec.Set("sort", p.sort)
			if err := app.Save(rec); err != nil {
				return fmt.Errorf("save sample pick: %w", err)
			}
		}

		issueEventsCol, err := app.FindCollectionByNameOrId("issue_events")
		if err != nil {
			return err
		}

		// Linked local webDavao event
		ev1 := core.NewRecord(issueEventsCol)
		ev1.Set("issue", issue.Id)
		ev1.Set("event", meetup.Id)
		ev1.Set("scope", "davao")
		ev1.Set("note", "We’ll cover local-first apps, CSS subgrid, and container queries.")
		ev1.Set("sort", 1)
		if err := app.Save(ev1); err != nil {
			return fmt.Errorf("save sample issue event 1: %w", err)
		}

		// External Davao tech event
		ev2 := core.NewRecord(issueEventsCol)
		ev2.Set("issue", issue.Id)
		ev2.Set("title", "Davao Linux & Open Source Study Night (Sample)")
		ev2.Set("url", "https://webdavao.org/events")
		ev2.Set("when_label", meetupDay.AddDate(0, 0, 7).Format("Mon, Jan 2, 2006")+" · 6:30 PM")
		ev2.Set("location_label", "Davao City")
		ev2.Set("scope", "davao")
		ev2.Set("organizer", "Davao Open Source Group (Sample)")
		ev2.Set("note", "Casual evening session on self-hosting and container basics.")
		ev2.Set("sort", 2)
		if err := app.Save(ev2); err != nil {
			return fmt.Errorf("save sample issue event 2: %w", err)
		}

		// Wider PH / Manila conference
		ev3 := core.NewRecord(issueEventsCol)
		ev3.Set("issue", issue.Id)
		ev3.Set("title", "Philippine Web Engineering Summit (Sample)")
		ev3.Set("url", "https://pwapilipinas.org")
		ev3.Set("when_label", meetupDay.AddDate(0, 0, 28).Format("Mon, Jan 2, 2006")+" · 9:00 AM")
		ev3.Set("location_label", "Manila")
		ev3.Set("scope", "ph")
		ev3.Set("organizer", "PWAPilipinas (Sample)")
		ev3.Set("note", "Full-day conference in Metro Manila with CFP open for regional speakers.")
		ev3.Set("sort", 3)
		if err := app.Save(ev3); err != nil {
			return fmt.Errorf("save sample issue event 3: %w", err)
		}
	}

	return nil
}
