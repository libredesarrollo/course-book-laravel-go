package models

import "time"

type ContactDetail struct {
	ID               int64     `json:"id"`
	Extra            string    `json:"extra"`
	ContactGeneralID int64     `json:"contact_general_id"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`

	General *ContactGeneral `json:"general,omitzero" model:"belongs_to"`
}
