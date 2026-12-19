package general

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Form struct {
	Subject string `json:"subject"`
	Type    string `json:"type"`
	Message string `json:"message"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Subject, rule.Required, rule.Min(2), rule.Max(255)),
		rule.Field(&f.Type, rule.Required, rule.In("company", "person")),
		rule.Field(&f.Message, rule.Required, rule.Min(2)),
	)
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Contact/General/Step", inertia.Props{
		"step": step(nil),
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	contact := models.ContactGeneral{
		Subject: form.Subject,
		Type:    form.Type,
		Message: form.Message,
	}
	if err := model.Create(r, &contact); err != nil {
		return web.Fail(err)
	}

	return web.Redirect(fmt.Sprintf("/contact/general/%d/edit", contact.ID))
}

func Edit(r *web.Request) *web.Response {
	contact, err := model.Query[models.ContactGeneral]().
		With("company", "person", "detail").
		FromRoute(r, "general")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Contact/General/Step", inertia.Props{
		"step":           step(&contact),
		"contactGeneral": contact,
	})
}

func Update(r *web.Request) *web.Response {
	contact, err := model.FromRoute[models.ContactGeneral](r, "general")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	contact.Subject = form.Subject
	contact.Type = form.Type
	contact.Message = form.Message

	if err := model.Save(r, &contact); err != nil {
		return web.Fail(err)
	}

	return web.Redirect(fmt.Sprintf("/contact/general/%d/edit", contact.ID))
}

func step(contact *models.ContactGeneral) float64 {
	if contact == nil {
		return 1
	}
	if contact.Company == nil && contact.Type == "company" {
		return 2
	}
	if contact.Person == nil && contact.Type == "person" {
		return 2.5
	}
	if contact.Detail == nil {
		return 3
	}
	return 4
}
