package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createContactDetailsTable(ctx context.Context) error {
	return schema.Create(ctx, "contact_details", func(table *schema.Blueprint) {
		table.ID()
		table.String("extra")
		table.ForeignID("contact_general_id").Constrained().CascadeOnDelete()
		table.Timestamps()
	})
}
