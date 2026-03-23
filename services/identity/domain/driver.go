package domain

import (
	"time"

	"github.com/google/uuid"
)

// Driver represents a user profile specifically for drivers
type Driver struct {
	ID                   uuid.UUID
	UserID               uuid.UUID
	Name                 string
	Email                string
	Phone                *string
	NotificationsEnabled bool
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

// NewDriver creates a new driver profile linked to a user
func NewDriver(userID uuid.UUID, name, email string) *Driver {
	now := time.Now()
	return &Driver{
		ID:                   uuid.New(),
		UserID:               userID,
		Name:                 name,
		Email:                email,
		NotificationsEnabled: true,
		CreatedAt:            now,
		UpdatedAt:            now,
	}
}
