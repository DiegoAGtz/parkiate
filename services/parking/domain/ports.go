package domain

import (
	"context"
	"errors"

	"github.com/google/uuid"
)

// ErrNotFound is returned when a requested resource does not exist.
var ErrNotFound = errors.New("not found")

type ParkingRepository interface {
	List(ctx context.Context, params ListParams) (*PagedResult[*Parking], error)
	ListPins(ctx context.Context, params ListParams) (*PagedResult[*ParkingPin], error)
	FindByID(ctx context.Context, id uuid.UUID) (*Parking, error)
	FindSpotByID(ctx context.Context, id uuid.UUID) (*ParkingSpot, error)
	FindSpotsByParkingID(ctx context.Context, parkingID uuid.UUID, availableOnly bool, size string) ([]*ParkingSpot, error)
	FindAmenitiesByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*Amenity, error)
	FindTimetableByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*TimetableEntry, error)
	FindRatingsByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*Rating, error)
	FindRatingByReservationAndUser(ctx context.Context, reservationID uuid.UUID, userID uuid.UUID) (*Rating, error)
	CreateRating(ctx context.Context, rating *Rating) error
}

// ReservationVerifier verifies reservation ownership for authorization checks
type ReservationVerifier interface {
	VerifyOwnership(ctx context.Context, reservationID uuid.UUID, driverID uuid.UUID) error
}

type ListParams struct {
	Lat      *float64
	Lng      *float64
	RadiusKm float64
	Query    string
	Page     int
	Limit    int
}

type PagedResult[T any] struct {
	Data       []T `json:"data"`
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}
