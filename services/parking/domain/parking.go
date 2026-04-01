package domain

import (
	"time"

	"github.com/diegoagtz/parking/shared/types"
	"github.com/google/uuid"
)

type ParkingStatus string

const (
	ParkingStatusOpen   ParkingStatus = "open"
	ParkingStatusClosed ParkingStatus = "closed"
)

// ParkingPin is a lightweight struct for map marker data
type ParkingPin struct {
	ID       uuid.UUID
	Name     string
	Lat      float64
	Lng      float64
	Distance *float64 // km, only set when queried by location
}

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
	Distance            *float64 // km, only set when queried by location
}
