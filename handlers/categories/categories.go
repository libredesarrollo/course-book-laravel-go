package categories

import (
	"cmp"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

const perPage = 15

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

type IndexFilters struct {
	Search        string `json:"search"`
	SortColumn    string `json:"sortColumn"`
	SortDirection string `json:"sortDirection"`
}

var categorySortColumns = map[string]string{
	"id":          "id",
	"title":       "title",
	"slug":        "slug",
	"created_at":  "created_at",
	"posts_count": "posts_count",
}

func Index(r *web.Request) *web.Response {

	// casteos del request es el equivalente manual a los Form Requests de Laravel PHP
	filters := IndexFilters{SortColumn: "id", SortDirection: "desc"}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	direction, err := db.ParseDirection(cmp.Or(filters.SortDirection, "desc"))
	if err != nil {
		return web.Fail(err)
	}

	column, allowed := categorySortColumns[filters.SortColumn]
	if !allowed {
		column = "id"
	}

	// construye el query
	query := model.Query[models.Category]().
		WithCount("posts").
		When(filters.Search != "", func(q *model.Builder[models.Category]) *model.Builder[models.Category] {
			pattern := "%" + filters.Search + "%"

			return q.WhereGroup(func(q *model.Builder[models.Category]) *model.Builder[models.Category] {
				return q.OrWhereLike("title", pattern, false).
					OrWhereLike("slug", pattern, false)
			})
		})

	if column == "posts_count" {
		query = query.OrderByRaw("(select count(*) from posts where posts.category_id = categories.id) " + direction.String())
	} else {
		query = query.OrderByDirection(column, direction)
	}

	if column != "id" {
		query = query.OrderBy("id")
	}

	// peticion
	categories, err := query.Paginate(r, r.Page(perPage))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Categories/Index", inertia.Props{
		"categories": categories.WithQueryString(),
		"filters": map[string]string{
			"search":        filters.Search,
			"sortColumn":    column,
			"sortDirection": direction.String(),
		},
	})
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Categories/Create")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreCategory]()
	if err != nil {
		return web.Fail(err)
	}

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
