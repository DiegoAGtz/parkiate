package handler

import (
	"time"

	"github.com/diegoagtz/parking/services/booking/application"
	booking_domain "github.com/diegoagtz/parking/services/booking/domain"
	"github.com/google/uuid"
)

type ReservationResponse struct {
	ID            uuid.UUID `json:"id"`
	DriverID      uuid.UUID `json:"driverId"`
	PlateID       uuid.UUID `json:"plateId"`
	ParkingSpotID uuid.UUID `json:"parkingSpotId"`
	Status        string    `json:"status"`
	TotalPrice    string    `json:"totalPrice"`
	CheckIn       time.Time `json:"checkIn"`
	CheckOut      time.Time `json:"checkOut"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

type EndReservationResponse struct {
	ID         uuid.UUID `json:"id"`
	Status     string    `json:"status"`
	CheckOut   time.Time `json:"checkOut"`
	TotalPrice string    `json:"totalPrice"`
}

func toReservationResponse(r *booking_domain.Reservation) ReservationResponse {
	return ReservationResponse{
		ID:            r.ID,
		DriverID:      r.DriverID,
		PlateID:       r.PlateID,
		ParkingSpotID: r.ParkingSpotID,
		Status:        string(r.Status),
		TotalPrice:    r.TotalPrice.String(),
		CheckIn:       r.CheckIn,
		CheckOut:      r.CheckOut,
		CreatedAt:     r.CreatedAt,
		UpdatedAt:     r.UpdatedAt,
	}
}

func toEndReservationResponse(o *application.EndReservationOutput) EndReservationResponse {
	return EndReservationResponse{
		ID:         o.ID,
		Status:     string(o.Status),
		CheckOut:   o.CheckOut,
		TotalPrice: o.TotalPrice,
	}
}
