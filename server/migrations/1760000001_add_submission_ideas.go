package migrations

import (
	"errors"
	"slices"

	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
)

func init() {
	m.Register(func(app core.App) error {
		return setSubmissionIdeaSupport(app, true)
	}, func(app core.App) error {
		ideas, err := app.FindRecordsByFilter("submissions", "kind = 'idea'", "", 1, 0)
		if err != nil {
			return err
		}
		if len(ideas) != 0 {
			return errors.New("cannot remove idea submissions from the schema while ideas are stored")
		}
		return setSubmissionIdeaSupport(app, false)
	})
}

func setSubmissionIdeaSupport(app core.App, enabled bool) error {
	collection, err := app.FindCollectionByNameOrId("submissions")
	if err != nil {
		return err
	}
	kind := collection.Fields.GetByName("kind").(*core.SelectField)
	link := collection.Fields.GetByName("url").(*core.URLField)
	if enabled {
		kind.Values = append(kind.Values, "idea")
	} else {
		kind.Values = slices.DeleteFunc(kind.Values, func(value string) bool { return value == "idea" })
	}
	link.Required = !enabled
	return app.Save(collection)
}
