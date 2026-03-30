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
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	Lat      float64   `json:"lat"`
	Lng      float64   `json:"lng"`
	Distance *float64  `json:"distance"` // km, only set when queried by location
}

// Parking represents a physical facility
type Parking struct {
	ID        uuid.UUID     `json:"id"`
	Name      string        `json:"name"`
	Address   string        `json:"address"`
	Status    ParkingStatus `json:"status"`
	Location  types.LatLng  `json:"location"`
	CreatedAt time.Time     `json:"createdAt"`
	UpdatedAt time.Time     `json:"updatedAt"`

	// Aggregated fields
	AvailableSpotsCount int        `json:"availableSpotsCount"`
	PriceFrom           types.Money `json:"priceFrom"`
	Rating              float64    `json:"rating"`
	Distance            *float64   `json:"distance"` // km, only set when queried by location
}
