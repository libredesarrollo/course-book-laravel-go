package company

import (
	"fmt"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Form struct {
	Name             string `json:"name"`
	Identification   string `json:"identification"`
	Email            string `json:"email"`
	Extra            string `json:"extra"`
	Choices          string `json:"choices"`
	ContactGeneralID int64  `json:"contact_general_id"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Min(2), rule.Max(255)),
		rule.Field(&f.Identification, rule.Required, rule.Min(2), rule.Max(50)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Min(2), rule.Max(80)),
		rule.Field(&f.Extra, rule.Required, rule.Min(2), rule.Max(255)),
		rule.Field(&f.Choices, rule.Required, rule.In("advert", "post", "course", "movie", "other")),
		rule.Field(&f.ContactGeneralID, rule.Required, model.Exists[models.ContactGeneral]()),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	contact := models.ContactCompany{
		Name:             form.Name,
		Identification:   form.Identification,
		Email:            form.Email,
		Extra:            form.Extra,
		Choices:          form.Choices,
		ContactGeneralID: form.ContactGeneralID,
	}
	if err := model.Create(r, &contact); err != nil {
		return web.Fail(err)
	}

	return web.Redirect(fmt.Sprintf("/contact/general/%d/edit", form.ContactGeneralID))
}

func Update(r *web.Request) *web.Response {
	contact, err := model.FromRoute[models.ContactCompany](r, "company")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	contact.Name = form.Name
	contact.Identification = form.Identification
	contact.Email = form.Email
	contact.Extra = form.Extra
	contact.Choices = form.Choices
	contact.ContactGeneralID = form.ContactGeneralID

	if err := model.Save(r, &contact); err != nil {
		return web.Fail(err)
	}

	return web.Redirect(fmt.Sprintf("/contact/general/%d/edit", contact.ContactGeneralID))
}
