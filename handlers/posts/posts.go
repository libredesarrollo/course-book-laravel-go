package posts

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type StorePost struct {
	CategoryID  int64   `json:"category_id"`
	Title       string  `json:"title"`
	Slug        string  `json:"slug"`
	Description *string `json:"description"`
	Posted      bool    `json:"posted"`
}

func (f *StorePost) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CategoryID, rule.Required, model.Exists[models.Category]()),
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Slug, rule.Required, rule.Max(255), model.Unique[models.Post]()),
		rule.Field(&f.Description, rule.Max(5000)),
	)
}

func Index(r *web.Request) *web.Response {
	posts, err := model.Query[models.Post]().With("category").Latest("created_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Posts/Index", inertia.Props{"posts": posts})
}

func Create(r *web.Request) *web.Response {
	categories, err := model.Query[models.Category]().OrderBy("title").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Posts/Create", inertia.Props{"categories": categories})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StorePost]()
	if err != nil {
		return web.Fail(err)
	}

	post := models.Post{
		CategoryID:  form.CategoryID,
		Title:       form.Title,
		Slug:        form.Slug,
		Description: form.Description,
		Posted:      form.Posted,
	}
	if err := model.Create(r, &post); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Post creado.")

	return web.RedirectRoute("posts.show", "post", &post)
}

func Show(r *web.Request) *web.Response {
	post, err := model.Query[models.Post]().With("category").FromRoute(r, "post")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Posts/Show", inertia.Props{"post": post})
}

func Edit(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r, "post")
	if err != nil {
		return web.Fail(err)
	}

	categories, err := model.Query[models.Category]().OrderBy("title").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Posts/Edit", inertia.Props{"post": post, "categories": categories})
}

func Update(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r, "post")
	if err != nil {
		return web.Fail(err)
	}

	var form struct {
		CategoryID  int64   `json:"category_id"`
		Title       string  `json:"title"`
		Slug        string  `json:"slug"`
		Description *string `json:"description"`
		Posted      bool    `json:"posted"`
	}
	err = r.ValidateInto(&form,
		rule.Field(&form.CategoryID, rule.Required, model.Exists[models.Category]()),
		rule.Field(&form.Title, rule.Required, rule.Max(255)),
		rule.Field(&form.Slug, rule.Required, rule.Max(255), model.Unique[models.Post]().Ignore(post)),
		rule.Field(&form.Description, rule.Max(5000)),
	)
	if err != nil {
		return web.Fail(err)
	}

	post.CategoryID = form.CategoryID
	post.Title = form.Title
	post.Slug = form.Slug
	post.Description = form.Description
	post.Posted = form.Posted
	if err := model.Save(r, &post); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Post actualizado.")

	return web.RedirectRoute("posts.show", "post", &post)
}

func Destroy(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r, "post")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &post); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Post eliminado.")

	return web.RedirectRoute("posts.index")
}
