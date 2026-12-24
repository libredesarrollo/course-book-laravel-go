package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/handlers/apitokens"
	"app/models"
	"app/tests"
)

func apiLogin(client *laraveltest.Client) string {
	user := client.Create(factories.User)

	res := client.PostJSON("/api/login", map[string]any{
		"email":    user.Email,
		"password": "password",
	}).AssertOK()

	return res.JSON[string]()
}

func TestAPILoginIssuesAHashedBearerToken(t *testing.T) {
	client := tests.New(t)
	token := apiLogin(client)

	if len(token) != 40 {
		t.Fatalf("want a 40 character token, got %q (%d)", token, len(token))
	}

	client.AssertDatabaseHas("personal_access_tokens", map[string]any{
		"name":  "myapptoken",
		"token": apitokens.HashToken(token),
	})
}

func TestAPILoginRejectsInvalidCredentialsAndMissingFields(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User)

	client.PostJSON("/api/login", map[string]any{
		"email":    "nobody@example.com",
		"password": "password",
	}).AssertStatus(401).AssertJSON("Invalid credentials")

	client.PostJSON("/api/login", map[string]any{
		"email": "not-an-email",
	}).AssertStatus(422).AssertInvalid("email", "password")
}

func TestAPICategoriesCRUDAndCache(t *testing.T) {
	client := tests.New(t)
	token := apiLogin(client)
	authed := client.WithToken(token)

	client.GetJSON("/api/categories/all").AssertOK().AssertExactJSON([]any{})

	res := authed.PostJSON("/api/categories", map[string]any{"title": "Books"}).
		AssertCreated().
		AssertJSON(map[string]any{"title": "Books", "slug": "books"})
	id := res.JSON[map[string]any]()["id"]

	client.GetJSON("/api/categories/all").
		AssertOK().
		AssertJSONCount("", 1).
		AssertJSONPath("0.slug", "books")

	client.GetJSON("/api/categories").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.title", "Books")

	client.GetJSON(fmt.Sprintf("/api/categories/%v", id)).
		AssertOK().
		AssertJSONPath("title", "Books")

	authed.PutJSON(fmt.Sprintf("/api/categories/%v", id), map[string]any{"title": "Comics"}).
		AssertOK().
		AssertJSON(map[string]any{"title": "Comics", "slug": "comics"})

	client.GetJSON("/api/categories/all").
		AssertOK().
		AssertJSONPath("0.title", "Comics")

	authed.Delete(fmt.Sprintf("/api/categories/%v", id)).AssertNoContent()

	client.GetJSON("/api/categories/all").AssertOK().AssertExactJSON([]any{})
}

func TestAPICategoriesRequireATokenForWrites(t *testing.T) {
	client := tests.New(t)
	category := client.Create(factories.Category)

	client.PostJSON("/api/categories", map[string]any{"title": "Films"}).AssertUnauthorized()
	client.Delete(fmt.Sprintf("/api/categories/%d", category.ID)).AssertUnauthorized()
	client.PutJSON(fmt.Sprintf("/api/categories/%d", category.ID), map[string]any{"title": "Films"}).AssertUnauthorized()
}

func TestAPICategoriesValidateInput(t *testing.T) {
	client := tests.New(t)
	authed := client.WithToken(apiLogin(client))
	client.Create(factories.Category, func(category *models.Category) {
		category.Title = "Music"
		category.Slug = "music"
	})

	authed.PostJSON("/api/categories", map[string]any{"title": "Ab"}).
		AssertStatus(422).AssertInvalid("title")

	authed.PostJSON("/api/categories", map[string]any{"title": "Music"}).
		AssertStatus(422).AssertInvalid("slug")

	authed.PostJSON("/api/categories", map[string]any{"title": "!!!ab"}).
		AssertStatus(422).AssertInvalid("slug")

	authed.PostJSON("/api/categories", map[string]any{"title": "Films", "slug": "bad slug!"}).
		AssertStatus(422).AssertInvalid("slug")

	authed.PostJSON("/api/categories", map[string]any{"title": "Films", "slug": "CUSTOM-SLUG"}).
		AssertCreated().AssertJSONPath("slug", "custom-slug")
}

