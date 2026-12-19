package models

import "time"

type ContactCompany struct {
	ID               int64     `json:"id"`
	Name             string    `json:"name"`
	Identification   string    `json:"identification"`
	Email            string    `json:"email"`
	Extra            string    `json:"extra"`
	ContactGeneralID int64     `json:"contact_general_id"`
	Choices          string    `json:"choices"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`

	General *ContactGeneral `json:"general,omitzero" model:"belongs_to"`
}
