package entity

import (
	"regexp"

	validation "github.com/go-ozzo/ozzo-validation"
	"github.com/google/uuid"
)

type PropertyGroup struct {
	ID   uuid.UUID
	Name string
}

func (pg PropertyGroup) Validate() error {
	return validation.ValidateStruct(
		&pg,
		validation.Field(&pg.ID, validation.Required),
		validation.Field(&pg.Name, validation.Required, validation.Length(1, 32), validation.Match(regexp.MustCompile("^[a-z_]+$"))),
	)
}
