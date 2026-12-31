package migrations

import (
	"errors"
	"slices"

	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
	"github.com/pocketbase/pocketbase/tools/types"
)

const confirmTokenHashIndex = "idx_subscribers_confirm_token_hash"

func init() {
	m.Register(doubleOptInUp, doubleOptInDown)
}

func doubleOptInUp(app core.App) error {
	col, err := app.FindCollectionByNameOrId("subscribers")
	if err != nil {
		return err
	}

	if statusField, ok := col.Fields.GetByName("status").(*core.SelectField); ok {
		statusField.Values = []string{
			"pending_confirm",
			"pending_sync",
			"active",
			"sync_failed",
			"unsubscribed",
		}
	}

	addFieldIfMissing := func(field core.Field) {
		if col.Fields.GetByName(field.GetName()) == nil {
			col.Fields.Add(field)
		}
	}

	addFieldIfMissing(&core.TextField{Name: "confirm_token_hash", Max: 64})
	addFieldIfMissing(&core.TextField{Name: "confirm_expires_at", Max: 64})
	addFieldIfMissing(&core.TextField{Name: "confirm_sent_at", Max: 64})
	addFieldIfMissing(&core.TextField{Name: "confirmed_at", Max: 64})
	addFieldIfMissing(&core.NumberField{Name: "sync_attempts", OnlyInt: true, Min: types.Pointer(0.0)})
	addFieldIfMissing(&core.TextField{Name: "next_sync_at", Max: 64})
	addFieldIfMissing(&core.TextField{Name: "last_sync_error", Max: 1000})
	addFieldIfMissing(&core.TextField{Name: "sync_alerted_at", Max: 64})
	addFieldIfMissing(&core.TextField{Name: "consent_source", Max: 120})
	addFieldIfMissing(&core.TextField{Name: "consent_version", Max: 32})

	if !slices.ContainsFunc(col.Indexes, func(idx string) bool {
		return idx != "" && slices.Contains([]string{confirmTokenHashIndex}, extractIndexName(idx))
	}) {
		col.AddIndex(confirmTokenHashIndex, true, "confirm_token_hash", "confirm_token_hash != ''")
	}

	return app.Save(col)
}

func doubleOptInDown(app core.App) error {
	existing, err := app.FindRecordsByFilter(
		"subscribers",
		"status = 'pending_confirm' || status = 'sync_failed'",
		"",
		1,
		0,
	)
	if err != nil {
		return err
	}
	if len(existing) != 0 {
		return errors.New("cannot roll back double opt-in migration while pending_confirm or sync_failed subscribers exist")
	}

	col, err := app.FindCollectionByNameOrId("subscribers")
	if err != nil {
		return err
	}

	col.RemoveIndex(confirmTokenHashIndex)

	for _, name := range []string{
		"confirm_token_hash",
		"confirm_expires_at",
		"confirm_sent_at",
		"confirmed_at",
		"sync_attempts",
		"next_sync_at",
		"last_sync_error",
		"sync_alerted_at",
		"consent_source",
		"consent_version",
	} {
		col.Fields.RemoveByName(name)
	}

	if statusField, ok := col.Fields.GetByName("status").(*core.SelectField); ok {
		statusField.Values = []string{"active", "unsubscribed", "pending_sync"}
	}

	return app.Save(col)
}

func extractIndexName(stmt string) string {
	for i := 0; i < len(stmt); i++ {
		if stmt[i] == '`' {
			end := i + 1
			for end < len(stmt) && stmt[end] != '`' {
				end++
			}
			if end < len(stmt) {
				return stmt[i+1 : end]
			}
		}
	}
	return ""
}
