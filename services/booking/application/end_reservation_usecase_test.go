package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/diegoagtz/parking/services/booking/domain"
	"github.com/diegoagtz/parking/shared/types"
	"github.com/google/uuid"
)

func TestEndReservationUseCase_Execute(t *testing.T) {
	reservationID := uuid.New()
	driverID := uuid.New()
	spotID := uuid.New()

	now := time.Now().UTC()
	dailyRate, _ := types.NewMoneyFromString("24.00")

	confirmedReservation := &domain.Reservation{
		ID:            reservationID,
		DriverID:      driverID,
		ParkingSpotID: spotID,
		Status:        domain.ReservationStatusConfirmed,
		CheckIn:       now.Add(-2 * time.Hour),
		CheckOut:      now.Add(22 * time.Hour),
	}

	tests := []struct {
		name        string
		repo        *stubReservationRepo
		spot        *stubSpotProvider
		wantErr     error
		wantSuccess bool
	}{
		{
			name: "success: confirmed reservation ended",
			repo: &stubReservationRepo{
				findByIDAndDriverIDFn: func(_ context.Context, _ uuid.UUID, _ uuid.UUID) (*domain.Reservation, error) {
					return confirmedReservation, nil
				},
			},
			spot:        &stubSpotProvider{getSpotPriceFn: func(_ context.Context, _ uuid.UUID) (types.Money, error) { return dailyRate, nil }},
			wantSuccess: true,
		},
		{
			name: "reservation not found",
			repo: &stubReservationRepo{
				findByIDAndDriverIDFn: func(_ context.Context, _ uuid.UUID, _ uuid.UUID) (*domain.Reservation, error) {
					return nil, domain.ErrNotFound
				},
			},
			spot:    &stubSpotProvider{},
			wantErr: domain.ErrNotFound,
		},
		{
			name: "pending reservation cannot be ended",
			repo: &stubReservationRepo{
				findByIDAndDriverIDFn: func(_ context.Context, _ uuid.UUID, _ uuid.UUID) (*domain.Reservation, error) {
					return &domain.Reservation{Status: domain.ReservationStatusPending}, nil
				},
			},
			spot:    &stubSpotProvider{},
			wantErr: ErrReservationNotConfirmed,
		},
		{
			name: "cancelled reservation cannot be ended",
			repo: &stubReservationRepo{
				findByIDAndDriverIDFn: func(_ context.Context, _ uuid.UUID, _ uuid.UUID) (*domain.Reservation, error) {
					return &domain.Reservation{Status: domain.ReservationStatusCancelled}, nil
				},
			},
			spot:    &stubSpotProvider{},
			wantErr: ErrReservationNotConfirmed,
		},
		{
			name: "spot provider error propagated",
			repo: &stubReservationRepo{
				findByIDAndDriverIDFn: func(_ context.Context, _ uuid.UUID, _ uuid.UUID) (*domain.Reservation, error) {
					return confirmedReservation, nil
				},
			},
			spot: &stubSpotProvider{
				getSpotPriceFn: func(_ context.Context, _ uuid.UUID) (types.Money, error) {
					return types.Money{}, errors.New("provider down")
				},
			},
			wantErr: errors.New("any"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			uc := NewEndReservationUseCase(tt.repo, tt.spot)
			out, err := uc.Execute(context.Background(), reservationID, driverID)

			if tt.wantErr != nil {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if errors.Is(tt.wantErr, domain.ErrNotFound) || errors.Is(tt.wantErr, ErrReservationNotConfirmed) {
					if !errors.Is(err, tt.wantErr) {
						t.Errorf("expected %v, got %v", tt.wantErr, err)
					}
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tt.wantSuccess {
				if out == nil {
					t.Fatal("expected output, got nil")
				}
				if out.Status != domain.ReservationStatusCompleted {
					t.Errorf("expected completed status, got %v", out.Status)
				}
			}
		})
	}
}
