package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestPostsCanBeCreated(t *testing.T) {
	client := tests.New(t)
	category := client.Create(factories.Category)

	client.Post("/posts", url.Values{
		"category_id": {fmt.Sprintf("%d", category.ID)},
		"title":       {"First post"},
		"slug":        {"first-post"},
		"description": {"A short description."},
		"posted":      {"on"},
	}).AssertRedirectToRoute("posts.show", "post", 1)

	client.Get("/posts").
		AssertOK().
		AssertInertia("Posts/Index").
		AssertProp("posts.0.title", "First post").
		AssertProp("posts.0.posted", true).
		AssertProp("posts.0.category.title", category.Title)
}

func TestPostsRequireATitleSlugAndCategory(t *testing.T) {
	client := tests.New(t)

	client.From("/posts/create").
		Post("/posts", url.Values{"title": {""}, "slug": {""}}).
		AssertRedirectBackWithErrors("title", "slug", "category_id")
}

func TestPostCategoriesMustExist(t *testing.T) {
	client := tests.New(t)

	client.From("/posts/create").
		Post("/posts", url.Values{
			"category_id": {"999999"},
			"title":       {"First post"},
			"slug":        {"first-post"},
		}).
		AssertRedirectBackWithErrors("category_id")
}

func TestPostSlugsMustBeUnique(t *testing.T) {
	client := tests.New(t)
	post := client.Create(factories.Post, func(p *models.Post) {
		p.Slug = "duplicate"
	})

	client.From("/posts/create").
		Post("/posts", url.Values{
			"category_id": {fmt.Sprintf("%d", post.CategoryID)},
			"title":       {"Another"},
			"slug":        {"duplicate"},
		}).
		AssertRedirectBackWithErrors("slug")
}

func TestPostsCanBeUpdated(t *testing.T) {
	client := tests.New(t)
	post := client.Create(factories.Post)
	category := client.Create(factories.Category)

	client.Put(fmt.Sprintf("/posts/%d", post.ID), url.Values{
		"category_id": {fmt.Sprintf("%d", category.ID)},
		"title":       {"Updated post"},
		"slug":        {post.Slug},
		"description": {"Updated description."},
		"posted":      {"on"},
	}).AssertRedirect(fmt.Sprintf("/posts/%d", post.ID))

	client.Get(fmt.Sprintf("/posts/%d", post.ID)).
		AssertOK().
		AssertInertia("Posts/Show").
		AssertProp("post.title", "Updated post").
		AssertProp("post.slug", post.Slug).
		AssertProp("post.posted", true).
		AssertProp("post.category.id", category.ID)
}

func TestPostsCanBeDeleted(t *testing.T) {
	client := tests.New(t)
	post := client.Create(factories.Post)

	client.Delete(fmt.Sprintf("/posts/%d", post.ID)).
		AssertRedirect("/posts")

	client.Get(fmt.Sprintf("/posts/%d", post.ID)).AssertNotFound()
}
