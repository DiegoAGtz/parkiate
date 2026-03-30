package domain

import (
	"time"

	"github.com/google/uuid"
)

// Rating represents a driver's review of a parking after a completed reservation
type Rating struct {
	ID            uuid.UUID
	UserID        uuid.UUID
	UserName      string
	ReservationID uuid.UUID
	Description   *string
	Rating        int
	CreatedAt     time.Time
}
