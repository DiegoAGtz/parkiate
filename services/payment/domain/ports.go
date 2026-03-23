package domain

import (
	"context"

	"github.com/google/uuid"
)

// PaymentRepository defines the persistence port for PaymentMethod entities
type PaymentRepository interface {
	Create(ctx context.Context, method *PaymentMethod) error
	FindByDriverID(ctx context.Context, driverID uuid.UUID) ([]*PaymentMethod, error)
	Delete(ctx context.Context, id uuid.UUID) error
}
