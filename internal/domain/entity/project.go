package entity

import (
	"time"

	"github.com/google/uuid"
)

type Project struct {
	ID            uuid.UUID
	Name          string
	Domain        string
	Brand         *Brand
	Title         string
	Active        bool
	DefaultLocale string
	Locales       []string

	PropertyIDs    []uuid.UUID
	IntegrationIDs []uuid.UUID

	CreatedAt time.Time
	UpdatedAt time.Time
}
