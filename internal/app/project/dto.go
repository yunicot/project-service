package project

import (
	"github.com/google/uuid"
	"github.com/yunicot/project-service/internal/domain/entity"
)

type CreateInput struct {
	Name          string
	Domain        string
	Brand         *entity.Brand
	Title         string
	Active        bool
	DefaultLocale string
	Locales       []string
}

type UpdateInput struct {
	ID            uuid.UUID
	Name          *string
	Domain        *string
	Brand         *entity.Brand
	Title         *string
	Active        *bool
	DefaultLocale *string
	Locales       []string
}
