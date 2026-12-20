package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Post = factory.New(func(fake *factory.Faker) models.Post {
	return models.Post{
		Title:       fake.Sentence(),
		Slug:        fake.Unique().Slug(),
		Description: new(fake.Paragraph()),
		Text:        new(fake.Paragraph()),
		Type:        "post",
		Posted:      false,
	}
}).For("category", Category)

// Published marks a post as posted.
func Published(_ *factory.Faker, post *models.Post) {
	post.Posted = true
}
