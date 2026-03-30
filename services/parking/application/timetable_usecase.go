package application

import (
	"context"
	"fmt"

	"github.com/diegoagtz/parking/services/parking/domain"
	"github.com/google/uuid"
)

type GetTimetableUseCase struct {
	repo domain.ParkingRepository
}

func NewGetTimetableUseCase(repo domain.ParkingRepository) *GetTimetableUseCase {
	return &GetTimetableUseCase{repo: repo}
}

func (uc *GetTimetableUseCase) Execute(ctx context.Context, parkingID uuid.UUID) ([]*domain.TimetableEntry, error) {
	entries, err := uc.repo.FindTimetableByParkingID(ctx, parkingID)
	if err != nil {
		return nil, fmt.Errorf("get timetable: %w", err)
	}
	return entries, nil
}
