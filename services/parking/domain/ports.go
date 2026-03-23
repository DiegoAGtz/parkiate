package domain

import (
	"context"

	"github.com/google/uuid"
)

type ParkingRepository interface {
	FindNearby(ctx context.Context, params FindNearbyParams) ([]*Parking, error)
	Search(ctx context.Context, params SearchParams) ([]*Parking, error)
	Autocomplete(ctx context.Context, query string) ([]*Parking, error)
	FindByID(ctx context.Context, id uuid.UUID) (*Parking, error)
	FindSpotByID(ctx context.Context, id uuid.UUID) (*ParkingSpot, error)
	FindSpotsByParkingID(ctx context.Context, parkingID uuid.UUID, availableOnly bool, size string) ([]*ParkingSpot, error)
	FindAmenitiesByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*Amenity, error)
}

type FindNearbyParams struct {
	Lat      float64
	Lng      float64
	RadiusKm float64
	Limit    int
}

type SearchParams struct {
	Query string
	Limit int
	Page  int
}
