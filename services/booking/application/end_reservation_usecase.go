package application

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/diegoagtz/parking/services/booking/domain"
	"github.com/google/uuid"
)

var ErrReservationNotConfirmed = errors.New("only confirmed reservations can be ended")

type EndReservationOutput struct {
	ID         uuid.UUID                `json:"id"`
	Status     domain.ReservationStatus `json:"status"`
	CheckOut   time.Time                `json:"checkOut"`
	TotalPrice string                   `json:"totalPrice"`
}

type EndReservationUseCase struct {
	reservationRepo domain.ReservationRepository
	spotProvider    domain.SpotPriceProvider
}

func NewEndReservationUseCase(
	reservationRepo domain.ReservationRepository,
	spotProvider domain.SpotPriceProvider,
) *EndReservationUseCase {
	return &EndReservationUseCase{
		reservationRepo: reservationRepo,
		spotProvider:    spotProvider,
	}
}

func (uc *EndReservationUseCase) Execute(ctx context.Context, reservationID uuid.UUID, driverID uuid.UUID) (*EndReservationOutput, error) {
	reservation, err := uc.reservationRepo.FindByIDAndDriverID(ctx, reservationID, driverID)
	if err != nil {
		return nil, fmt.Errorf("end reservation: find: %w", err)
	}

	if reservation.Status != domain.ReservationStatusConfirmed {
		return nil, ErrReservationNotConfirmed
	}

	now := time.Now().UTC()

	spotPrice, err := uc.spotProvider.GetSpotPrice(ctx, reservation.ParkingSpotID)
	if err != nil {
		return nil, fmt.Errorf("end reservation: get spot price: %w", err)
	}

	// Recalculate price based on actual checkout time
	actualPrice := calculatePrice(spotPrice, reservation.CheckIn, now)

	if err := uc.reservationRepo.UpdateCheckOutAndPrice(ctx, reservationID, now, actualPrice); err != nil {
		return nil, fmt.Errorf("end reservation: update checkout: %w", err)
	}

	if err := uc.reservationRepo.UpdateStatus(ctx, reservationID, domain.ReservationStatusCompleted); err != nil {
		return nil, fmt.Errorf("end reservation: update status: %w", err)
	}

	return &EndReservationOutput{
		ID:         reservationID,
		Status:     domain.ReservationStatusCompleted,
		CheckOut:   now,
		TotalPrice: actualPrice.StringFixed(2),
	}, nil
}
