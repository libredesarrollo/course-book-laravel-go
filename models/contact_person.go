package models

import "time"

type ContactPerson struct {
	ID               int64     `json:"id"`
	Name             string    `json:"name"`
	Surname          string    `json:"surname"`
	ContactGeneralID int64     `json:"contact_general_id"`
	Choices          string    `json:"choices"`
	Other            *string   `json:"other"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`

	General *ContactGeneral `json:"general,omitzero" model:"belongs_to"`
}
