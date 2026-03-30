package application

import (
	"context"
	"fmt"

	"github.com/diegoagtz/parking/services/booking/domain"
	"github.com/google/uuid"
)

type ListReservationsUseCase struct {
	reservationRepo domain.ReservationRepository
}

func NewListReservationsUseCase(reservationRepo domain.ReservationRepository) *ListReservationsUseCase {
	return &ListReservationsUseCase{reservationRepo: reservationRepo}
}

func (uc *ListReservationsUseCase) Execute(ctx context.Context, driverID uuid.UUID, status string) ([]*domain.Reservation, error) {
	reservations, err := uc.reservationRepo.FindByDriverID(ctx, driverID, status)
	if err != nil {
		return nil, fmt.Errorf("list reservations: %w", err)
	}
	return reservations, nil
}
