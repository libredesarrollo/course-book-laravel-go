package models

import "time"

type Todo struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Name      string    `json:"name"`
	Status    bool      `json:"status" db:",default"`
	Count     int64     `json:"count"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

func (t Todo) OwnedBy(user *User) bool {
	return user != nil && t.UserID == user.ID
}
