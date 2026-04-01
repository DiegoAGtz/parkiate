package domain

import (
	"context"
	"errors"

	"github.com/google/uuid"
)

// ErrNotFound is returned when a requested resource does not exist.
var ErrNotFound = errors.New("not found")

// UserRepository defines the persistence port for User entities
type UserRepository interface {
	Create(ctx context.Context, user *User) error
	FindByExternalAuthID(ctx context.Context, externalAuthID string) (*User, error)
	FindByID(ctx context.Context, id uuid.UUID) (*User, error)
}

// DriverRepository defines the persistence port for Driver entities
type DriverRepository interface {
	Create(ctx context.Context, driver *Driver) error
	FindByExternalAuthID(ctx context.Context, externalAuthID string) (*Driver, error)
	FindByID(ctx context.Context, id uuid.UUID) (*Driver, error)
	UpdatePreferences(ctx context.Context, driverID uuid.UUID, notificationsEnabled bool) error
	UpdateProfile(ctx context.Context, driverID uuid.UUID, name *string, phone *string) (*Driver, error)
}
