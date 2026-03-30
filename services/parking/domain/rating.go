package domain

import (
	"time"

	"github.com/google/uuid"
)

// Rating represents a driver's review of a parking after a completed reservation
type Rating struct {
	ID            uuid.UUID `json:"id"`
	UserID        uuid.UUID `json:"userId"`
	UserName      string    `json:"userName"`
	ReservationID uuid.UUID `json:"reservationId"`
	Description   *string   `json:"description"`
	Rating        int       `json:"rating"`
	CreatedAt     time.Time `json:"createdAt"`
}
