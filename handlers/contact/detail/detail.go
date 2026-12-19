package detail

import (
	"fmt"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Form struct {
	Extra            string `json:"extra"`
	ContactGeneralID int64  `json:"contact_general_id"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Extra, rule.Required, rule.Min(2), rule.Max(500)),
		rule.Field(&f.ContactGeneralID, rule.Required, model.Exists[models.ContactGeneral]()),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	contact := models.ContactDetail{
		Extra:            form.Extra,
		ContactGeneralID: form.ContactGeneralID,
	}
	if err := model.Create(r, &contact); err != nil {
		return web.Fail(err)
	}

	return web.Redirect(fmt.Sprintf("/contact/general/%d/edit", form.ContactGeneralID))
}

func Update(r *web.Request) *web.Response {
	contact, err := model.FromRoute[models.ContactDetail](r, "detail")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	contact.Extra = form.Extra
	contact.ContactGeneralID = form.ContactGeneralID

	if err := model.Save(r, &contact); err != nil {
		return web.Fail(err)
	}

	return web.Redirect(fmt.Sprintf("/contact/general/%d/edit", contact.ContactGeneralID))
}
