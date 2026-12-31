package migrations

import (
	"errors"
	"strings"

	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
)

func init() {
	m.Register(issueBlocksAndOpenAjangUp, issueBlocksAndOpenAjangDown)
}

func issueBlocksAndOpenAjangUp(app core.App) error {
	addIfMissing := func(col *core.Collection, field core.Field) {
		if col.Fields.GetByName(field.GetName()) == nil {
			col.Fields.Add(field)
		}
	}

	issues, err := app.FindCollectionByNameOrId("newsletter_issues")
	if err != nil {
		return err
	}
	addIfMissing(issues, &core.JSONField{
		Name:    "blocks",
		MaxSize: 524288,
	})
	addIfMissing(issues, &core.FileField{
		Name:      "media",
		MaxSelect: 20,
		MaxSize:   5 * 1024 * 1024,
		MimeTypes: []string{
			"image/png",
			"image/jpeg",
			"image/gif",
			"image/webp",
		},
		Protected: false,
	})
	addIfMissing(issues, &core.TextField{
		Name: "email_subject",
		Max:  160,
	})
	addIfMissing(issues, &core.TextField{
		Name: "scheduled_for",
		Max:  64,
	})
	addIfMissing(issues, &core.SelectField{
		Name:      "send_state",
		MaxSelect: 1,
		Values: []string{
			"unsent",
			"scheduled",
			"sent",
			"needs_reconciliation",
		},
	})
	if err := app.Save(issues); err != nil {
		return err
	}

	issueEvents, err := app.FindCollectionByNameOrId("issue_events")
	if err != nil {
		return err
	}
	addIfMissing(issueEvents, &core.URLField{
		Name: "openajang_url",
	})
	addIfMissing(issueEvents, &core.URLField{
		Name: "ics_url",
	})
	if err := app.Save(issueEvents); err != nil {
		return err
	}

	submissions, err := app.FindCollectionByNameOrId("submissions")
	if err != nil {
		return err
	}
	addIfMissing(submissions, &core.TextField{
		Name: "promoted_ref",
		Max:  255,
	})
	return app.Save(submissions)
}

func issueBlocksAndOpenAjangDown(app core.App) error {
	issues, err := app.FindCollectionByNameOrId("newsletter_issues")
	if err != nil {
		return err
	}
	issueRecords, err := app.FindAllRecords(issues)
	if err != nil {
		return err
	}
	for _, r := range issueRecords {
		rawBlocks := strings.TrimSpace(r.GetString("blocks"))
		if rawBlocks != "" && rawBlocks != "null" && rawBlocks != "{}" && rawBlocks != "[]" {
			return errors.New("cannot remove newsletter_issues block fields while blocks data is stored")
		}
		if len(r.GetStringSlice("media")) > 0 {
			return errors.New("cannot remove newsletter_issues media field while media files are stored")
		}
		if strings.TrimSpace(r.GetString("email_subject")) != "" ||
			strings.TrimSpace(r.GetString("scheduled_for")) != "" ||
			strings.TrimSpace(r.GetString("send_state")) != "" {
			return errors.New("cannot remove newsletter_issues scheduling/subject fields while metadata is stored")
		}
	}

	issueEvents, err := app.FindCollectionByNameOrId("issue_events")
	if err != nil {
		return err
	}
	evRecords, err := app.FindRecordsByFilter(
		issueEvents,
		"openajang_url != '' || ics_url != ''",
		"",
		1,
		0,
	)
	if err != nil {
		return err
	}
	if len(evRecords) > 0 {
		return errors.New("cannot remove issue_events OpenAjang fields while URLs are stored")
	}

	submissions, err := app.FindCollectionByNameOrId("submissions")
	if err != nil {
		return err
	}
	subRecords, err := app.FindRecordsByFilter(
		submissions,
		"promoted_ref != ''",
		"",
		1,
		0,
	)
	if err != nil {
		return err
	}
	if len(subRecords) > 0 {
		return errors.New("cannot remove submissions promoted_ref field while promotion metadata is stored")
	}

	for _, name := range []string{"blocks", "media", "email_subject", "scheduled_for", "send_state"} {
		issues.Fields.RemoveByName(name)
	}
	if err := app.Save(issues); err != nil {
		return err
	}

	for _, name := range []string{"openajang_url", "ics_url"} {
		issueEvents.Fields.RemoveByName(name)
	}
	if err := app.Save(issueEvents); err != nil {
		return err
	}

	submissions.Fields.RemoveByName("promoted_ref")
	return app.Save(submissions)
}
