package domain

import (
	"time"

	"github.com/diegoagtz/parking/shared/types"
	"github.com/google/uuid"
)

type ParkingStatus string

const (
	ParkingStatusActive           ParkingStatus = "active"
	ParkingStatusInactive         ParkingStatus = "inactive"
	ParkingStatusUnderMaintenance ParkingStatus = "under_maintenance"
)

// Parking represents a physical facility
type Parking struct {
	ID        uuid.UUID
	Name      string
	Address   string
	Status    ParkingStatus
	Location  types.LatLng
	CreatedAt time.Time
	UpdatedAt time.Time

	// Aggregated fields
	AvailableSpotsCount int
	PriceFrom           types.Money
	Rating              float64
}
