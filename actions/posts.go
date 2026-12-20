package actions

import (
	"context"
	"fmt"
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
)

const postImageDisk = "post-images"

func StorePostImage(ctx context.Context, post *models.Post, image *web.Upload) error {
	if image == nil {
		return nil
	}

	name := strconv.FormatInt(date.Now(ctx).UnixNano(), 10) + "." + image.Extension()
	previous := ""
	if post.Image != nil {
		previous = *post.Image
	}

	if _, err := image.StoreAs(ctx, storage.Use(postImageDisk), "", name); err != nil {
		return fmt.Errorf("store post image: %w", err)
	}

	post.Image = &name
	if err := model.Save(ctx, post); err != nil {
		return fmt.Errorf("save post image: %w", err)
	}

	if previous != "" && previous != name {
		if err := storage.Use(postImageDisk).Delete(ctx, previous); err != nil {
			return fmt.Errorf("delete previous post image: %w", err)
		}
	}

	return nil
}

func DeletePostImage(ctx context.Context, post *models.Post) error {
	if post.Image == nil || *post.Image == "" {
		return nil
	}

	if err := storage.Use(postImageDisk).Delete(ctx, *post.Image); err != nil {
		return fmt.Errorf("delete post image: %w", err)
	}

	post.Image = nil
	if err := model.Save(ctx, post); err != nil {
		return fmt.Errorf("save post after deleting image: %w", err)
	}

	return nil
}
