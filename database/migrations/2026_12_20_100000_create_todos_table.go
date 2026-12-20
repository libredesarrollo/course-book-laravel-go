package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTodosTable(ctx context.Context) error {
	return schema.Create(ctx, "todos", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.Boolean("status").Default(false)
		table.Integer("count").Unsigned()
		table.Timestamps()
	})
}
