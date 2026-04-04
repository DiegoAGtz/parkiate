package application

import (
	"context"
	"errors"
	"testing"

	"github.com/diegoagtz/parking/services/payment/domain"
	shared_adapter "github.com/diegoagtz/parking/shared/adapter"
	"github.com/google/uuid"
)

func TestChargePaymentUseCase_Execute(t *testing.T) {
	driverID := uuid.New()
	reservationID := uuid.New()

	validInput := ChargePaymentInput{
		ReservationID: reservationID,
		Amount:        "50.00",
		Currency:      "MXN",
		Method:        "card",
	}

	tests := []struct {
		name        string
		verifier    *stubReservationVerifier
		repo        *stubPaymentRepo
		wantErr     error
		wantSuccess bool
	}{
		{
			name:        "success: payment created",
			verifier:    &stubReservationVerifier{},
			repo:        &stubPaymentRepo{},
			wantSuccess: true,
		},
		{
			name: "reservation not owned by driver",
			verifier: &stubReservationVerifier{
				verifyFn: func(_ context.Context, _ uuid.UUID, _ uuid.UUID) error {
					return errors.New("not owned")
				},
			},
			repo:    &stubPaymentRepo{},
			wantErr: shared_adapter.ErrReservationNotOwned,
		},
		{
			name:     "repository error propagated",
			verifier: &stubReservationVerifier{},
			repo: &stubPaymentRepo{
				createFn: func(_ context.Context, _ *domain.Payment) error {
					return errors.New("db error")
				},
			},
			wantErr: errors.New("any"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			uc := NewChargePaymentUseCase(tt.repo, tt.verifier)
			payment, err := uc.Execute(context.Background(), driverID, validInput)

			if tt.wantErr != nil {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if errors.Is(tt.wantErr, shared_adapter.ErrReservationNotOwned) {
					if !errors.Is(err, shared_adapter.ErrReservationNotOwned) {
						t.Errorf("expected shared_adapter.ErrReservationNotOwned, got %v", err)
					}
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tt.wantSuccess {
				if payment == nil {
					t.Fatal("expected payment, got nil")
				}
				if payment.DriverID != driverID {
					t.Errorf("expected driverID %v, got %v", driverID, payment.DriverID)
				}
				if payment.ReservationID != reservationID {
					t.Errorf("expected reservationID %v, got %v", reservationID, payment.ReservationID)
				}
				if payment.Status != domain.PaymentStatusSucceeded {
					t.Errorf("expected succeeded status, got %v", payment.Status)
				}
			}
		})
	}
}
