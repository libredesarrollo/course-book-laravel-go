package models

import "time"

type ShoppingCart struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	PostID    int64     `json:"post_id"`
	Count     int       `json:"count"`
	Control   int64     `json:"control"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Post *Post `json:"post,omitzero" model:"belongs_to"`
	User *User `json:"user,omitzero" model:"belongs_to"`
}
