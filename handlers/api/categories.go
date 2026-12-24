package api

import (
	"context"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

const allCategoriesCacheKey = "api:categories:all"

func AllCategories(r *web.Request) *web.Response {
	categories, err := cache.Remember(r, allCategoriesCacheKey, 120*time.Minute, func(ctx context.Context) ([]models.Category, error) {
		return model.Query[models.Category]().OrderBy("id").Get(ctx)
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(categories)
}

func IndexCategories(r *web.Request) *web.Response {
	categories, err := model.Query[models.Category]().OrderBy("id").Paginate(r, r.Page(10))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(categories)
}

func ShowCategory(r *web.Request) *web.Response {
	category, err := model.FromRoute[models.Category](r, "category")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(category)
}

func StoreCategory(r *web.Request) *web.Response {
	var form categoryInput
	if err := validateInput(r, &form, categoryRules(&form, nil)...); err != nil {
		return web.Fail(err)
	}

	category := models.Category{Title: form.Title, Slug: form.Slug}
	if err := model.Create(r, &category); err != nil {
		return web.Fail(err)
	}
	if err := cache.Forget(r, allCategoriesCacheKey); err != nil {
		return web.Fail(err)
	}

	return web.Created(category)
}

func UpdateCategory(r *web.Request) *web.Response {
	category, err := model.FromRoute[models.Category](r, "category")
	if err != nil {
		return web.Fail(err)
	}

	var form categoryInput
	if err := validateInput(r, &form, categoryRules(&form, category)...); err != nil {
		return web.Fail(err)
	}

	category.Title = form.Title
	category.Slug = form.Slug
	if err := model.Save(r, &category); err != nil {
		return web.Fail(err)
	}
	if err := cache.Forget(r, allCategoriesCacheKey); err != nil {
		return web.Fail(err)
	}

	return web.JSON(category)
}

func DestroyCategory(r *web.Request) *web.Response {
	category, err := model.FromRoute[models.Category](r, "category")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &category); err != nil {
		return web.Fail(err)
	}
	if err := cache.Forget(r, allCategoriesCacheKey); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