func TestAPIUpdatingAResourceKeepsItsOwnSlug(t *testing.T) {
	client := tests.New(t)
	authed := client.WithToken(apiLogin(client))

	category := client.Create(factories.Category, func(category *models.Category) {
		category.Title = "Music"
		category.Slug = "music"
	})
	post := client.Create(factories.Post, func(post *models.Post) {
		post.Title = "First"
		post.Slug = "first"
		post.CategoryID = category.ID
	})

	authed.PutJSON(fmt.Sprintf("/api/categories/%d", category.ID), map[string]any{
		"title": "Music",
		"slug":  "Music",
	}).AssertOK().AssertJSONPath("slug", "music")

	authed.PutJSON(fmt.Sprintf("/api/posts/%d", post.ID), map[string]any{
		"title":       "First",
		"slug":        "First",
		"category_id": category.ID,
		"description": "Description",
	}).AssertOK().AssertJSONPath("slug", "first")
}

func TestAPIPostsCRUD(t *testing.T) {
	client := tests.New(t)
	authed := client.WithToken(apiLogin(client))
	category := client.Create(factories.Category, func(category *models.Category) {
		category.Title = "News"
		category.Slug = "news"
	})

	res := authed.PostJSON("/api/posts", map[string]any{
		"title":       "First post",
		"category_id": category.ID,
		"description": "A short description",
		"type":        "course",
		"posted":      true,
	}).AssertCreated().AssertJSON(map[string]any{
		"title":  "First post",
		"slug":   "first-post",
		"type":   "course",
		"posted": true,
		"date":   "",
		"image":  nil,
		"text":   nil,
	})
	id := res.JSON[map[string]any]()["id"]

	client.GetJSON("/api/posts/all").AssertOK().AssertJSONCount("", 1)
	client.GetJSON("/api/posts").AssertOK().AssertJSONCount("data", 1)
	client.GetJSON(fmt.Sprintf("/api/posts/%v", id)).AssertOK().AssertJSONPath("title", "First post")

	authed.PutJSON(fmt.Sprintf("/api/posts/%v", id), map[string]any{
		"title":       "Updated post",
		"category_id": category.ID,
		"description": "Updated description",
		"date":        "2026-12-24",
	}).AssertOK().AssertJSON(map[string]any{
		"title": "Updated post",
		"slug":  "updated-post",
		"date":  "2026-12-24",
	})

	authed.Delete(fmt.Sprintf("/api/posts/%v", id)).AssertNoContent()

	client.GetJSON("/api/posts/all").AssertOK().AssertExactJSON([]any{})
}

func TestAPIPostsRequireATokenForWritesAndValidateInput(t *testing.T) {
	client := tests.New(t)
	category := client.Create(factories.Category)

	client.PostJSON("/api/posts", map[string]any{
		"title":       "First post",
		"category_id": category.ID,
		"description": "A short description",
	}).AssertUnauthorized()

	authed := client.WithToken(apiLogin(client))

	authed.PostJSON("/api/posts", map[string]any{"title": "Ab"}).
		AssertStatus(422).AssertInvalid("category_id", "title", "description")

	authed.PostJSON("/api/posts", map[string]any{
		"title":       "First post",
		"category_id": 99999,
		"description": "A short description",
		"date":        "not-a-date",
		"type":        "unknown",
	}).AssertStatus(422).AssertInvalid("category_id", "date", "type")
}

func TestAPILogoutRevokesOnlyTheGivenToken(t *testing.T) {
	client := tests.New(t)
	token := apiLogin(client)
	authed := client.WithToken(token)

	record, err := model.Query[models.PersonalAccessToken]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	authed.Delete(fmt.Sprintf("/api/logout/%d", record.ID)).AssertNoContent()

	authed.PostJSON("/api/categories", map[string]any{"title": "After logout"}).AssertUnauthorized()
}
