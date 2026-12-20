package blog

import (
	"cmp"
	"context"
	"strconv"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

const perPage = 15

type IndexFilters struct {
	Type          string    `json:"type"`
	CategoryID    int64     `json:"category_id"`
	Search        string    `json:"search"`
	From          date.Date `json:"from"`
	To            date.Date `json:"to"`
	SortColumn    string    `json:"sortColumn"`
	SortDirection string    `json:"sortDirection"`
}

var blogSortColumns = map[string]string{
	"id":          "id",
	"title":       "title",
	"slug":        "slug",
	"date":        "date",
	"posted":      "posted",
	"type":        "type",
	"category_id": "category_id",
	"created_at":  "created_at",
}

func Index(r *web.Request) *web.Response {
	filters := IndexFilters{SortColumn: "id", SortDirection: "desc"}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	column, direction, err := resolveSort(filters.SortColumn, filters.SortDirection)
	if err != nil {
		return web.Fail(err)
	}

	query := blogQuery(model.Query[models.Post]().With("category"), filters, column, direction)

	return inertia.Render("blog/Index", inertia.Props{
		"posts": inertia.Defer(func(ctx context.Context) (any, error) {
			time.Sleep(2 * time.Second)

			paginator, err := query.Paginate(ctx, r.Page(perPage))
			if err != nil {
				return nil, err
			}

			return paginator.WithQueryString(), nil
		}, "posts"),
		"categories": inertia.Once(func(ctx context.Context) (any, error) {
			return model.Query[models.Category]().OrderBy("title").Get(ctx)
		}),
		"filters": filterProps(filters, column, direction),
	})
}

func Show(r *web.Request) *web.Response {
	post, err := model.Query[models.Post]().With("category").FromRouteBy(r, "post", "slug")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("blog/Show", inertia.Props{"post": post})
}

func IndexInfiniteScroll(r *web.Request) *web.Response {
	return inertia.Render("blog/infinitescroll/Index", inertia.Props{
		"posts": inertia.Scroll(func(ctx context.Context) (any, error) {
			return model.Query[models.Post]().
				With("category").
				Latest("created_at").
				Latest("id").
				CursorPaginate(ctx, r.PageNamed("posts", 10))
		}),
	})
}

func blogQuery(query *model.Builder[models.Post], filters IndexFilters, column string, direction db.Direction) *model.Builder[models.Post] {
	return query.
		When(filters.Type != "" && filters.Type != "all", func(q *model.Builder[models.Post]) *model.Builder[models.Post] {
			return q.WhereEq("type", filters.Type)
		}).
		When(filters.CategoryID != 0, func(q *model.Builder[models.Post]) *model.Builder[models.Post] {
			return q.WhereEq("category_id", filters.CategoryID)
		}).
		When(filters.Search != "", func(q *model.Builder[models.Post]) *model.Builder[models.Post] {
			pattern := "%" + filters.Search + "%"

			return q.WhereGroup(func(q *model.Builder[models.Post]) *model.Builder[models.Post] {
				return q.OrWhereLike("id", pattern, false).
					OrWhereLike("description", pattern, false).
					OrWhereLike("title", pattern, false)
			})
		}).
		When(!filters.From.IsZero() && !filters.To.IsZero(), func(q *model.Builder[models.Post]) *model.Builder[models.Post] {
			return q.WhereBetween("date", filters.From.In(time.UTC), filters.To.AddDays(1).In(time.UTC))
		}).
		OrderByDirection(column, direction).
		When(column != "id", func(q *model.Builder[models.Post]) *model.Builder[models.Post] {
			return q.OrderBy("id")
		})
}

func resolveSort(column, direction string) (string, db.Direction, error) {
	allowed, ok := blogSortColumns[column]
	if !ok {
		allowed = "id"
	}

	dir, err := db.ParseDirection(cmp.Or(direction, "desc"))
	if err != nil {
		return "", db.Asc, err
	}

	return allowed, dir, nil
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
		"type":          filters.Type,
		"category_id":   categoryID,
		"search":        filters.Search,
		"from":          from,
		"to":            to,
		"sortColumn":    column,
		"sortDirection": direction.String(),
	}
}
