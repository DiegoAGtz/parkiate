package application

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/diegoagtz/parking/services/booking/domain"
	"github.com/diegoagtz/parking/shared/types"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

var (
	ErrReservationNotExtendable = errors.New("only pending or confirmed reservations can be extended")
	ErrInvalidExtendDate        = errors.New("new check-out must be after current check-out")
)

type ExtendReservationInput struct {
	NewCheckOut time.Time `json:"newCheckOut" binding:"required"`
}

type ExtendReservationUseCase struct {
	reservationRepo domain.ReservationRepository
	spotProvider    domain.SpotPriceProvider
}

func NewExtendReservationUseCase(
	reservationRepo domain.ReservationRepository,
	spotProvider domain.SpotPriceProvider,
) *ExtendReservationUseCase {
	return &ExtendReservationUseCase{
		reservationRepo: reservationRepo,
		spotProvider:    spotProvider,
	}
}

func (uc *ExtendReservationUseCase) Execute(ctx context.Context, reservationID uuid.UUID, driverID uuid.UUID, input ExtendReservationInput) (*domain.Reservation, error) {
	reservation, err := uc.reservationRepo.FindByIDAndDriverID(ctx, reservationID, driverID)
	if err != nil {
		return nil, fmt.Errorf("extend reservation: find: %w", err)
	}

	if reservation.Status != domain.ReservationStatusPending && reservation.Status != domain.ReservationStatusConfirmed {
		return nil, ErrReservationNotExtendable
	}

	if !input.NewCheckOut.After(reservation.CheckOut) {
		return nil, ErrInvalidExtendDate
	}

	spotPrice, err := uc.spotProvider.GetSpotPrice(ctx, reservation.ParkingSpotID)
	if err != nil {
		return nil, fmt.Errorf("extend reservation: get spot price: %w", err)
	}

	newPrice := calculatePrice(spotPrice, reservation.CheckIn, input.NewCheckOut)

	if err := uc.reservationRepo.UpdateCheckOutAndPrice(ctx, reservationID, input.NewCheckOut, newPrice); err != nil {
		return nil, fmt.Errorf("extend reservation: update: %w", err)
	}

	reservation.CheckOut = input.NewCheckOut
	reservation.TotalPrice = newPrice
	return reservation, nil
}

// calculatePrice computes total price: (duration_hours / 24) * daily_rate
func calculatePrice(dailyRate types.Money, checkIn, checkOut time.Time) types.Money {
	duration := checkOut.Sub(checkIn)
	hours := decimal.NewFromFloat(duration.Hours())
	dailyFactor := hours.Div(decimal.NewFromInt(24))
	total := dailyRate.Mul(dailyFactor).Round(2)
	return types.NewMoney(total)
}
