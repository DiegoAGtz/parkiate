package domain

import (
	"time"

	"github.com/diegoagtz/parking/shared/types"
	"github.com/google/uuid"
)

// Amenity represents a feature or service available at a facility or spot
type Amenity struct {
	ID          uuid.UUID   `json:"id"`
	Name        string      `json:"name"`
	Description *string     `json:"description"`
	Price       types.Money `json:"price"`
	CreatedAt   time.Time   `json:"createdAt"`
	UpdatedAt   time.Time   `json:"updatedAt"`
}
