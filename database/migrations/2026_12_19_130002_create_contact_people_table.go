package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createContactPeopleTable(ctx context.Context) error {
	return schema.Create(ctx, "contact_people", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("surname")
		table.ForeignID("contact_general_id").Constrained().CascadeOnDelete()
		table.String("choices")
		table.String("other").Nullable()
		table.Timestamps()
	})
}
