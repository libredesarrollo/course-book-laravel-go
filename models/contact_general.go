package models

import "time"

type ContactGeneral struct {
	ID        int64     `json:"id"`
	Subject   string    `json:"subject"`
	Message   string    `json:"message"`
	Type      string    `json:"type"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Person  *ContactPerson  `json:"person,omitzero" model:"has_one"`
	Company *ContactCompany `json:"company,omitzero" model:"has_one"`
	Detail  *ContactDetail  `json:"detail,omitzero" model:"has_one"`
}
