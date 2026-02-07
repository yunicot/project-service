package entity

import (
	"regexp"
	"time"

	validation "github.com/go-ozzo/ozzo-validation"
	"github.com/google/uuid"
)

type Property struct {
	ID              uuid.UUID
	ObjectType      ObjectType
	DataType        DataType
	PropertyGroupID uuid.UUID
	Title           string
	Name            string
	Required        bool

	CreatedAt time.Time
	UpdatedAt time.Time
}

func (p Property) Validate() error {
	return validation.ValidateStruct(
		&p,
		validation.Field(&p.ObjectType, validation.Required),
		validation.Field(&p.DataType, validation.Required),
		validation.Field(&p.PropertyGroupID, validation.Required),
		validation.Field(&p.Title, validation.Required, validation.Length(3, 64)),
		validation.Field(&p.Name, validation.Required, validation.Length(3, 64), validation.Match(regexp.MustCompile("^[a-z_]+$"))),
	)
}
