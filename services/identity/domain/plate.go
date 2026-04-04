package domain

import (
	"context"
	"errors"

	"github.com/google/uuid"
)

// ErrDuplicatePlate is returned when a plate number already exists for a driver.
var ErrDuplicatePlate = errors.New("duplicate plate number")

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
