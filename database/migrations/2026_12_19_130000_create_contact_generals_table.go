package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createContactGeneralsTable(ctx context.Context) error {
	return schema.Create(ctx, "contact_generals", func(table *schema.Blueprint) {
		table.ID()
		table.String("subject")
		table.Text("message")
		table.String("type")
		table.Timestamps()
	})
}
