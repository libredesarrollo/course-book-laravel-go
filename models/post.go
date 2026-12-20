package models

import "time"

type Post struct {
	ID          int64     `json:"id"`
	CategoryID  int64     `json:"category_id"`
	Title       string    `json:"title"`
	Slug        string    `json:"slug"`
	Date        string    `json:"date" db:",default"`
	Image       *string   `json:"image"`
	Description *string   `json:"description"`
	Text        *string   `json:"text"`
	Posted      bool      `json:"posted" db:",default"`
	Type        string    `json:"type" db:",default"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Category *Category `json:"category,omitzero" model:"belongs_to"`
}
