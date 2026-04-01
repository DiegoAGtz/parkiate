package domain

import (
	"time"

	"github.com/google/uuid"
)

// Driver represents a customer who searches for and books parking
type Driver struct {
	ID                   uuid.UUID
	ExternalAuthID       string
	Name                 string
	Email                string
	Phone                *string
	NotificationsEnabled bool
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

// NewDriver creates a new driver profile linked to an external auth identity
func NewDriver(externalAuthID, name, email string) *Driver {
	now := time.Now()
	return &Driver{
		ID:                   uuid.New(),
		ExternalAuthID:       externalAuthID,
		Name:                 name,
		Email:                email,
		NotificationsEnabled: true,
		CreatedAt:            now,
		UpdatedAt:            now,
	}
}
