package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

var cartMoment = time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)

func TestGuestCanAddUpdateAndRemoveCartItems(t *testing.T) {
	client := tests.New(t)
	post := client.Create(factories.Post)

	client.Get("/shop").
		AssertOK().
		AssertInertia("shop/Index").
		AssertProp("cart", map[string]any{})

	client.From("/blog").
		Post(fmt.Sprintf("/shop/add/%d/2", post.ID), nil).
		AssertRedirectBack().
		AssertFlash("toast", "Cart updated")

	client.Get("/shop").
		AssertOK().
		AssertProp(fmt.Sprintf("cart.%d.post.title", post.ID), post.Title).
		AssertProp(fmt.Sprintf("cart.%d.count", post.ID), 2)

	client.From("/shop").
		Post(fmt.Sprintf("/shop/add/%d/5", post.ID), nil).
		AssertRedirectBack()

	client.Get("/shop").AssertProp(fmt.Sprintf("cart.%d.count", post.ID), 5)

	client.From("/shop").
		Post(fmt.Sprintf("/shop/add/%d/0", post.ID), nil).
		AssertRedirectBack()

	client.Get("/shop").AssertProp("cart", map[string]any{})
}

func TestCartSyncsAuthenticatedUsersDatabase(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	first := client.Create(factories.Post)
	second := client.Create(factories.Post, func(post *models.Post) {
		post.Posted = true
	})
	client.TravelTo(cartMoment)

	client.ActingAs(&user).From("/blog").
		Post(fmt.Sprintf("/shop/add/%d/2", first.ID), nil).
		AssertRedirectBack()

	client.ActingAs(&user).From("/shop").
		Post(fmt.Sprintf("/shop/add/%d/3", second.ID), nil).
		AssertRedirectBack()

	rows, err := model.Query[models.ShoppingCart]().
		WhereEq("user_id", user.ID).
		OrderBy("post_id").
		Get(client.Context())
	if err != nil {
		t.Fatalf("reading cart rows: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("want 2 cart rows, got %d", len(rows))
	}
	for _, row := range rows {
		if row.Control != cartMoment.Unix() {
			t.Fatalf("want control %d, got %d", cartMoment.Unix(), row.Control)
		}
	}
	if rows[0].PostID != first.ID || rows[0].Count != 2 {
		t.Fatalf("unexpected first cart row: %+v", rows[0])
	}
	if rows[1].PostID != second.ID || rows[1].Count != 3 {
		t.Fatalf("unexpected second cart row: %+v", rows[1])
	}

	client.ActingAs(&user).From("/shop").
		Post(fmt.Sprintf("/shop/add/%d/0", first.ID), nil).
		AssertRedirectBack()

	rows, err = model.Query[models.ShoppingCart]().
		WhereEq("user_id", user.ID).
		Get(client.Context())
	if err != nil {
		t.Fatalf("reading cart rows: %v", err)
	}
	if len(rows) != 1 || rows[0].PostID != second.ID || rows[0].Count != 3 {
		t.Fatalf("want only the second post with count 3, got %+v", rows)
	}

	client.ActingAs(&user).Get("/shop").
		AssertProp(fmt.Sprintf("cart.%d.count", second.ID), 3)

}

func TestCartSyncRemovesStaleRowsAndIgnoresMissingPosts(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	post := client.Create(factories.Post)
	client.Create(factories.ShoppingCart.For("user", user).For("post", post), func(cart *models.ShoppingCart) {
		cart.Control = 1
	})
	client.TravelTo(cartMoment)

	client.WithSession(map[string]any{
		"cart": map[string]any{
			"9999": map[string]any{"post": map[string]any{"id": 9999, "title": "Deleted"}, "count": 4},
		},
	})

	client.ActingAs(&user).From("/blog").
		Post(fmt.Sprintf("/shop/add/%d/1", post.ID), nil).
		AssertRedirectBack()

	rows, err := model.Query[models.ShoppingCart]().
		WhereEq("user_id", user.ID).
		Get(client.Context())
	if err != nil {
		t.Fatalf("reading cart rows: %v", err)
	}
	if len(rows) != 1 || rows[0].PostID != post.ID || rows[0].Control != cartMoment.Unix() {
		t.Fatalf("want only the fresh post row, got %+v", rows)
	}
}

func TestCartAddRejectsUnknownPostOrInvalidCount(t *testing.T) {
	client := tests.New(t)
	post := client.Create(factories.Post)

	client.From("/blog").Post("/shop/add/99999/1", nil).AssertNotFound()
	client.From("/blog").Post(fmt.Sprintf("/shop/add/%d/not-a-number", post.ID), nil).AssertNotFound()
}
