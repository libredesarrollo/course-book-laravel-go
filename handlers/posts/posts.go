package posts

import (
	"cmp"
	"strconv"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

const perPage = 15

type StorePost struct {
	CategoryID  int64       `json:"category_id"`
	Title       string      `json:"title"`
	Slug        string      `json:"slug"`
	Description *string     `json:"description"`
	Posted      bool        `json:"posted"`
	Image       *web.Upload `json:"image"`
}

func (f *StorePost) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CategoryID, rule.Required, model.Exists[models.Category]()),
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Slug, rule.Required, rule.Max(255), model.Unique[models.Post]()),
		rule.Field(&f.Description, rule.Max(5000)),
		rule.Field(&f.Image, rule.Mimes("jpg", "jpeg", "png", "gif"), rule.Max(10240)),
	)
}

type IndexFilters struct {
	CategoryID    int64     `json:"category_id"`
	Posted        string    `json:"posted"`
	Search        string    `json:"search"`
	From          date.Date `json:"from"`
	To            date.Date `json:"to"`
	SortColumn    string    `json:"sortColumn"`
	SortDirection string    `json:"sortDirection"`
}

var postSortColumns = map[string]string{
	"id":          "id",
	"title":       "title",
	"slug":        "slug",
	"created_at":  "created_at",
	"category_id": "category_id",
	"posted":      "posted",
}

func Index(r *web.Request) *web.Response {
	filters := IndexFilters{SortColumn: "id", SortDirection: "desc"}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	direction, err := db.ParseDirection(cmp.Or(filters.SortDirection, "desc"))
	if err != nil {
		return web.Fail(err)
	}

	column, allowed := postSortColumns[filters.SortColumn]
	if !allowed {
		column = "id"
	}

	posts, err := model.Query[models.Post]().
		With("category").
		When(filters.CategoryID != 0, func(q *model.Builder[models.Post]) *model.Builder[models.Post] {
			return q.WhereEq("category_id", filters.CategoryID)
		}).
		When(filters.Posted == "yes" || filters.Posted == "not", func(q *model.Builder[models.Post]) *model.Builder[models.Post] {
			return q.WhereEq("posted", filters.Posted == "yes")
		}).
		When(filters.Search != "", func(q *model.Builder[models.Post]) *model.Builder[models.Post] {
			pattern := "%" + filters.Search + "%"

			return q.WhereGroup(func(q *model.Builder[models.Post]) *model.Builder[models.Post] {
				return q.OrWhereLike("title", pattern, false).
					OrWhereLike("slug", pattern, false).
					OrWhereLike("description", pattern, false)
			})
		}).
		When(!filters.From.IsZero() && !filters.To.IsZero(), func(q *model.Builder[models.Post]) *model.Builder[models.Post] {
			return q.WhereBetween("created_at", filters.From.In(time.UTC), filters.To.AddDays(1).In(time.UTC))
		}).
		OrderByDirection(column, direction).
		When(column != "id", func(q *model.Builder[models.Post]) *model.Builder[models.Post] {
			return q.OrderBy("id")
		}).
		Paginate(r, r.Page(perPage))
	if err != nil {
		return web.Fail(err)
	}

	categories, err := model.Query[models.Category]().OrderBy("title").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Posts/Index", inertia.Props{
		"posts":      posts.WithQueryString(),
		"categories": categories,
		"filters":    filterProps(filters, column, direction),
	})
}

func filterProps(filters IndexFilters, column string, direction db.Direction) map[string]string {
	categoryID := ""
	if filters.CategoryID != 0 {
		categoryID = strconv.FormatInt(filters.CategoryID, 10)
	}

	from, to := "", ""
	if !filters.From.IsZero() {
		from = filters.From.String()
	}
	if !filters.To.IsZero() {
		to = filters.To.String()
	}

	return map[string]string{
		"category_id":   categoryID,
		"posted":        filters.Posted,
		"search":        filters.Search,
		"from":          from,
		"to":            to,
		"sortColumn":    column,
		"sortDirection": direction.String(),
	}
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

	if err := actions.StorePostImage(r, &post, form.Image); err != nil {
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
		CategoryID  int64       `json:"category_id"`
		Title       string      `json:"title"`
		Slug        string      `json:"slug"`
		Description *string     `json:"description"`
		Posted      bool        `json:"posted"`
		Image       *web.Upload `json:"image"`
	}
	err = r.ValidateInto(&form,
		rule.Field(&form.CategoryID, rule.Required, model.Exists[models.Category]()),
		rule.Field(&form.Title, rule.Required, rule.Max(255)),
		rule.Field(&form.Slug, rule.Required, rule.Max(255), model.Unique[models.Post]().Ignore(post)),
		rule.Field(&form.Description, rule.Max(5000)),
		rule.Field(&form.Image, rule.Mimes("jpg", "jpeg", "png", "gif"), rule.Max(10240)),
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

	if err := actions.StorePostImage(r, &post, form.Image); err != nil {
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
