package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/api"
	"app/handlers/apitokens"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Name("api.").Group(func(route *routing.Router) {
		route.Get("/version", version)
		route.Post("/login", api.Login)

		route.Get("/categories/all", api.AllCategories)
		route.Get("/categories/{category}", api.ShowCategory)
		route.Get("/categories", api.IndexCategories)

		route.Get("/posts/all", api.AllPosts)
		route.Get("/posts/{post}", api.ShowPost)
		route.Get("/posts", api.IndexPosts)

		route.Middleware(auth.Via(apitokens.User)).Group(func(route *routing.Router) {
			route.Resource("categories", routing.Resource{
				Store:   api.StoreCategory,
				Update:  api.UpdateCategory,
				Destroy: api.DestroyCategory,
			})
			route.Resource("posts", routing.Resource{
				Store:   api.StorePost,
				Update:  api.UpdatePost,
				Destroy: api.DestroyPost,
			})
			route.Delete("/logout/{token_id}", api.Logout)
		})
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
