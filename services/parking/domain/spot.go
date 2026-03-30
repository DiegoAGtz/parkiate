package domain

import (
	"time"

	"github.com/diegoagtz/parking/shared/types"
	"github.com/google/uuid"
)

type SpotSize string

const (
	SpotSizeCompact   SpotSize = "compact"
	SpotSizeStandard  SpotSize = "standard"
	SpotSizeOversized SpotSize = "oversized"
)

// ParkingSpot represents a single, uniquely identified physical space
type ParkingSpot struct {
	ID            uuid.UUID   `json:"id"`
	ParkingID     uuid.UUID   `json:"parkingId"`
	SpotNumber    string      `json:"spotNumber"`
	Size          SpotSize    `json:"size"`
	IsAvailable   bool        `json:"isAvailable"`
	PricePerNight types.Money `json:"pricePerNight"`
	CreatedAt     time.Time   `json:"createdAt"`
	UpdatedAt     time.Time   `json:"updatedAt"`
}
