package categories

import (
	"fmt"
	"log"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type StoreCategory struct {
	Title string `json:"title"`
	Slug  string `json:"slug"`
}

func (f *StoreCategory) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Slug, rule.Required, rule.Max(255), model.Unique[models.Category]()),
	)
}

func Index(r *web.Request) *web.Response {
	categories, err := model.Query[models.Category]().WithCount("posts").OrderBy("title").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Categories/Index", inertia.Props{"categories": categories})
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Categories/Create")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreCategory]()
	if err != nil {
		return web.Fail(err)
	}

	// Imprime en consola / log
	fmt.Println("posts:", form)
	log.Printf("total posts: %d", form)

	category := models.Category{Title: form.Title, Slug: form.Slug}
	if err := model.Create(r, &category); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Categoría creada.")

	return web.RedirectRoute("categories.show", "category", &category)
}

func Show(r *web.Request) *web.Response {
	category, err := model.Query[models.Category]().With("posts").FromRoute(r, "category")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Categories/Show", inertia.Props{"category": category})
}

func Edit(r *web.Request) *web.Response {
	category, err := model.FromRoute[models.Category](r, "category")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Categories/Edit", inertia.Props{"category": category})
}

func Update(r *web.Request) *web.Response {
	// model.FromRoute[models.Category](...) lee el parámetro "category"
	// de la petición r (por ejemplo, 5) y busca esa Category en la base de datos.

	// los corchetes [] justo después del nombre de una función (FromRoute[models.Post]) son parámetros de tipo (type parameters) de una función genérica.
	category, err := model.FromRoute[models.Category](r, "category")
	if err != nil {
		return web.Fail(err)
	}

	var form struct {
		Title string `json:"title"`
		Slug  string `json:"slug"`
	}
	err = r.ValidateInto(&form,
		rule.Field(&form.Title, rule.Required, rule.Max(255)),
		rule.Field(&form.Slug, rule.Required, rule.Max(255), model.Unique[models.Category]().Ignore(category)),
	)
	if err != nil {
		return web.Fail(err)
	}

	category.Title = form.Title
	category.Slug = form.Slug
	if err := model.Save(r, &category); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Categoría actualizada.")

	return web.RedirectRoute("categories.show", "category", &category)
}

func Destroy(r *web.Request) *web.Response {
	category, err := model.FromRoute[models.Category](r, "category")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &category); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Categoría eliminada.")

	return web.RedirectRoute("categories.index")
}
