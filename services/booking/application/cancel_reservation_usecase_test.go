package application

import (
	"context"
	"errors"
	"testing"

	"github.com/diegoagtz/parking/services/booking/domain"
	"github.com/google/uuid"
)

func TestCancelReservationUseCase_Execute(t *testing.T) {
	reservationID := uuid.New()
	driverID := uuid.New()

	pendingReservation := &domain.Reservation{
		ID:       reservationID,
		DriverID: driverID,
		Status:   domain.ReservationStatusPending,
	}

	tests := []struct {
		name    string
		repo    *stubReservationRepo
		wantErr error
	}{
		{
			name: "success: pending reservation is cancelled",
			repo: &stubReservationRepo{
				findByIDAndDriverIDFn: func(_ context.Context, _ uuid.UUID, _ uuid.UUID) (*domain.Reservation, error) {
					return pendingReservation, nil
				},
			},
		},
		{
			name: "reservation not found",
			repo: &stubReservationRepo{
				findByIDAndDriverIDFn: func(_ context.Context, _ uuid.UUID, _ uuid.UUID) (*domain.Reservation, error) {
					return nil, domain.ErrNotFound
				},
			},
			wantErr: domain.ErrNotFound,
		},
		{
			name: "success: confirmed reservation is cancelled",
			repo: &stubReservationRepo{
				findByIDAndDriverIDFn: func(_ context.Context, _ uuid.UUID, _ uuid.UUID) (*domain.Reservation, error) {
					return &domain.Reservation{Status: domain.ReservationStatusConfirmed}, nil
				},
			},
		},
		{
			name: "completed reservation is not cancellable",
			repo: &stubReservationRepo{
				findByIDAndDriverIDFn: func(_ context.Context, _ uuid.UUID, _ uuid.UUID) (*domain.Reservation, error) {
					return &domain.Reservation{Status: domain.ReservationStatusCompleted}, nil
				},
			},
			wantErr: ErrReservationNotCancellable,
		},
		{
			name: "update status error is wrapped",
			repo: &stubReservationRepo{
				findByIDAndDriverIDFn: func(_ context.Context, _ uuid.UUID, _ uuid.UUID) (*domain.Reservation, error) {
					return pendingReservation, nil
				},
				updateStatusFn: func(_ context.Context, _ uuid.UUID, _ domain.ReservationStatus) error {
					return errors.New("db error")
				},
			},
			wantErr: errors.New("any wrapped error"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			uc := NewCancelReservationUseCase(tt.repo)
			err := uc.Execute(context.Background(), reservationID, driverID)

			if tt.wantErr != nil {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if errors.Is(tt.wantErr, domain.ErrNotFound) || errors.Is(tt.wantErr, ErrReservationNotCancellable) {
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

// Ensure UpdateStatus is called with the right status on success.
func TestCancelReservationUseCase_UpdatesStatusToCancelled(t *testing.T) {
	reservationID := uuid.New()
	driverID := uuid.New()

	var capturedStatus domain.ReservationStatus
	repo := &stubReservationRepo{
		findByIDAndDriverIDFn: func(_ context.Context, _ uuid.UUID, _ uuid.UUID) (*domain.Reservation, error) {
			return &domain.Reservation{ID: reservationID, DriverID: driverID, Status: domain.ReservationStatusPending}, nil
		},
		updateStatusFn: func(_ context.Context, _ uuid.UUID, status domain.ReservationStatus) error {
			capturedStatus = status
			return nil
		},
	}

	uc := NewCancelReservationUseCase(repo)
	if err := uc.Execute(context.Background(), reservationID, driverID); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if capturedStatus != domain.ReservationStatusCancelled {
		t.Errorf("expected cancelled status, got %v", capturedStatus)
	}
}

func TestCancelReservationUseCase_CancelsConfirmedReservation(t *testing.T) {
	reservationID := uuid.New()
	driverID := uuid.New()

	var capturedStatus domain.ReservationStatus
	repo := &stubReservationRepo{
		findByIDAndDriverIDFn: func(_ context.Context, _ uuid.UUID, _ uuid.UUID) (*domain.Reservation, error) {
			return &domain.Reservation{ID: reservationID, DriverID: driverID, Status: domain.ReservationStatusConfirmed}, nil
		},
		updateStatusFn: func(_ context.Context, _ uuid.UUID, status domain.ReservationStatus) error {
			capturedStatus = status
			return nil
		},
	}

	uc := NewCancelReservationUseCase(repo)
	if err := uc.Execute(context.Background(), reservationID, driverID); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if capturedStatus != domain.ReservationStatusCancelled {
		t.Errorf("expected cancelled status, got %v", capturedStatus)
	}
}
