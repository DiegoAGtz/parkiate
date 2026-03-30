package application

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/diegoagtz/parking/services/booking/domain"
	"github.com/diegoagtz/parking/shared/types"
	"github.com/google/uuid"
)

var (
	ErrSpotNotAvailable = errors.New("parking spot is not available for this period")
	ErrInvalidDates     = errors.New("invalid reservation dates")
)

type CreateReservationInput struct {
	DriverID      uuid.UUID `json:"-"`
	ParkingSpotID uuid.UUID `json:"parking_spot_id" binding:"required"`
	PlateID       uuid.UUID `json:"plate_id" binding:"required"`
	CheckIn       time.Time `json:"check_in" binding:"required"`
	CheckOut      time.Time `json:"check_out" binding:"required"`
}

type CreateReservationUseCase struct {
	reservationRepo domain.ReservationRepository
	spotProvider    domain.SpotPriceProvider
}

func NewCreateReservationUseCase(
	reservationRepo domain.ReservationRepository,
	spotProvider domain.SpotPriceProvider,
) *CreateReservationUseCase {
	return &CreateReservationUseCase{
		reservationRepo: reservationRepo,
		spotProvider:    spotProvider,
	}
}

func (uc *CreateReservationUseCase) Execute(ctx context.Context, input CreateReservationInput) (*domain.Reservation, error) {
	if input.CheckOut.Before(input.CheckIn) || input.CheckOut.Equal(input.CheckIn) {
		return nil, ErrInvalidDates
	}

	// 1. Fetch spot price
	spotPrice, err := uc.spotProvider.GetSpotPrice(ctx, input.ParkingSpotID)
	if err != nil {
		return nil, fmt.Errorf("create reservation: get spot price: %w", err)
	}

	// 2. Check for overlapping reservations
	overlap, err := uc.reservationRepo.CheckOverlap(ctx, input.ParkingSpotID, input.CheckIn, input.CheckOut)
	if err != nil {
		return nil, fmt.Errorf("create reservation: check overlap: %w", err)
	}
	if overlap {
		return nil, ErrSpotNotAvailable
	}

	// 3. Calculate total price
	totalPrice := uc.CalculatePrice(spotPrice, input.CheckIn, input.CheckOut)

	// 4. Create reservation
	reservation := &domain.Reservation{
		ID:            uuid.New(),
		DriverID:      input.DriverID,
		PlateID:       input.PlateID,
		ParkingSpotID: input.ParkingSpotID,
		Status:        domain.ReservationStatusConfirmed, // Simplified: skip pending for now
		TotalPrice:    totalPrice,
		CheckIn:       input.CheckIn,
		CheckOut:      input.CheckOut,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	if err := uc.reservationRepo.Create(ctx, reservation); err != nil {
		return nil, fmt.Errorf("create reservation: %w", err)
	}

	return reservation, nil
}

// CalculatePrice calculates the total price based on the spot's daily rate
// Simple rule: total_price = (duration_in_hours / 24) * daily_rate
func (uc *CreateReservationUseCase) CalculatePrice(dailyRate types.Money, checkIn, checkOut time.Time) types.Money {
	return calculatePrice(dailyRate, checkIn, checkOut)
}
