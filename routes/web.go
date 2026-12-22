package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/guards"
	"app/handlers/blog"
	"app/handlers/categories"
	contactcompany "app/handlers/contact/company"
	contactdetail "app/handlers/contact/detail"
	contactgeneral "app/handlers/contact/general"
	contactperson "app/handlers/contact/person"
	"app/handlers/dashboard"
	"app/handlers/posts"
	"app/handlers/postuploads"
	"app/handlers/registrations"
	"app/handlers/sessions"
	"app/handlers/shop"
	"app/handlers/todos"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)

		route.Get("/register", registrations.Create).Name("register")
		route.Post("/register", registrations.Store)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/dashboard", dashboard.Show).Name("dashboard")
		route.Post("/logout", sessions.Destroy).Name("logout")
	})

	route.Middleware(auth.Authenticate{}, guards.RequireAdmin{}).Group(func(route *routing.Router) {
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

		route.Post("/posts/{post}/image", postuploads.Store).Name("posts.image.store")
		route.Delete("/posts/{post}/image", postuploads.Destroy).Name("posts.image.destroy")
	})

	route.Middleware(auth.Authenticate{}).Prefix("/todo").Group(func(route *routing.Router) {
		route.Get("/", todos.Index).Name("todo.index")
		route.Post("/store", todos.Store).Name("todo.store")
		route.Put("/update/{todo}", todos.Update).Name("todo.update")
		route.Delete("/destroy/{todo?}", todos.Destroy).Name("todo.destroy")
		route.Post("/status/{todo}", todos.Status).Name("todo.status")
		route.Post("/order", todos.Order).Name("todo.order")
	})

	route.Prefix("/contact").Group(func(route *routing.Router) {
		route.Get("/general/create", contactgeneral.Create).Name("contact-general.create")
		route.Post("/general", contactgeneral.Store).Name("contact-general.store")
		route.Get("/general/{general}/edit", contactgeneral.Edit).Name("contact-general.edit")
		route.Put("/general/{general}", contactgeneral.Update).Name("contact-general.update")

		route.Post("/person", contactperson.Store).Name("contact-person.store")
		route.Put("/person/{person}", contactperson.Update).Name("contact-person.update")

		route.Post("/company", contactcompany.Store).Name("contact-company.store")
		route.Put("/company/{company}", contactcompany.Update).Name("contact-company.update")

		route.Post("/detail", contactdetail.Store).Name("contact-detail.store")
		route.Put("/detail/{detail}", contactdetail.Update).Name("contact-detail.update")
	})

	route.Prefix("/shop").Group(func(route *routing.Router) {
		route.Get("/", shop.Index).Name("shop.index")
		route.Post("/add/{post}/{count}", shop.Add).Name("shop.add")
	})

	route.Prefix("/blog").Group(func(route *routing.Router) {
		route.Get("/", blog.Index).Name("web.index")
		route.Get("/infinite-scroll/posts", blog.IndexInfiniteScroll).Name("blog.posts.index")
		route.Get("/{post:slug}", blog.Show).Name("web.show")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
