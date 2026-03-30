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

func TestExtendReservationUseCase_Execute(t *testing.T) {
	reservationID := uuid.New()
	driverID := uuid.New()
	spotID := uuid.New()

	now := time.Now().UTC()
	originalCheckOut := now.Add(24 * time.Hour)
	newCheckOut := now.Add(48 * time.Hour)
	dailyRate, _ := types.NewMoneyFromString("24.00")

	confirmedReservation := &domain.Reservation{
		ID:            reservationID,
		DriverID:      driverID,
		ParkingSpotID: spotID,
		Status:        domain.ReservationStatusConfirmed,
		CheckIn:       now,
		CheckOut:      originalCheckOut,
	}

	tests := []struct {
		name    string
		repo    *stubReservationRepo
		spot    *stubSpotProvider
		input   ExtendReservationInput
		wantErr error
	}{
		{
			name: "success: confirmed reservation extended",
			repo: &stubReservationRepo{
				findByIDAndDriverIDFn: func(_ context.Context, _ uuid.UUID, _ uuid.UUID) (*domain.Reservation, error) {
					return confirmedReservation, nil
				},
			},
			spot:  &stubSpotProvider{getSpotPriceFn: func(_ context.Context, _ uuid.UUID) (types.Money, error) { return dailyRate, nil }},
			input: ExtendReservationInput{NewCheckOut: newCheckOut},
		},
		{
			name: "reservation not found",
			repo: &stubReservationRepo{
				findByIDAndDriverIDFn: func(_ context.Context, _ uuid.UUID, _ uuid.UUID) (*domain.Reservation, error) {
					return nil, domain.ErrNotFound
				},
			},
			spot:    &stubSpotProvider{},
			input:   ExtendReservationInput{NewCheckOut: newCheckOut},
			wantErr: domain.ErrNotFound,
		},
		{
			name: "cancelled reservation is not extendable",
			repo: &stubReservationRepo{
				findByIDAndDriverIDFn: func(_ context.Context, _ uuid.UUID, _ uuid.UUID) (*domain.Reservation, error) {
					return &domain.Reservation{Status: domain.ReservationStatusCancelled, CheckOut: originalCheckOut}, nil
				},
			},
			spot:    &stubSpotProvider{},
			input:   ExtendReservationInput{NewCheckOut: newCheckOut},
			wantErr: ErrReservationNotExtendable,
		},
		{
			name: "completed reservation is not extendable",
			repo: &stubReservationRepo{
				findByIDAndDriverIDFn: func(_ context.Context, _ uuid.UUID, _ uuid.UUID) (*domain.Reservation, error) {
					return &domain.Reservation{Status: domain.ReservationStatusCompleted, CheckOut: originalCheckOut}, nil
				},
			},
			spot:    &stubSpotProvider{},
			input:   ExtendReservationInput{NewCheckOut: newCheckOut},
			wantErr: ErrReservationNotExtendable,
		},
		{
			name: "new checkout before current checkout",
			repo: &stubReservationRepo{
				findByIDAndDriverIDFn: func(_ context.Context, _ uuid.UUID, _ uuid.UUID) (*domain.Reservation, error) {
					return confirmedReservation, nil
				},
			},
			spot:    &stubSpotProvider{},
			input:   ExtendReservationInput{NewCheckOut: originalCheckOut.Add(-time.Hour)},
			wantErr: ErrInvalidExtendDate,
		},
		{
			name: "new checkout equal to current checkout",
			repo: &stubReservationRepo{
				findByIDAndDriverIDFn: func(_ context.Context, _ uuid.UUID, _ uuid.UUID) (*domain.Reservation, error) {
					return confirmedReservation, nil
				},
			},
			spot:    &stubSpotProvider{},
			input:   ExtendReservationInput{NewCheckOut: originalCheckOut},
			wantErr: ErrInvalidExtendDate,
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
					return types.Money{}, errors.New("provider unavailable")
				},
			},
			input:   ExtendReservationInput{NewCheckOut: newCheckOut},
			wantErr: errors.New("any"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			uc := NewExtendReservationUseCase(tt.repo, tt.spot)
			res, err := uc.Execute(context.Background(), reservationID, driverID, tt.input)

			if tt.wantErr != nil {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if errors.Is(tt.wantErr, domain.ErrNotFound) ||
					errors.Is(tt.wantErr, ErrReservationNotExtendable) ||
					errors.Is(tt.wantErr, ErrInvalidExtendDate) {
					if !errors.Is(err, tt.wantErr) {
						t.Errorf("expected %v, got %v", tt.wantErr, err)
					}
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if res == nil {
				t.Fatal("expected reservation, got nil")
			}
			if !res.CheckOut.Equal(tt.input.NewCheckOut) {
				t.Errorf("expected checkout %v, got %v", tt.input.NewCheckOut, res.CheckOut)
			}
		})
	}
}
