package application

import (
	"context"
	"errors"
	"testing"

	"github.com/diegoagtz/parking/services/payment/domain"
	"github.com/google/uuid"
)

func TestCreatePaymentMethodUseCase_Execute(t *testing.T) {
	driverID := uuid.New()

	validInput := CreatePaymentMethodInput{
		Type:      "card",
		Token:     "tok_visa_4242",
		IsDefault: true,
	}

	tests := []struct {
		name        string
		repo        *stubPaymentMethodRepo
		wantErr     bool
		wantSuccess bool
	}{
		{
			name:        "success: method created with correct fields",
			repo:        &stubPaymentMethodRepo{},
			wantSuccess: true,
		},
		{
			name: "repo error propagated",
			repo: &stubPaymentMethodRepo{
				createFn: func(_ context.Context, _ *domain.PaymentMethod) error {
					return errors.New("db error")
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			uc := NewCreatePaymentMethodUseCase(tt.repo)
			method, err := uc.Execute(context.Background(), driverID, validInput)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tt.wantSuccess {
				if method == nil {
					t.Fatal("expected payment method, got nil")
				}
				if method.DriverID != driverID {
					t.Errorf("expected driverID %v, got %v", driverID, method.DriverID)
				}
				if method.Type != domain.PaymentMethodType("card") {
					t.Errorf("expected type card, got %v", method.Type)
				}
				if method.ProviderToken != "tok_visa_4242" {
					t.Errorf("expected token tok_visa_4242, got %v", method.ProviderToken)
				}
				if !method.IsDefault {
					t.Error("expected isDefault true")
				}
			}
		})
	}
}
