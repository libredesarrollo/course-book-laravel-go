package postuploads

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type StoreImage struct {
	Image *web.Upload `json:"image"`
}

func (f *StoreImage) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Image, rule.Required, rule.Mimes("jpg", "jpeg", "png", "gif"), rule.Max(10240)),
	)
}

func Store(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r, "post")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreImage]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.StorePostImage(r, &post, form.Image); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Imagen del post actualizada.")

	return web.RedirectRoute("posts.edit", "post", &post)
}

func Destroy(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r, "post")
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.DeletePostImage(r, &post); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Imagen del post eliminada.")

	return web.RedirectRoute("posts.edit", "post", &post)
}
