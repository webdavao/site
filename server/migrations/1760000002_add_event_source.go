package migrations

import (
	"errors"

	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
)

func init() {
	m.Register(func(app core.App) error {
		events, err := app.FindCollectionByNameOrId("events")
		if err != nil {
			return err
		}
		events.Fields.Add(
			&core.URLField{Name: "source_url"},
			&core.DateField{Name: "source_published_at"},
		)
		return app.Save(events)
	}, func(app core.App) error {
		events, err := app.FindCollectionByNameOrId("events")
		if err != nil {
			return err
		}
		records, err := app.FindRecordsByFilter(events, "source_url != '' || source_published_at != ''", "", 1, 0)
		if err != nil {
			return err
		}
		if len(records) > 0 {
			return errors.New("cannot remove event source fields while source metadata is stored")
		}
		events.Fields.RemoveByName("source_url")
		events.Fields.RemoveByName("source_published_at")
		return app.Save(events)
	})
}
