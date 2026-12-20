package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addBlogFieldsToPostsTable(ctx context.Context) error {
	return schema.Alter(ctx, "posts", func(table *schema.Blueprint) {
		table.String("date").Default("")
		table.String("image").Nullable()
		table.Text("text").Nullable()
		table.String("type").Default("post")
	})
}
