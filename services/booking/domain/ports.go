package domain

import (
	"context"
	"time"

	"github.com/diegoagtz/parking/shared/types"
	"github.com/google/uuid"
)

// ReservationRepository defines the persistence port for Reservation entities
type ReservationRepository interface {
	Create(ctx context.Context, reservation *Reservation) error
	FindByID(ctx context.Context, id uuid.UUID) (*Reservation, error)
	FindByDriverID(ctx context.Context, driverID uuid.UUID, status string) ([]*Reservation, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status ReservationStatus) error
	CheckOverlap(ctx context.Context, spotID uuid.UUID, checkIn, checkOut time.Time) (bool, error)
}

// SpotPriceProvider is a port to fetch spot details needed for booking
type SpotPriceProvider interface {
	GetSpotPrice(ctx context.Context, spotID uuid.UUID) (types.Money, error)
	IsSpotAvailable(ctx context.Context, spotID uuid.UUID) (bool, error)
}
