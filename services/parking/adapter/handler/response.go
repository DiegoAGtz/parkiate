package handler

import (
	"time"

	"github.com/diegoagtz/parking/services/parking/domain"
	"github.com/google/uuid"
)

type LocationResponse struct {
	Lat string `json:"lat"`
	Lng string `json:"lng"`
}

type ParkingResponse struct {
	ID                  uuid.UUID        `json:"id"`
	Name                string           `json:"name"`
	Address             string           `json:"address"`
	Status              string           `json:"status"`
	Location            LocationResponse `json:"location"`
	AvailableSpotsCount int              `json:"availableSpotsCount"`
	PriceFrom           string           `json:"priceFrom"`
	Rating              float64          `json:"rating"`
	Distance            *float64         `json:"distance,omitempty"`
	CreatedAt           time.Time        `json:"createdAt"`
	UpdatedAt           time.Time        `json:"updatedAt"`
}

type ParkingPinResponse struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	Lat      float64   `json:"lat"`
	Lng      float64   `json:"lng"`
	Distance *float64  `json:"distance,omitempty"`
}

type ParkingSpotResponse struct {
	ID            uuid.UUID `json:"id"`
	ParkingID     uuid.UUID `json:"parkingId"`
	SpotNumber    string    `json:"spotNumber"`
	Size          string    `json:"size"`
	IsAvailable   bool      `json:"isAvailable"`
	PricePerNight string    `json:"pricePerNight"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

type AmenityResponse struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description *string   `json:"description,omitempty"`
	Price       string    `json:"price"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type RatingResponse struct {
	ID            uuid.UUID `json:"id"`
	DriverID      uuid.UUID `json:"driverId"`
	DriverName    string    `json:"driverName"`
	ReservationID uuid.UUID `json:"reservationId"`
	Description   *string   `json:"description,omitempty"`
	Rating        int       `json:"rating"`
	CreatedAt     time.Time `json:"createdAt"`
}

type TimetableEntryResponse struct {
	WeekDay   string `json:"weekDay"`
	OpenTime  string `json:"openTime"`
	CloseTime string `json:"closeTime"`
}

type PagedResponse[T any] struct {
	Data       []T `json:"data"`
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	Total      int `json:"total"`
	TotalPages int `json:"totalPages"`
}

func toParkingResponse(p *domain.Parking) ParkingResponse {
	return ParkingResponse{
		ID:      p.ID,
		Name:    p.Name,
		Address: p.Address,
		Status:  string(p.Status),
		Location: LocationResponse{
			Lat: p.Location.Latitude.String(),
			Lng: p.Location.Longitude.String(),
		},
		AvailableSpotsCount: p.AvailableSpotsCount,
		PriceFrom:           p.PriceFrom.String(),
		Rating:              p.Rating,
		Distance:            p.Distance,
		CreatedAt:           p.CreatedAt,
		UpdatedAt:           p.UpdatedAt,
	}
}

func toParkingPinResponse(p *domain.ParkingPin) ParkingPinResponse {
	return ParkingPinResponse{
		ID:       p.ID,
		Name:     p.Name,
		Lat:      p.Lat,
		Lng:      p.Lng,
		Distance: p.Distance,
	}
}

func toSpotResponse(s *domain.ParkingSpot) ParkingSpotResponse {
	return ParkingSpotResponse{
		ID:            s.ID,
		ParkingID:     s.ParkingID,
		SpotNumber:    s.SpotNumber,
		Size:          string(s.Size),
		IsAvailable:   s.IsAvailable,
		PricePerNight: s.PricePerNight.String(),
		CreatedAt:     s.CreatedAt,
		UpdatedAt:     s.UpdatedAt,
	}
}

func toAmenityResponse(a *domain.Amenity) AmenityResponse {
	return AmenityResponse{
		ID:          a.ID,
		Name:        a.Name,
		Description: a.Description,
		Price:       a.Price.String(),
		CreatedAt:   a.CreatedAt,
		UpdatedAt:   a.UpdatedAt,
	}
}

func toRatingResponse(r *domain.Rating) RatingResponse {
	return RatingResponse{
		ID:            r.ID,
		DriverID:      r.DriverID,
		DriverName:    r.DriverName,
		ReservationID: r.ReservationID,
		Description:   r.Description,
		Rating:        r.Rating,
		CreatedAt:     r.CreatedAt,
	}
}

func toTimetableEntryResponse(t *domain.TimetableEntry) TimetableEntryResponse {
	return TimetableEntryResponse{
		WeekDay:   t.WeekDay,
		OpenTime:  t.OpenTime,
		CloseTime: t.CloseTime,
	}
}

func toPagedParkingResponse(p *domain.PagedResult[*domain.Parking]) PagedResponse[ParkingResponse] {
	data := make([]ParkingResponse, len(p.Data))
	for i, item := range p.Data {
		data[i] = toParkingResponse(item)
	}
	return PagedResponse[ParkingResponse]{Data: data, Page: p.Page, Limit: p.Limit, Total: p.Total, TotalPages: p.TotalPages}
}

func toPagedPinResponse(p *domain.PagedResult[*domain.ParkingPin]) PagedResponse[ParkingPinResponse] {
	data := make([]ParkingPinResponse, len(p.Data))
	for i, item := range p.Data {
		data[i] = toParkingPinResponse(item)
	}
	return PagedResponse[ParkingPinResponse]{Data: data, Page: p.Page, Limit: p.Limit, Total: p.Total, TotalPages: p.TotalPages}
}
