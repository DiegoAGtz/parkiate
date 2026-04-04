package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/diegoagtz/parking/services/parking/domain"
	shared_adapter "github.com/diegoagtz/parking/shared/adapter"
	"github.com/google/uuid"
)

var (
	ErrRatingAlreadySubmitted = errors.New("rating already submitted for this reservation")
	ErrRatingInvalidRange     = errors.New("rating must be between 1 and 5")
)

type CreateRatingInput struct {
	Description *string `json:"description"`
	Rating      int     `json:"rating" binding:"required,min=1,max=5"`
}

type ListRatingsUseCase struct {
	repo domain.ParkingRepository
}

func NewListRatingsUseCase(repo domain.ParkingRepository) *ListRatingsUseCase {
	return &ListRatingsUseCase{repo: repo}
}

func (uc *ListRatingsUseCase) Execute(ctx context.Context, parkingID uuid.UUID) ([]*domain.Rating, error) {
	ratings, err := uc.repo.FindRatingsByParkingID(ctx, parkingID)
	if err != nil {
		return nil, fmt.Errorf("list ratings: %w", err)
	}
	return ratings, nil
}

type GetRatingUseCase struct {
	repo domain.ParkingRepository
}

func NewGetRatingUseCase(repo domain.ParkingRepository) *GetRatingUseCase {
	return &GetRatingUseCase{repo: repo}
}

func (uc *GetRatingUseCase) Execute(ctx context.Context, reservationID uuid.UUID, driverID uuid.UUID) (*domain.Rating, error) {
	rating, err := uc.repo.FindRatingByReservationAndDriver(ctx, reservationID, driverID)
	if err != nil {
		return nil, fmt.Errorf("get rating: %w", err)
	}
	return rating, nil
}

type CreateRatingUseCase struct {
	repo                domain.ParkingRepository
	reservationVerifier domain.ReservationVerifier
}

func NewCreateRatingUseCase(repo domain.ParkingRepository, reservationVerifier domain.ReservationVerifier) *CreateRatingUseCase {
	return &CreateRatingUseCase{repo: repo, reservationVerifier: reservationVerifier}
}

func (uc *CreateRatingUseCase) Execute(ctx context.Context, reservationID uuid.UUID, driverID uuid.UUID, input CreateRatingInput) (*domain.Rating, error) {
	if err := uc.reservationVerifier.VerifyOwnership(ctx, reservationID, driverID); err != nil {
		return nil, shared_adapter.ErrReservationNotOwned
	}

	if input.Rating < 1 || input.Rating > 5 {
		return nil, ErrRatingInvalidRange
	}

	existing, err := uc.repo.FindRatingByReservationAndDriver(ctx, reservationID, driverID)
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return nil, fmt.Errorf("create rating: check existing: %w", err)
	}
	if existing != nil {
		return nil, ErrRatingAlreadySubmitted
	}

	rating := &domain.Rating{
		ID:            uuid.New(),
		DriverID:      driverID,
		ReservationID: reservationID,
		Description:   input.Description,
		Rating:        input.Rating,
	}

	if err := uc.repo.CreateRating(ctx, rating); err != nil {
		return nil, fmt.Errorf("create rating: %w", err)
	}

	return rating, nil
}
