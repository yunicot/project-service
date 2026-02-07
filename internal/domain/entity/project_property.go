package entity

import "github.com/google/uuid"

type ProjectProperty struct {
	PropertyValue

	ProjectID uuid.UUID
	Locale    *string
}
