package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/diegoagtz/parking/services/booking/domain"
	"github.com/diegoagtz/parking/shared/types"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

func TestCalculatePrice(t *testing.T) {
	uc := NewCreateReservationUseCase(nil, nil)

	dailyRate, _ := types.NewMoneyFromString("24.00")

	tests := []struct {
		name     string
		checkIn  time.Time
		checkOut time.Time
		expected string
	}{
		{
			name:     "24 hours",
			checkIn:  time.Date(2023, 1, 1, 10, 0, 0, 0, time.UTC),
			checkOut: time.Date(2023, 1, 2, 10, 0, 0, 0, time.UTC),
			expected: "24.00",
		},
		{
			name:     "12 hours",
			checkIn:  time.Date(2023, 1, 1, 10, 0, 0, 0, time.UTC),
			checkOut: time.Date(2023, 1, 1, 22, 0, 0, 0, time.UTC),
			expected: "12.00",
		},
		{
			name:     "48 hours",
			checkIn:  time.Date(2023, 1, 1, 10, 0, 0, 0, time.UTC),
			checkOut: time.Date(2023, 1, 3, 10, 0, 0, 0, time.UTC),
			expected: "48.00",
		},
		{
			name:     "1.5 days",
			checkIn:  time.Date(2023, 1, 1, 10, 0, 0, 0, time.UTC),
			checkOut: time.Date(2023, 1, 2, 22, 0, 0, 0, time.UTC),
			expected: "36.00",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := uc.CalculatePrice(dailyRate, tt.checkIn, tt.checkOut)
			expected, _ := decimal.NewFromString(tt.expected)
			if !result.Equal(expected) {
				t.Errorf("expected %s, got %s", tt.expected, result.String())
			}
		})
	}
}

func TestCreateReservationUseCase_Execute(t *testing.T) {
	now := time.Now().UTC()
	checkIn := now.Add(time.Hour)
	checkOut := now.Add(25 * time.Hour)
	spotID := uuid.New()
	driverID := uuid.New()
	plateID := uuid.New()

	dailyRate, _ := types.NewMoneyFromString("24.00")

	baseInput := CreateReservationInput{
		DriverID:      driverID,
		ParkingSpotID: spotID,
		PlateID:       plateID,
		CheckIn:       checkIn,
		CheckOut:      checkOut,
	}

	tests := []struct {
		name        string
		input       CreateReservationInput
		repo        *stubReservationRepo
		spot        *stubSpotProvider
		wantErr     error
		wantSuccess bool
	}{
		{
			name:  "success",
			input: baseInput,
			repo: &stubReservationRepo{
				checkOverlapFn: func(_ context.Context, _ uuid.UUID, _, _ time.Time) (bool, error) { return false, nil },
			},
			spot:        &stubSpotProvider{getSpotPriceFn: func(_ context.Context, _ uuid.UUID) (types.Money, error) { return dailyRate, nil }},
			wantSuccess: true,
		},
		{
			name:    "invalid dates: checkOut before checkIn",
			input:   CreateReservationInput{DriverID: driverID, ParkingSpotID: spotID, PlateID: plateID, CheckIn: checkOut, CheckOut: checkIn},
			repo:    &stubReservationRepo{},
			spot:    &stubSpotProvider{},
			wantErr: ErrInvalidDates,
		},
		{
			name:    "invalid dates: same checkIn and checkOut",
			input:   CreateReservationInput{DriverID: driverID, ParkingSpotID: spotID, PlateID: plateID, CheckIn: checkIn, CheckOut: checkIn},
			repo:    &stubReservationRepo{},
			spot:    &stubSpotProvider{},
			wantErr: ErrInvalidDates,
		},
		{
			name:  "spot not available",
			input: baseInput,
			repo: &stubReservationRepo{
				checkOverlapFn: func(_ context.Context, _ uuid.UUID, _, _ time.Time) (bool, error) { return true, nil },
			},
			spot:    &stubSpotProvider{getSpotPriceFn: func(_ context.Context, _ uuid.UUID) (types.Money, error) { return dailyRate, nil }},
			wantErr: ErrSpotNotAvailable,
		},
		{
			name:  "spot provider error",
			input: baseInput,
			repo:  &stubReservationRepo{},
			spot: &stubSpotProvider{
				getSpotPriceFn: func(_ context.Context, _ uuid.UUID) (types.Money, error) {
					return types.Money{}, errors.New("provider down")
				},
			},
			wantErr: errors.New("any wrapped error"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			uc := NewCreateReservationUseCase(tt.repo, tt.spot)
			res, err := uc.Execute(context.Background(), tt.input)

			if tt.wantErr != nil {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if tt.wantErr == ErrInvalidDates || tt.wantErr == ErrSpotNotAvailable {
					if !errors.Is(err, tt.wantErr) {
						t.Errorf("expected %v, got %v", tt.wantErr, err)
					}
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !tt.wantSuccess {
				return
			}
			if res == nil {
				t.Fatal("expected reservation, got nil")
			}
			if res.DriverID != driverID {
				t.Errorf("expected driverID %v, got %v", driverID, res.DriverID)
			}
			if res.Status != domain.ReservationStatusConfirmed {
				t.Errorf("expected status confirmed, got %v", res.Status)
			}
		})
	}
}
