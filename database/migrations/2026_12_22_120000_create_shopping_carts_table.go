package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createShoppingCartsTable(ctx context.Context) error {
	return schema.Create(ctx, "shopping_carts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("post_id").Constrained().CascadeOnDelete()
		table.Integer("count").Unsigned()
		table.Integer("control").Unsigned()
		table.Timestamps()
	})
}
