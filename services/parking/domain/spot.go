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
	ID            uuid.UUID
	ParkingID     uuid.UUID
	SpotNumber    string
	Size          SpotSize
	IsAvailable   bool
	PricePerNight types.Money
	CreatedAt     time.Time
	UpdatedAt     time.Time
}
