package feature_test

import (
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestBlogIndexDefersPostsAndSharesCategories(t *testing.T) {
	client := tests.New(t)
	post := client.Create(factories.Post, func(p *models.Post) {
		p.Title = "Blog post"
		p.Slug = "blog-post"
		p.Type = "post"
	})
	client.Create(factories.Post, func(p *models.Post) {
		p.Title = "Other post"
		p.Slug = "other-post"
		p.Type = "course"
	})

	page := client.Get("/blog").
		AssertOK().
		AssertInertia("blog/Index").
		AssertDeferred("posts").
		AssertProp("filters.sortColumn", "id").
		AssertProp("filters.sortDirection", "desc")

	page.LoadDeferredProps().
		AssertProp("posts.total", 2).
		AssertProp("posts.data.0.title", "Other post")

	client.Get("/blog?search=blog").
		LoadDeferredProps().
		AssertProp("posts.total", 1).
		AssertProp("posts.data.0.title", post.Title)

	client.Get("/blog?type=course").
		LoadDeferredProps().
		AssertProp("posts.total", 1).
		AssertProp("posts.data.0.title", "Other post")
}

func TestBlogShowFindsPostBySlug(t *testing.T) {
	client := tests.New(t)
	post := client.Create(factories.Post, func(p *models.Post) {
		p.Title = "Hello blog"
		p.Slug = "hello-blog"
		p.Type = "post"
	})

	client.Get("/blog/hello-blog").
		AssertOK().
		AssertInertia("blog/Show").
		AssertProp("post.id", post.ID).
		AssertProp("post.title", "Hello blog")

	client.Get("/blog/missing-post").AssertNotFound()
}

func TestBlogInfiniteScrollPage(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Post, func(p *models.Post) {
		p.Title = "Infinite post"
		p.Slug = "infinite-post"
	})

	client.Get("/blog/infinite-scroll/posts").
		AssertOK().
		AssertInertia("blog/infinitescroll/Index").
		AssertProp("posts.data.0.title", "Infinite post")
}
