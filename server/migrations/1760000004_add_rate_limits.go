package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
)

func init() {
	m.Register(func(app core.App) error {
		if _, err := app.FindCollectionByNameOrId("rate_limits"); err == nil {
			return nil
		}
		col := core.NewBaseCollection("rate_limits")
		col.Fields.Add(
			&core.TextField{Name: "key", Required: true, Max: 255},
			&core.JSONField{Name: "hits", MaxSize: 64 * 1024},
			&core.NumberField{Name: "expires_at", OnlyInt: true},
			&core.AutodateField{Name: "created", OnCreate: true},
			&core.AutodateField{Name: "updated", OnCreate: true, OnUpdate: true},
		)
		col.AddIndex("idx_rate_limits_key", true, "key", "")
		col.AddIndex("idx_rate_limits_expires_at", false, "expires_at", "")
		return app.Save(col)
	}, func(app core.App) error {
		col, err := app.FindCollectionByNameOrId("rate_limits")
		if err != nil {
			return nil
		}
		return app.Delete(col)
	})
}
