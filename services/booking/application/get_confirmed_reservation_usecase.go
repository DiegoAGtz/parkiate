package application

import (
	"context"
	"fmt"

	"github.com/diegoagtz/parking/services/booking/domain"
	"github.com/google/uuid"
)

type GetConfirmedReservationUseCase struct {
	reservationRepo domain.ReservationRepository
}

func NewGetConfirmedReservationUseCase(reservationRepo domain.ReservationRepository) *GetConfirmedReservationUseCase {
	return &GetConfirmedReservationUseCase{reservationRepo: reservationRepo}
}

func (uc *GetConfirmedReservationUseCase) Execute(ctx context.Context, driverID uuid.UUID) (*domain.Reservation, error) {
	reservation, err := uc.reservationRepo.FindConfirmedByDriverID(ctx, driverID)
	if err != nil {
		return nil, fmt.Errorf("get confirmed reservation: %w", err)
	}
	return reservation, nil
}
