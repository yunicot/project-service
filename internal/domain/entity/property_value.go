package entity

import (
	validation "github.com/go-ozzo/ozzo-validation"
	"github.com/google/uuid"
)

type PropertyValue struct {
	ID         uuid.UUID
	PropertyID uuid.UUID
	Value      *string
}

func (pv PropertyValue) Validate() error {
	return validation.ValidateStruct(
		&pv,
		validation.Field(&pv.ID, validation.Required),
		validation.Field(&pv.PropertyID, validation.Required),
		validation.Field(&pv.Value, validation.Required),
	)
}
