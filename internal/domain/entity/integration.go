package entity

import "github.com/google/uuid"

type Integration struct {
	ID          uuid.UUID
	ProjectID   uuid.UUID
	Provider    Provider
	Title       string
	Active      bool
	PropertyIDs []uuid.UUID
}
