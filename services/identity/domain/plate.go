package domain

import (
	"context"

	"github.com/google/uuid"
)

// Plate represents a driver's vehicle license plate
type Plate struct {
	ID          uuid.UUID
	DriverID    uuid.UUID
	PlateNumber string
	IsDefault   bool
}

// PlateRepository defines the persistence port for Plate entities
type PlateRepository interface {
	Create(ctx context.Context, plate *Plate) error
	FindByDriverID(ctx context.Context, driverID uuid.UUID) ([]*Plate, error)
	Delete(ctx context.Context, driverID uuid.UUID, plateNumber string) error
}

// Update DriverRepository to include preferences
type DriverRepositoryWithPreferences interface {
	DriverRepository
	UpdatePreferences(ctx context.Context, driverID uuid.UUID, notificationsEnabled bool) error
}
