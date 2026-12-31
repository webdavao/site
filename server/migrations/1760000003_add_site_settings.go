package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
)

func init() {
	m.Register(func(app core.App) error {
		col, err := app.FindCollectionByNameOrId("site_settings")
		if err != nil {
			col = core.NewBaseCollection("site_settings")
			col.Fields.Add(
				&core.TextField{Name: "cadence_adjective", Max: 40},
				&core.TextField{Name: "schedule_sentence", Max: 180},
				&core.TextField{Name: "sender_location", Max: 120},
				&core.EmailField{Name: "reply_to_email"},
				&core.TextField{Name: "notice_version", Max: 32},
				&core.AutodateField{Name: "created", OnCreate: true},
				&core.AutodateField{Name: "updated", OnCreate: true, OnUpdate: true},
			)
			if err := app.Save(col); err != nil {
				return err
			}
		}

		count, err := app.CountRecords("site_settings")
		if err != nil {
			return err
		}
		if count == 0 {
			rec := core.NewRecord(col)
			rec.Set("cadence_adjective", "weekly")
			rec.Set("schedule_sentence", "We send one email a week.")
			rec.Set("sender_location", "Davao City, Philippines")
			rec.Set("notice_version", "2026-12")
			if err := app.Save(rec); err != nil {
				return err
			}
		}
		return nil
	}, func(app core.App) error {
		col, err := app.FindCollectionByNameOrId("site_settings")
		if err != nil {
			return nil
		}
		return app.Delete(col)
	})
}
