package domain

import (
	"time"

	"github.com/diegoagtz/parking/shared/types"
	"github.com/google/uuid"
)

// Amenity represents a feature or service available at a facility or spot
type Amenity struct {
	ID          uuid.UUID
	Name        string
	Description *string
	Price       types.Money
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
