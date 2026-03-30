package application

import (
	"context"
	"errors"
	"testing"

	"github.com/diegoagtz/parking/services/booking/domain"
	"github.com/google/uuid"
)

func TestGetConfirmedReservationUseCase_Execute(t *testing.T) {
	driverID := uuid.New()

	tests := []struct {
		name        string
		repo        *stubReservationRepo
		wantErr     error
		wantSuccess bool
	}{
		{
			name: "success: returns confirmed reservation",
			repo: &stubReservationRepo{
				findConfirmedByDriverIDFn: func(_ context.Context, _ uuid.UUID) (*domain.Reservation, error) {
					return &domain.Reservation{DriverID: driverID, Status: domain.ReservationStatusConfirmed}, nil
				},
			},
			wantSuccess: true,
		},
		{
			name:    "not found propagated through wrapping",
			repo:    &stubReservationRepo{},
			wantErr: domain.ErrNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			uc := NewGetConfirmedReservationUseCase(tt.repo)
			res, err := uc.Execute(context.Background(), driverID)

			if tt.wantErr != nil {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if !errors.Is(err, tt.wantErr) {
					t.Errorf("expected %v, got %v", tt.wantErr, err)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tt.wantSuccess {
				if res == nil {
					t.Fatal("expected reservation, got nil")
				}
				if res.Status != domain.ReservationStatusConfirmed {
					t.Errorf("expected confirmed status, got %v", res.Status)
				}
			}
		})
	}
}
