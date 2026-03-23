package domain

import (
	"time"

	"github.com/diegoagtz/parking/shared/types"
	"github.com/google/uuid"
)

type ReservationStatus string

const (
	ReservationStatusPending   ReservationStatus = "pending"
	ReservationStatusConfirmed ReservationStatus = "confirmed"
	ReservationStatusCompleted ReservationStatus = "completed"
	ReservationStatusCancelled ReservationStatus = "cancelled"
)

// Reservation represents the legal and technical contract for a parking spot
type Reservation struct {
	ID            uuid.UUID
	DriverID      uuid.UUID
	PlateID       uuid.UUID
	ParkingSpotID uuid.UUID
	Status        ReservationStatus
	TotalPrice    types.Money
	CheckIn       time.Time
	CheckOut      time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// CalculateDuration returns the duration of the reservation
func (r *Reservation) CalculateDuration() time.Duration {
	return r.CheckOut.Sub(r.CheckIn)
}
