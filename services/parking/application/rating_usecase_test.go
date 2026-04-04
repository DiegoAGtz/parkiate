package application

import (
	"context"
	"errors"
	"testing"

	"github.com/diegoagtz/parking/services/parking/domain"
	shared_adapter "github.com/diegoagtz/parking/shared/adapter"
	"github.com/google/uuid"
)

func TestCreateRatingUseCase_Execute(t *testing.T) {
	reservationID := uuid.New()
	driverID := uuid.New()
	desc := "Great spot!"

	validInput := CreateRatingInput{
		Description: &desc,
		Rating:      4,
	}

	tests := []struct {
		name        string
		input       CreateRatingInput
		repo        *stubParkingRepo
		verifier    *stubReservationVerifier
		wantErr     error
		wantSuccess bool
	}{
		{
			name:        "success: rating created",
			input:       validInput,
			repo:        &stubParkingRepo{},
			verifier:    &stubReservationVerifier{},
			wantSuccess: true,
		},
		{
			name:  "reservation not owned by driver",
			input: validInput,
			repo:  &stubParkingRepo{},
			verifier: &stubReservationVerifier{
				verifyOwnershipFn: func(_ context.Context, _ uuid.UUID, _ uuid.UUID) error {
					return errors.New("not owned")
				},
			},
			wantErr: shared_adapter.ErrReservationNotOwned,
		},
		{
			name:     "invalid rating: 0",
			input:    CreateRatingInput{Rating: 0},
			repo:     &stubParkingRepo{},
			verifier: &stubReservationVerifier{},
			wantErr:  ErrRatingInvalidRange,
		},
		{
			name:     "invalid rating: 6",
			input:    CreateRatingInput{Rating: 6},
			repo:     &stubParkingRepo{},
			verifier: &stubReservationVerifier{},
			wantErr:  ErrRatingInvalidRange,
		},
		{
			name:  "already submitted",
			input: validInput,
			repo: &stubParkingRepo{
				findRatingByReservationAndDriverFn: func(_ context.Context, _ uuid.UUID, _ uuid.UUID) (*domain.Rating, error) {
					return &domain.Rating{}, nil
				},
			},
			verifier: &stubReservationVerifier{},
			wantErr:  ErrRatingAlreadySubmitted,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			uc := NewCreateRatingUseCase(tt.repo, tt.verifier)
			rating, err := uc.Execute(context.Background(), reservationID, driverID, tt.input)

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
				if rating == nil {
					t.Fatal("expected rating, got nil")
				}
				if rating.DriverID != driverID {
					t.Errorf("expected driverID %v, got %v", driverID, rating.DriverID)
				}
				if rating.ReservationID != reservationID {
					t.Errorf("expected reservationID %v, got %v", reservationID, rating.ReservationID)
				}
				if rating.Rating != validInput.Rating {
					t.Errorf("expected rating %d, got %d", validInput.Rating, rating.Rating)
				}
			}
		})
	}
}
