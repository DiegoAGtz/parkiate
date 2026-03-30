package application

import (
	"context"
	"errors"
	"testing"

	"github.com/diegoagtz/parking/services/identity/domain"
	"github.com/google/uuid"
)

func TestCreateVehicleUseCase_Execute(t *testing.T) {
	driverID := uuid.New()

	tests := []struct {
		name      string
		input     CreateVehicleInput
		repo      *stubPlateRepo
		wantErr   error
		wantPlate string
	}{
		{
			name:      "success with normalization: trims and uppercases",
			input:     CreateVehicleInput{Plate: "  abc-123 ", IsDefault: true},
			repo:      &stubPlateRepo{},
			wantPlate: "ABC-123",
		},
		{
			name:  "unique constraint returns ErrPlateAlreadyRegistered",
			input: CreateVehicleInput{Plate: "ABC-123"},
			repo: &stubPlateRepo{
				createFn: func(_ context.Context, _ *domain.Plate) error {
					return errors.New("unique constraint violation")
				},
			},
			wantErr: ErrPlateAlreadyRegistered,
		},
		{
			name:  "generic repo error propagated",
			input: CreateVehicleInput{Plate: "ABC-123"},
			repo: &stubPlateRepo{
				createFn: func(_ context.Context, _ *domain.Plate) error {
					return errors.New("db connection lost")
				},
			},
			wantErr: errors.New("any"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			uc := NewCreateVehicleUseCase(tt.repo)
			plate, err := uc.Execute(context.Background(), driverID, tt.input)

			if tt.wantErr != nil {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if errors.Is(tt.wantErr, ErrPlateAlreadyRegistered) {
					if !errors.Is(err, ErrPlateAlreadyRegistered) {
						t.Errorf("expected ErrPlateAlreadyRegistered, got %v", err)
					}
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if plate == nil {
				t.Fatal("expected plate, got nil")
			}
			if plate.PlateNumber != tt.wantPlate {
				t.Errorf("expected plate number %q, got %q", tt.wantPlate, plate.PlateNumber)
			}
			if plate.DriverID != driverID {
				t.Errorf("expected driverID %v, got %v", driverID, plate.DriverID)
			}
		})
	}
}
