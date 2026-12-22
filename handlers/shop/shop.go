package shop

import (
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	return inertia.Render("shop/Index")
}

func Add(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r, "post")
	if err != nil {
		return web.Fail(err)
	}

	count, err := r.PathInt("count")
	if err != nil {
		return web.Fail(err)
	}

	cart := actions.CartOf(r)
	key := strconv.FormatInt(post.ID, 10)

	switch {
	case count <= 0:
		delete(cart, key)
	default:
		if item, exists := cart[key]; exists {
			item.Count = int(count)
			cart[key] = item
		} else {
			cart[key] = models.CartItem{Post: post, Count: int(count)}
		}
	}

	r.Session().Put("cart", cart)

	if err := actions.SyncCart(r, cart); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Cart updated")

	return web.Back()
}
