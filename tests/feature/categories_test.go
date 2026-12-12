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

	client.Post("/categories", url.Values{"title": {"Go"}, "slug": {"go"}}).
		AssertRedirectToRoute("categories.show", "category", 1)

	client.Get("/categories").
		AssertOK().
		AssertInertia("Categories/Index").
		AssertProp("categories.0.title", "Go").
		AssertProp("categories.0.slug", "go")
}

func TestCategoriesRequireATitleAndSlug(t *testing.T) {
	client := tests.New(t)

	client.From("/categories/create").
		Post("/categories", url.Values{"title": {""}, "slug": {""}}).
		AssertRedirectBackWithErrors("title", "slug")
}

func TestCategorySlugsMustBeUnique(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Category, func(c *models.Category) {
		c.Slug = "go"
	})

	client.From("/categories/create").
		Post("/categories", url.Values{"title": {"Another"}, "slug": {"go"}}).
		AssertRedirectBackWithErrors("slug")
}

func TestCategoriesCanBeUpdated(t *testing.T) {
	client := tests.New(t)
	category := client.Create(factories.Category)

	client.Put(fmt.Sprintf("/categories/%d", category.ID), url.Values{"title": {"Updated"}, "slug": {"updated"}}).
		AssertRedirect(fmt.Sprintf("/categories/%d", category.ID))

	client.Get(fmt.Sprintf("/categories/%d", category.ID)).
		AssertOK().
		AssertInertia("Categories/Show").
		AssertProp("category.title", "Updated").
		AssertProp("category.slug", "updated")
}

func TestCategoriesCanBeDeleted(t *testing.T) {
	client := tests.New(t)
	category := client.Create(factories.Category)

	client.Delete(fmt.Sprintf("/categories/%d", category.ID)).
		AssertRedirect("/categories")

	client.Get(fmt.Sprintf("/categories/%d", category.ID)).AssertNotFound()
}
