package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/categories"
	"app/handlers/posts"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

	route.Resource("categories", routing.Resource{
		Index:   categories.Index,
		Create:  categories.Create,
		Store:   categories.Store,
		Show:    categories.Show,
		Edit:    categories.Edit,
		Update:  categories.Update,
		Destroy: categories.Destroy,
	})

	route.Resource("posts", routing.Resource{
		Index:   posts.Index,
		Create:  posts.Create,
		Store:   posts.Store,
		Show:    posts.Show,
		Edit:    posts.Edit,
		Update:  posts.Update,
		Destroy: posts.Destroy,
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
