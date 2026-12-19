package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createContactCompaniesTable(ctx context.Context) error {
	return schema.Create(ctx, "contact_companies", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("identification")
		table.String("email")
		table.String("extra")
		table.ForeignID("contact_general_id").Constrained().CascadeOnDelete()
		table.String("choices")
		table.Timestamps()
	})
}
