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
	admin := client.Create(factories.User, factories.AsAdmin)
	category := client.Create(factories.Category)

	client.ActingAs(&admin).Post("/posts", url.Values{
		"category_id": {fmt.Sprintf("%d", category.ID)},
		"title":       {"First post"},
		"slug":        {"first-post"},
		"description": {"A short description."},
		"posted":      {"on"},
	}).AssertRedirectToRoute("posts.show", "post", 1)

	client.ActingAs(&admin).Get("/posts").
		AssertOK().
		AssertInertia("Posts/Index").
		AssertProp("posts.data.0.title", "First post").
		AssertProp("posts.data.0.posted", true).
		AssertProp("posts.data.0.category.title", category.Title)
}

func TestPostsRequireATitleSlugAndCategory(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, factories.AsAdmin)

	client.ActingAs(&admin).From("/posts/create").
		Post("/posts", url.Values{"title": {""}, "slug": {""}}).
		AssertRedirectBackWithErrors("title", "slug", "category_id")
}

func TestPostCategoriesMustExist(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, factories.AsAdmin)

	client.ActingAs(&admin).From("/posts/create").
		Post("/posts", url.Values{
			"category_id": {"999999"},
			"title":       {"First post"},
			"slug":        {"first-post"},
		}).
		AssertRedirectBackWithErrors("category_id")
}

func TestPostSlugsMustBeUnique(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, factories.AsAdmin)
	post := client.Create(factories.Post, func(p *models.Post) {
		p.Slug = "duplicate"
	})

	client.ActingAs(&admin).From("/posts/create").
		Post("/posts", url.Values{
			"category_id": {fmt.Sprintf("%d", post.CategoryID)},
			"title":       {"Another"},
			"slug":        {"duplicate"},
		}).
		AssertRedirectBackWithErrors("slug")
}

func TestPostsCanBeUpdated(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, factories.AsAdmin)
	post := client.Create(factories.Post)
	category := client.Create(factories.Category)

	client.ActingAs(&admin).Put(fmt.Sprintf("/posts/%d", post.ID), url.Values{
		"category_id": {fmt.Sprintf("%d", category.ID)},
		"title":       {"Updated post"},
		"slug":        {post.Slug},
		"description": {"Updated description."},
		"posted":      {"on"},
	}).AssertRedirect(fmt.Sprintf("/posts/%d", post.ID))

	client.ActingAs(&admin).Get(fmt.Sprintf("/posts/%d", post.ID)).
		AssertOK().
		AssertInertia("Posts/Show").
		AssertProp("post.title", "Updated post").
		AssertProp("post.slug", post.Slug).
		AssertProp("post.posted", true).
		AssertProp("post.category.id", category.ID)
}

func TestPostsCanBeDeleted(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, factories.AsAdmin)
	post := client.Create(factories.Post)

	client.ActingAs(&admin).Delete(fmt.Sprintf("/posts/%d", post.ID)).
		AssertRedirect("/posts")

	client.ActingAs(&admin).Get(fmt.Sprintf("/posts/%d", post.ID)).AssertNotFound()
}

func TestPostsCanBeFilteredAndSorted(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, factories.AsAdmin)
	client.Create(factories.Post, func(p *models.Post) {
		p.Title = "Alpha post"
		p.Slug = "alpha-post"
	})
	client.Create(factories.Post, func(p *models.Post) {
		p.Title = "Beta post"
		p.Slug = "beta-post"
		p.Posted = true
	})

	client.ActingAs(&admin).Get("/posts?search=alpha").
		AssertOK().
		AssertInertia("Posts/Index").
		AssertProp("posts.total", 1).
		AssertProp("posts.data.0.title", "Alpha post")

	client.ActingAs(&admin).Get("/posts?posted=yes").
		AssertOK().
		AssertProp("posts.total", 1).
		AssertProp("posts.data.0.title", "Beta post")

	client.ActingAs(&admin).Get("/posts?sortColumn=title&sortDirection=asc").
		AssertOK().
		AssertProp("posts.data.0.title", "Alpha post").
		AssertProp("filters.sortColumn", "title").
		AssertProp("filters.sortDirection", "asc")

	client.ActingAs(&admin).Get("/posts?sortColumn=unknown").
		AssertOK().
		AssertProp("filters.sortColumn", "id")
}

func TestPostsArePaginated(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, factories.AsAdmin)
	for range 16 {
		client.Create(factories.Post)
	}

	client.ActingAs(&admin).Get("/posts").
		AssertOK().
		AssertProp("posts.per_page", 15).
		AssertProp("posts.total", 16).
		AssertProp("posts.last_page", 2)

	client.ActingAs(&admin).Get("/posts?page=2").
		AssertOK().
		AssertProp("posts.current_page", 2).
		AssertProp("posts.to", 16)
}

func TestPostsCrudRequiresAdmin(t *testing.T) {
	client := tests.New(t)

	client.Get("/posts").AssertRedirectToRoute("login")

	user := client.Create(factories.User)
	client.ActingAs(&user).Get("/posts").AssertForbidden()
}
