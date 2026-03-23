package domain

import (
	"context"

	"github.com/google/uuid"
)

// UserRepository defines the persistence port for User entities
type UserRepository interface {
	Create(ctx context.Context, user *User) error
	FindByEmail(ctx context.Context, email string) (*User, error)
	FindByID(ctx context.Context, id uuid.UUID) (*User, error)
}

// DriverRepository defines the persistence port for Driver entities
type DriverRepository interface {
	Create(ctx context.Context, driver *Driver) error
	FindByUserID(ctx context.Context, userID uuid.UUID) (*Driver, error)
	FindByID(ctx context.Context, id uuid.UUID) (*Driver, error)
}
