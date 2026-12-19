package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestCategoriesCanBeCreated(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, factories.AsAdmin)

	client.ActingAs(&admin).Post("/categories", url.Values{"title": {"Go"}, "slug": {"go"}}).
		AssertRedirectToRoute("categories.show", "category", 1)

	client.ActingAs(&admin).Get("/categories").
		AssertOK().
		AssertInertia("Categories/Index").
		AssertProp("categories.data.0.title", "Go").
		AssertProp("categories.data.0.slug", "go")
}

func TestCategoriesRequireATitleAndSlug(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, factories.AsAdmin)

	client.ActingAs(&admin).From("/categories/create").
		Post("/categories", url.Values{"title": {""}, "slug": {""}}).
		AssertRedirectBackWithErrors("title", "slug")
}

func TestCategorySlugsMustBeUnique(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, factories.AsAdmin)
	client.Create(factories.Category, func(c *models.Category) {
		c.Slug = "go"
	})

	client.ActingAs(&admin).From("/categories/create").
		Post("/categories", url.Values{"title": {"Another"}, "slug": {"go"}}).
		AssertRedirectBackWithErrors("slug")
}

func TestCategoriesCanBeUpdated(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, factories.AsAdmin)
	category := client.Create(factories.Category)

	client.ActingAs(&admin).Put(fmt.Sprintf("/categories/%d", category.ID), url.Values{"title": {"Updated"}, "slug": {"updated"}}).
		AssertRedirect(fmt.Sprintf("/categories/%d", category.ID))

	client.ActingAs(&admin).Get(fmt.Sprintf("/categories/%d", category.ID)).
		AssertOK().
		AssertInertia("Categories/Show").
		AssertProp("category.title", "Updated").
		AssertProp("category.slug", "updated")
}

func TestCategoriesCanBeDeleted(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, factories.AsAdmin)
	category := client.Create(factories.Category)

	client.ActingAs(&admin).Delete(fmt.Sprintf("/categories/%d", category.ID)).
		AssertRedirect("/categories")

	client.ActingAs(&admin).Get(fmt.Sprintf("/categories/%d", category.ID)).AssertNotFound()
}

func TestCategoriesCanBeFilteredAndSorted(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, factories.AsAdmin)
	alpha := client.Create(factories.Category, func(c *models.Category) {
		c.Title = "Alpha"
		c.Slug = "alpha"
	})
	client.Create(factories.Category, func(c *models.Category) {
		c.Title = "Beta"
		c.Slug = "beta"
	})
	client.Create(factories.Post, func(p *models.Post) {
		p.CategoryID = alpha.ID
		p.Slug = "alpha-post"
	})

	client.ActingAs(&admin).Get("/categories?search=alpha").
		AssertOK().
		AssertInertia("Categories/Index").
		AssertProp("categories.total", 1).
		AssertProp("categories.data.0.title", "Alpha")

	client.ActingAs(&admin).Get("/categories?sortColumn=title&sortDirection=asc").
		AssertOK().
		AssertProp("categories.data.0.title", "Alpha")

	client.ActingAs(&admin).Get("/categories?sortColumn=posts_count&sortDirection=desc").
		AssertOK().
		AssertProp("categories.data.0.title", "Alpha").
		AssertProp("categories.data.0.posts_count", 1)
}

func TestCategoriesCrudRequiresAdmin(t *testing.T) {
	client := tests.New(t)

	client.Get("/categories").AssertRedirectToRoute("login")

	user := client.Create(factories.User)
	client.ActingAs(&user).Get("/categories").AssertForbidden()
}
