package todos

import (
	"math/rand/v2"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type TodoInput struct {
	Name string `json:"name"`
}

func (f *TodoInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Min(2), rule.Max(255)),
	)
}

type StatusInput struct {
	Status string `json:"status"`
}

func (f *StatusInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.Required, rule.In("0", "1")),
	)
}

type OrderInput struct {
	IDs []int64 `json:"ids"`
}

func (f *OrderInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.IDs, rule.Required, rule.Max(1000), rule.Each(rule.Required)),
	)
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	todos, err := model.Query[models.Todo]().
		WhereEq("user_id", user.ID).
		OrderBy("count").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("todo/Index", inertia.Props{"todos": todos})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[TodoInput]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	count, err := model.Query[models.Todo]().WhereEq("user_id", user.ID).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	todo := models.Todo{
		UserID: user.ID,
		Name:   form.Name,
		Count:  int64(count),
	}
	if err := model.Create(r, &todo); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("todo.index")
}

func Update(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	todo, err := ownedTodo(r, user)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[TodoInput]()
	if err != nil {
		return web.Fail(err)
	}

	todo.Name = form.Name
	if err := model.Save(r, &todo); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("todo.index")
}

func Destroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if r.PathValue("todo") == "" {
		if _, err := model.Query[models.Todo]().WhereEq("user_id", user.ID).Delete(r); err != nil {
			return web.Fail(err)
		}

		return web.RedirectRoute("todo.index")
	}

	todo, err := ownedTodo(r, user)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &todo); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("todo.index")
}

func Status(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	todo, err := ownedTodo(r, user)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StatusInput]()
	if err != nil {
		return web.Fail(err)
	}

	time.Sleep(2 * time.Second)

	if rate := services.From(r).TodoStatusErrorRate; rate > 0 && rand.IntN(100) < rate {
		var invalid validation.Errors
		invalid.Add("status", "Random error occurred - optimistic update will rollback")

		return web.InvalidErrors(invalid)
	}

	todo.Status = form.Status == "1"
	if err := model.Save(r, &todo); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("todo.index")
}

func Order(r *web.Request) *web.Response {
	form, err := r.Validate[OrderInput]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	for count, id := range form.IDs {
		_, err := model.Query[models.Todo]().
			WhereEq("user_id", user.ID).
			WhereEq("id", id).
			Update(r, db.Values{"count": count})
		if err != nil {
			return web.Fail(err)
		}
	}
	return web.RedirectRoute("todo.index")
	// return web.NoContent()
}

func ownedTodo(r *web.Request, user *models.User) (models.Todo, error) {
	todo, err := model.FromRoute[models.Todo](r, "todo")
	if err != nil {
		return models.Todo{}, err
	}

	if !todo.OwnedBy(user) {
		return models.Todo{}, auth.DenyAsNotFound()
	}

	return todo, nil
}
