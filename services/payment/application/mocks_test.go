package application

import (
	"context"

	"github.com/diegoagtz/parking/services/payment/domain"
	"github.com/google/uuid"
)

// stubPaymentMethodRepo is a configurable stub for domain.PaymentMethodRepository.
type stubPaymentMethodRepo struct {
	createFn         func(ctx context.Context, m *domain.PaymentMethod) error
	findByDriverIDFn func(ctx context.Context, driverID uuid.UUID) ([]*domain.PaymentMethod, error)
	findByIDFn       func(ctx context.Context, id uuid.UUID) (*domain.PaymentMethod, error)
	deleteFn         func(ctx context.Context, id uuid.UUID) error
}

func (s *stubPaymentMethodRepo) Create(ctx context.Context, m *domain.PaymentMethod) error {
	if s.createFn != nil {
		return s.createFn(ctx, m)
	}
	return nil
}
func (s *stubPaymentMethodRepo) FindByDriverID(ctx context.Context, driverID uuid.UUID) ([]*domain.PaymentMethod, error) {
	if s.findByDriverIDFn != nil {
		return s.findByDriverIDFn(ctx, driverID)
	}
	return nil, nil
}
func (s *stubPaymentMethodRepo) FindByID(ctx context.Context, id uuid.UUID) (*domain.PaymentMethod, error) {
	if s.findByIDFn != nil {
		return s.findByIDFn(ctx, id)
	}
	return nil, ErrPaymentMethodNotFound
}
func (s *stubPaymentMethodRepo) Delete(ctx context.Context, id uuid.UUID) error {
	if s.deleteFn != nil {
		return s.deleteFn(ctx, id)
	}
	return nil
}

// stubPaymentRepo is a configurable stub for domain.PaymentRepository.
type stubPaymentRepo struct {
	createFn func(ctx context.Context, p *domain.Payment) error
}

func (s *stubPaymentRepo) Create(ctx context.Context, p *domain.Payment) error {
	if s.createFn != nil {
		return s.createFn(ctx, p)
	}
	return nil
}

// stubReservationVerifier is a configurable stub for domain.ReservationVerifier.
type stubReservationVerifier struct {
	verifyFn func(ctx context.Context, reservationID uuid.UUID, driverID uuid.UUID) error
}

func (s *stubReservationVerifier) VerifyOwnership(ctx context.Context, reservationID uuid.UUID, driverID uuid.UUID) error {
	if s.verifyFn != nil {
		return s.verifyFn(ctx, reservationID, driverID)
	}
	return nil
}
