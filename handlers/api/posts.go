package api

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func AllPosts(r *web.Request) *web.Response {
	posts, err := model.Query[models.Post]().OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(posts)
}

func IndexPosts(r *web.Request) *web.Response {
	posts, err := model.Query[models.Post]().OrderBy("id").Paginate(r, r.Page(10))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(posts)
}

func ShowPost(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r, "post")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(post)
}

func StorePost(r *web.Request) *web.Response {
	var form postInput
	if err := validateInput(r, &form, postRules(&form, nil)...); err != nil {
		return web.Fail(err)
	}

	post := models.Post{}
	form.fill(&post)
	if err := model.Create(r, &post); err != nil {
		return web.Fail(err)
	}

	return web.Created(post)
}

func UpdatePost(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r, "post")
	if err != nil {
		return web.Fail(err)
	}

	var form postInput
	if err := validateInput(r, &form, postRules(&form, post)...); err != nil {
		return web.Fail(err)
	}

	form.fill(&post)
	if err := model.Save(r, &post); err != nil {
		return web.Fail(err)
	}

	return web.JSON(post)
}

func DestroyPost(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r, "post")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &post); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
