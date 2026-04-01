package domain

import (
	"time"

	"github.com/google/uuid"
)

// User represents a staff member or manager identity
type User struct {
	ID             uuid.UUID
	Name           string
	Email          string
	ExternalAuthID string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// NewUser creates a new user entity
func NewUser(name, email, externalAuthID string) *User {
	now := time.Now()
	return &User{
		ID:             uuid.New(),
		Name:           name,
		Email:          email,
		ExternalAuthID: externalAuthID,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
}
