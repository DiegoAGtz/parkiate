package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/diegoagtz/parking/services/booking/domain"
	"github.com/google/uuid"
)

var ErrReservationNotCancellable = errors.New("only pending or confirmed reservations can be cancelled")

type CancelReservationUseCase struct {
	reservationRepo domain.ReservationRepository
}

func NewCancelReservationUseCase(reservationRepo domain.ReservationRepository) *CancelReservationUseCase {
	return &CancelReservationUseCase{reservationRepo: reservationRepo}
}

func (uc *CancelReservationUseCase) Execute(ctx context.Context, reservationID uuid.UUID, driverID uuid.UUID) error {
	reservation, err := uc.reservationRepo.FindByIDAndDriverID(ctx, reservationID, driverID)
	if err != nil {
		return fmt.Errorf("cancel reservation: find: %w", err)
	}

	if reservation.Status != domain.ReservationStatusPending && reservation.Status != domain.ReservationStatusConfirmed {
		return ErrReservationNotCancellable
	}

	if err = uc.reservationRepo.UpdateStatus(ctx, reservationID, domain.ReservationStatusCancelled); err != nil {
		return fmt.Errorf("cancel reservation: update status: %w", err)
	}
	return nil
}
