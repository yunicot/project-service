package entity

import "github.com/google/uuid"

type IntegrationValue struct {
	PropertyValue

	IntegrationID uuid.UUID
}
