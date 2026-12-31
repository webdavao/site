package migrations

import (
	"errors"
	"slices"

	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
)

func init() {
	m.Register(submissionSourceAndLinkUp, submissionSourceAndLinkDown)
}

func submissionSourceAndLinkUp(app core.App) error {
	col, err := app.FindCollectionByNameOrId("submissions")
	if err != nil {
		return err
	}

	if col.Fields.GetByName("source") == nil {
		col.Fields.Add(&core.SelectField{
			Name:      "source",
			MaxSelect: 1,
			Values:    []string{"community", "editor"},
		})
	}

	if kindField, ok := col.Fields.GetByName("kind").(*core.SelectField); ok {
		if !slices.Contains(kindField.Values, "link") {
			kindField.Values = append(kindField.Values, "link")
		}
	}

	if descField, ok := col.Fields.GetByName("description").(*core.TextField); ok {
		descField.Required = false
	}

	return app.Save(col)
}

func submissionSourceAndLinkDown(app core.App) error {
	links, err := app.FindRecordsByFilter("submissions", "kind = 'link'", "", 1, 0)
	if err != nil {
		return err
	}
	if len(links) > 0 {
		return errors.New("cannot remove link submissions from schema while link records exist")
	}

	editors, err := app.FindRecordsByFilter("submissions", "source = 'editor'", "", 1, 0)
	if err != nil {
		return err
	}
	if len(editors) > 0 {
		return errors.New("cannot remove submissions source field while editor-curated records exist")
	}

	emptyDescs, err := app.FindRecordsByFilter("submissions", "description = ''", "", 1, 0)
	if err != nil {
		return err
	}
	if len(emptyDescs) > 0 {
		return errors.New("cannot restore required description while empty descriptions exist")
	}

	col, err := app.FindCollectionByNameOrId("submissions")
	if err != nil {
		return err
	}

	col.Fields.RemoveByName("source")
	if kindField, ok := col.Fields.GetByName("kind").(*core.SelectField); ok {
		kindField.Values = slices.DeleteFunc(kindField.Values, func(v string) bool { return v == "link" })
	}
	if descField, ok := col.Fields.GetByName("description").(*core.TextField); ok {
		descField.Required = true
	}

	return app.Save(col)
}
