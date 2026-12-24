package api

import (
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type preparer interface {
	Prepare()
}

func validateInput[T any](r *web.Request, form *T, rules ...validation.FieldRules) error {
	if err := r.BindInto(form); err != nil {
		return err
	}
	if prepare, ok := any(form).(preparer); ok {
		prepare.Prepare()
	}

	failed, err := validation.Validate(r, form, rules...)
	if err != nil {
		return err
	}
	if len(failed) > 0 {
		return &web.InputError{Fields: failed}
	}

	return nil
}

func slugFromTitle(title, slug string) string {
	if strings.TrimSpace(slug) != "" {
		return strings.ToLower(slug)
	}

	return str.Slug(title)
}

type categoryInput struct {
	Title string `json:"title"`
	Slug  string `json:"slug" transform:"lowercase"`
}

func (f *categoryInput) Prepare() {
	f.Slug = slugFromTitle(f.Title, f.Slug)
}

func categoryRules(form *categoryInput, ignore any) []validation.FieldRules {
	unique := model.Unique[models.Category]()
	if ignore != nil {
		unique = unique.Ignore(ignore)
	}

	return []validation.FieldRules{
		rule.Field(&form.Title, rule.Required, rule.Min(3), rule.Max(255)),
		rule.Field(&form.Slug, rule.Required, rule.Min(3), rule.Max(255), rule.AlphaDash, unique),
	}
}

type postInput struct {
	CategoryID  int64   `json:"category_id"`
	Title       string  `json:"title"`
	Slug        string  `json:"slug" transform:"lowercase"`
	Description string  `json:"description"`
	Type        string  `json:"type"`
	Date        *string `json:"date"`
	Image       *string `json:"image"`
	Text        *string `json:"text"`
	Posted      bool    `json:"posted"`
}

func (f *postInput) Prepare() {
	f.Slug = slugFromTitle(f.Title, f.Slug)
	if f.Type == "" {
		f.Type = "post"
	}
}

func postRules(form *postInput, ignore any) []validation.FieldRules {
	unique := model.Unique[models.Post]()
	if ignore != nil {
		unique = unique.Ignore(ignore)
	}

	return []validation.FieldRules{
		rule.Field(&form.CategoryID, rule.Required, model.Exists[models.Category]()),
		rule.Field(&form.Title, rule.Required, rule.Min(3), rule.Max(255)),
		rule.Field(&form.Slug, rule.Required, rule.Min(3), rule.Max(255), rule.AlphaDash, unique),
		rule.Field(&form.Description, rule.Required, rule.Min(3)),
		rule.Field(&form.Type, rule.In("advert", "post", "course", "movie")),
		rule.Field(&form.Date, rule.Date),
	}
}

func (f *postInput) fill(post *models.Post) {
	post.CategoryID = f.CategoryID
	post.Title = f.Title
	post.Slug = f.Slug
	post.Description = &f.Description
	post.Type = f.Type
	post.Image = f.Image
	post.Text = f.Text
	post.Posted = f.Posted
	post.Date = ""
	if f.Date != nil {
		post.Date = *f.Date
	}
}
