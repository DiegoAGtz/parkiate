package repository

import (
	"context"
	"errors"

	booking_domain "github.com/diegoagtz/parking/services/booking/domain"
	"github.com/google/uuid"
)

var ErrReservationNotOwned = errors.New("reservation does not belong to this driver")

// ReservationVerifier implements parking domain.ReservationVerifier by delegating to booking repository
type ReservationVerifier struct {
	reservationRepo booking_domain.ReservationRepository
}

func NewReservationVerifier(reservationRepo booking_domain.ReservationRepository) *ReservationVerifier {
	return &ReservationVerifier{reservationRepo: reservationRepo}
}

func (v *ReservationVerifier) VerifyOwnership(ctx context.Context, reservationID uuid.UUID, driverID uuid.UUID) error {
	_, err := v.reservationRepo.FindByIDAndDriverID(ctx, reservationID, driverID)
	if err != nil {
		return ErrReservationNotOwned
	}
	return nil
}
