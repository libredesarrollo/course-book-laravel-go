package models

import "time"

type Category struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Slug      string    `json:"slug"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Posts      []Post `json:"posts,omitzero" model:"has_many"`
	PostsCount *int   `json:"posts_count,omitzero" model:"count"`
}
