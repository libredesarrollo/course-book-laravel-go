package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

var postImageMoment = time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)

func TestPostImageCanBeUploadedWhileCreatingPost(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("post-images"))
	admin := client.Create(factories.User, factories.AsAdmin)
	category := client.Create(factories.Category)
	client.TravelTo(postImageMoment)

	client.ActingAs(&admin).Upload("/posts", url.Values{
		"category_id": {fmt.Sprint(category.ID)},
		"title":       {"Post with image"},
		"slug":        {"post-with-image"},
		"description": {"A description."},
	}, webtest.FakeImage("image", "cover.png", 8, 8)).
		AssertRedirectToRoute("posts.show", "post", 1)

	filename := fmt.Sprintf("%d.png", postImageMoment.UnixNano())
	client.Disk("post-images").AssertExists(filename)
	client.ActingAs(&admin).Get("/posts/1").AssertProp("post.image", filename)
}

func TestPostImageCanBeUploadedThroughItsOwnRoute(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("post-images"))
	admin := client.Create(factories.User, factories.AsAdmin)
	post := client.Create(factories.Post, func(p *models.Post) {
		image := "old.png"
		p.Image = &image
	})

	if err := storage.Use("post-images").Put(client.Context(), "old.png", []byte("old image")); err != nil {
		t.Fatalf("seeding old image: %v", err)
	}

	client.TravelTo(postImageMoment)
	client.ActingAs(&admin).Upload(fmt.Sprintf("/posts/%d/image", post.ID), nil,
		webtest.FakeImage("image", "new.png", 8, 8)).
		AssertRedirectToRoute("posts.edit", "post", post.ID)

	filename := fmt.Sprintf("%d.png", postImageMoment.UnixNano())
	client.Disk("post-images").AssertExists(filename).AssertMissing("old.png")
	client.ActingAs(&admin).Get(fmt.Sprintf("/posts/%d/edit", post.ID)).AssertProp("post.image", filename)
}

func TestPostImageUploadOnlyAcceptsImages(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("post-images"))
	admin := client.Create(factories.User, factories.AsAdmin)
	post := client.Create(factories.Post)

	client.ActingAs(&admin).From(fmt.Sprintf("/posts/%d/edit", post.ID)).
		Upload(fmt.Sprintf("/posts/%d/image", post.ID), nil, webtest.FakeFile("image", "notes.txt", 20)).
		AssertRedirectBackWithErrors("image")

	client.Disk("post-images").AssertMissing(fmt.Sprintf("%d.png", postImageMoment.UnixNano()))
}

func TestPostImageCanBeDeleted(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("post-images"))
	admin := client.Create(factories.User, factories.AsAdmin)
	post := client.Create(factories.Post, func(p *models.Post) {
		image := "cover.png"
		p.Image = &image
	})

	if err := storage.Use("post-images").Put(client.Context(), "cover.png", []byte("cover")); err != nil {
		t.Fatalf("seeding image: %v", err)
	}

	client.ActingAs(&admin).Delete(fmt.Sprintf("/posts/%d/image", post.ID)).
		AssertRedirectToRoute("posts.edit", "post", post.ID)

	client.Disk("post-images").AssertMissing("cover.png")

	updated, err := model.Find[models.Post](client.Context(), post.ID)
	if err != nil {
		t.Fatalf("finding post: %v", err)
	}
	if updated.Image != nil {
		t.Fatalf("expected post image to be cleared, got %q", *updated.Image)
	}
}
