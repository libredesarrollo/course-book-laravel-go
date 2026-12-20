package seeders

import (
	"context"
	"time"

	"app/database/factories"
	"app/models"
)

const (
	blogCategoryCount = 5
	postsPerCategory  = 10
)

var blogPostTypes = []string{"advert", "post", "course", "movie"}

func blog(ctx context.Context) error {
	categories, err := factories.Category.CreateMany(ctx, blogCategoryCount)
	if err != nil {
		return err
	}

	for _, category := range categories {
		i := 0
		_, err := factories.Post.For("category", category).CreateMany(ctx, postsPerCategory, func(post *models.Post) {
			post.Type = blogPostTypes[i%len(blogPostTypes)]
			post.Posted = i%2 == 0
			post.Date = time.Now().AddDate(0, 0, -i).Format("2006-01-02")
			i++
		})
		if err != nil {
			return err
		}
	}

	return nil
}
