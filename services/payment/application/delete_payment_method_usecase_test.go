package application

import (
	"context"
	"errors"
	"testing"

	"github.com/diegoagtz/parking/services/payment/domain"
	"github.com/google/uuid"
)

func TestDeletePaymentMethodUseCase_Execute(t *testing.T) {
	driverID := uuid.New()
	methodID := uuid.New()
	otherDriverID := uuid.New()

	ownedDefaultMethod := &domain.PaymentMethod{
		ID:        methodID,
		DriverID:  driverID,
		IsDefault: true,
	}
	ownedNonDefaultMethod := &domain.PaymentMethod{
		ID:        methodID,
		DriverID:  driverID,
		IsDefault: false,
	}

	tests := []struct {
		name    string
		repo    *stubPaymentMethodRepo
		wantErr error
	}{
		{
			name: "success: delete non-default method",
			repo: &stubPaymentMethodRepo{
				findByIDFn: func(_ context.Context, _ uuid.UUID) (*domain.PaymentMethod, error) {
					return ownedNonDefaultMethod, nil
				},
			},
		},
		{
			name: "success: delete default method when it is the only one",
			repo: &stubPaymentMethodRepo{
				findByIDFn: func(_ context.Context, _ uuid.UUID) (*domain.PaymentMethod, error) {
					return ownedDefaultMethod, nil
				},
				findByDriverIDFn: func(_ context.Context, _ uuid.UUID) ([]*domain.PaymentMethod, error) {
					return []*domain.PaymentMethod{ownedDefaultMethod}, nil
				},
			},
		},
		{
			name: "not found: method does not exist",
			repo: &stubPaymentMethodRepo{
				findByIDFn: func(_ context.Context, _ uuid.UUID) (*domain.PaymentMethod, error) {
					return nil, errors.New("no rows")
				},
			},
			wantErr: errors.New("any wrapped error"),
		},
		{
			name: "not found: method belongs to different driver",
			repo: &stubPaymentMethodRepo{
				findByIDFn: func(_ context.Context, _ uuid.UUID) (*domain.PaymentMethod, error) {
					return &domain.PaymentMethod{ID: methodID, DriverID: otherDriverID, IsDefault: false}, nil
				},
			},
			wantErr: ErrPaymentMethodNotFound,
		},
		{
			name: "conflict: cannot delete default when others exist",
			repo: &stubPaymentMethodRepo{
				findByIDFn: func(_ context.Context, _ uuid.UUID) (*domain.PaymentMethod, error) {
					return ownedDefaultMethod, nil
				},
				findByDriverIDFn: func(_ context.Context, _ uuid.UUID) ([]*domain.PaymentMethod, error) {
					other := &domain.PaymentMethod{ID: uuid.New(), DriverID: driverID, IsDefault: false}
					return []*domain.PaymentMethod{ownedDefaultMethod, other}, nil
				},
			},
			wantErr: ErrCannotDeleteDefaultMethod,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			uc := NewDeletePaymentMethodUseCase(tt.repo)
			err := uc.Execute(context.Background(), driverID, methodID)

			if tt.wantErr != nil {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if errors.Is(tt.wantErr, ErrPaymentMethodNotFound) || errors.Is(tt.wantErr, ErrCannotDeleteDefaultMethod) {
					if !errors.Is(err, tt.wantErr) {
						t.Errorf("expected %v, got %v", tt.wantErr, err)
					}
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}
