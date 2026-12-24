package api

import (
	"database/sql"
	"errors"
	"net/http"

	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/apitokens"
	"app/models"
)

type loginInput struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *loginInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

func Login(r *web.Request) *web.Response {
	var form loginInput
	if err := validateInput(r, &form); err != nil {
		return web.Fail(err)
	}

	user, err := model.Query[models.User]().WhereEq("email", form.Email).First(r)
	if errors.Is(err, sql.ErrNoRows) {
		return unauthorized()
	}
	if err != nil {
		return web.Fail(err)
	}
	if !hash.Check(form.Password, user.Password) {
		return unauthorized()
	}

	plain := str.Random(40)
	token := models.PersonalAccessToken{
		UserID: user.ID,
		Name:   "myapptoken",
		Token:  apitokens.HashToken(plain),
	}
	if err := model.Create(r, &token); err != nil {
		return web.Fail(err)
	}

	return web.JSON(plain)
}

func Logout(r *web.Request) *web.Response {
	tokenID, err := r.PathInt("token_id")
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	_, err = model.Query[models.PersonalAccessToken]().
		WhereEq("user_id", user.ID).
		WhereEq("id", tokenID).
		Delete(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func unauthorized() *web.Response {
	return web.JSON("Invalid credentials").WithStatus(http.StatusUnauthorized)
}
