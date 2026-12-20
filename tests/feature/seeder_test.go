package feature_test

import (
	"testing"

	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestBlogSeederCreatesCategoriesAndPosts(t *testing.T) {
	client := tests.New(t)
	client.Seed("blog")

	categories, err := model.Query[models.Category]().Count(client.Context())
	if err != nil {
		t.Fatalf("counting seeded categories: %v", err)
	}
	if categories != 5 {
		t.Fatalf("expected 5 seeded categories, got %d", categories)
	}

	posts, err := model.Query[models.Post]().Count(client.Context())
	if err != nil {
		t.Fatalf("counting seeded posts: %v", err)
	}
	if posts != 50 {
		t.Fatalf("expected 50 seeded posts, got %d", posts)
	}

	page := client.Get("/blog").AssertOK().AssertInertia("blog/Index")
	page.LoadDeferredProps().
		AssertProp("posts.total", 50).
		AssertProp("posts.per_page", 15)

	client.Get("/blog?type=course").
		LoadDeferredProps().
		AssertProp("posts.total", 10)
}
