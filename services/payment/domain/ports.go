package domain

import (
	"context"
	"errors"

	"github.com/google/uuid"
)

// ErrNotFound is returned when a requested resource does not exist.
var ErrNotFound = errors.New("not found")

// PaymentMethodRepository defines the persistence port for PaymentMethod entities
type PaymentMethodRepository interface {
	Create(ctx context.Context, method *PaymentMethod) error
	FindByDriverID(ctx context.Context, driverID uuid.UUID) ([]*PaymentMethod, error)
	FindByID(ctx context.Context, id uuid.UUID) (*PaymentMethod, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

// PaymentRepository defines the persistence port for Payment transactions
type PaymentRepository interface {
	Create(ctx context.Context, payment *Payment) error
}

// ReservationVerifier verifies reservation ownership for payment authorization
type ReservationVerifier interface {
	VerifyOwnership(ctx context.Context, reservationID uuid.UUID, driverID uuid.UUID) error
}
