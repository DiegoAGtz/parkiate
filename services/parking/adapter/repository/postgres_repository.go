package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/diegoagtz/parking/services/parking/domain"
	"github.com/diegoagtz/parking/services/shared/adapter/storage/postgres/db"
	"github.com/diegoagtz/parking/shared/types"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type PostgresParkingRepository struct {
	queries *db.Queries
}

func NewPostgresParkingRepository(queries *db.Queries) *PostgresParkingRepository {
	return &PostgresParkingRepository{queries: queries}
}

func (r *PostgresParkingRepository) List(ctx context.Context, params domain.ListParams) (*domain.PagedResult[*domain.Parking], error) {
	if params.Lat != nil && params.Lng != nil {
		radiusKm := params.RadiusKm
		if radiusKm <= 0 {
			radiusKm = 5.0
		}
		limit := params.Limit
		if limit <= 0 {
			limit = 20
		}
		rows, err := r.queries.ListParkingsNearby(ctx, db.ListParkingsNearbyParams{
			Lat:      *params.Lat,
			Lng:      *params.Lng,
			RadiusKm: radiusKm,
			Query:    params.Query,
			Lim:      int32(limit),
			Off:      int32((params.Page - 1) * limit),
		})
		if err != nil {
			return nil, err
		}
		total, err := r.queries.CountParkingsNearby(ctx, db.CountParkingsNearbyParams{
			Lat:      *params.Lat,
			Lng:      *params.Lng,
			RadiusKm: radiusKm,
			Query:    params.Query,
		})
		if err != nil {
			return nil, err
		}
		data := make([]*domain.Parking, len(rows))
		for i, row := range rows {
			data[i] = mapNearbyRowToDomain(row)
		}
		return pagedResult(data, params.Page, limit, int(total)), nil
	}

	limit := params.Limit
	if limit <= 0 {
		limit = 20
	}
	page := params.Page
	if page <= 0 {
		page = 1
	}
	rows, err := r.queries.ListParkings(ctx, db.ListParkingsParams{
		Query: params.Query,
		Lim:   int32(limit),
		Off:   int32((page - 1) * limit),
	})
	if err != nil {
		return nil, err
	}
	total, err := r.queries.CountParkings(ctx, params.Query)
	if err != nil {
		return nil, err
	}
	data := make([]*domain.Parking, len(rows))
	for i, row := range rows {
		data[i] = mapListRowToDomain(row)
	}
	return pagedResult(data, page, limit, int(total)), nil
}

func (r *PostgresParkingRepository) ListPins(ctx context.Context, params domain.ListParams) (*domain.PagedResult[*domain.ParkingPin], error) {
	if params.Lat != nil && params.Lng != nil {
		radiusKm := params.RadiusKm
		if radiusKm <= 0 {
			radiusKm = 5.0
		}
		limit := params.Limit
		if limit <= 0 {
			limit = 200
		}
		rows, err := r.queries.ListParkingPinsNearby(ctx, db.ListParkingPinsNearbyParams{
			Lat:      *params.Lat,
			Lng:      *params.Lng,
			RadiusKm: radiusKm,
			Query:    params.Query,
			Lim:      int32(limit),
			Off:      int32((params.Page - 1) * limit),
		})
		if err != nil {
			return nil, err
		}
		total, err := r.queries.CountParkingsNearby(ctx, db.CountParkingsNearbyParams{
			Lat:      *params.Lat,
			Lng:      *params.Lng,
			RadiusKm: radiusKm,
			Query:    params.Query,
		})
		if err != nil {
			return nil, err
		}
		data := make([]*domain.ParkingPin, len(rows))
		for i, row := range rows {
			dist := row.DistanceKm
			data[i] = &domain.ParkingPin{
				ID:       types.PgToUUID(row.ID),
				Name:     row.Name,
				Lat:      row.Latitude.InexactFloat64(),
				Lng:      row.Longitude.InexactFloat64(),
				Distance: &dist,
			}
		}
		return pagedResult(data, params.Page, limit, int(total)), nil
	}

	limit := params.Limit
	if limit <= 0 {
		limit = 200
	}
	page := params.Page
	if page <= 0 {
		page = 1
	}
	rows, err := r.queries.ListParkingPins(ctx, db.ListParkingPinsParams{
		Query: params.Query,
		Lim:   int32(limit),
		Off:   int32((page - 1) * limit),
	})
	if err != nil {
		return nil, err
	}
	total, err := r.queries.CountParkings(ctx, params.Query)
	if err != nil {
		return nil, err
	}
	data := make([]*domain.ParkingPin, len(rows))
	for i, row := range rows {
		data[i] = &domain.ParkingPin{
			ID:   types.PgToUUID(row.ID),
			Name: row.Name,
			Lat:  row.Latitude.InexactFloat64(),
			Lng:  row.Longitude.InexactFloat64(),
		}
	}
	return pagedResult(data, page, limit, int(total)), nil
}

func (r *PostgresParkingRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Parking, error) {
	row, err := r.queries.GetParkingByID(ctx, types.UUIDToPg(id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}

	return mapGetByIDRowToDomain(row), nil
}

func (r *PostgresParkingRepository) FindSpotByID(ctx context.Context, id uuid.UUID) (*domain.ParkingSpot, error) {
	row, err := r.queries.GetSpotByID(ctx, types.UUIDToPg(id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}

	return &domain.ParkingSpot{
		ID:            types.PgToUUID(row.ID),
		ParkingID:     types.PgToUUID(row.ParkingID),
		SpotNumber:    row.SpotNumber,
		Size:          domain.SpotSize(row.Size),
		IsAvailable:   row.IsAvailable,
		PricePerNight: types.NewMoney(row.PricePerNight),
		CreatedAt:     row.CreatedAt.Time,
		UpdatedAt:     row.UpdatedAt.Time,
	}, nil
}

func (r *PostgresParkingRepository) FindSpotsByParkingID(ctx context.Context, parkingID uuid.UUID, availableOnly bool, size string) ([]*domain.ParkingSpot, error) {
	rows, err := r.queries.GetSpotsByParkingID(ctx, db.GetSpotsByParkingIDParams{
		ParkingID:     types.UUIDToPg(parkingID),
		AvailableOnly: availableOnly,
		SizeFilter:    size,
	})
	if err != nil {
		return nil, err
	}

	result := make([]*domain.ParkingSpot, len(rows))
	for i, row := range rows {
		result[i] = &domain.ParkingSpot{
			ID:            types.PgToUUID(row.ID),
			ParkingID:     types.PgToUUID(row.ParkingID),
			SpotNumber:    row.SpotNumber,
			Size:          domain.SpotSize(row.Size),
			IsAvailable:   row.IsAvailable,
			PricePerNight: types.NewMoney(row.PricePerNight),
			CreatedAt:     row.CreatedAt.Time,
			UpdatedAt:     row.UpdatedAt.Time,
		}
	}
	return result, nil
}

func (r *PostgresParkingRepository) FindAmenitiesByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*domain.Amenity, error) {
	rows, err := r.queries.GetAmenitiesByParkingID(ctx, types.UUIDToPg(parkingID))
	if err != nil {
		return nil, err
	}

	result := make([]*domain.Amenity, len(rows))
	for i, row := range rows {
		var desc *string
		if row.Description.Valid {
			d := row.Description.String
			desc = &d
		}
		result[i] = &domain.Amenity{
			ID:          types.PgToUUID(row.ID),
			Name:        row.Name,
			Description: desc,
			Price:       types.NewMoney(row.Price),
			CreatedAt:   row.CreatedAt.Time,
			UpdatedAt:   row.UpdatedAt.Time,
		}
	}
	return result, nil
}

func (r *PostgresParkingRepository) FindTimetableByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*domain.TimetableEntry, error) {
	rows, err := r.queries.GetTimetableByParkingID(ctx, types.UUIDToPg(parkingID))
	if err != nil {
		return nil, err
	}

	result := make([]*domain.TimetableEntry, len(rows))
	for i, row := range rows {
		result[i] = &domain.TimetableEntry{
			WeekDay:   row.WeekDay,
			OpenTime:  formatPgTime(row.OpenTime),
			CloseTime: formatPgTime(row.CloseTime),
		}
	}
	return result, nil
}

func (r *PostgresParkingRepository) FindRatingsByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*domain.Rating, error) {
	rows, err := r.queries.GetRatingsByParkingID(ctx, types.UUIDToPg(parkingID))
	if err != nil {
		return nil, err
	}

	result := make([]*domain.Rating, len(rows))
	for i, row := range rows {
		var desc *string
		if row.Description.Valid {
			d := row.Description.String
			desc = &d
		}

		result[i] = &domain.Rating{
			ID:            types.PgToUUID(row.ID),
			DriverID:      types.PgToUUID(row.DriverID),
			DriverName:    row.DriverName,
			ReservationID: types.PgToUUID(row.ReservationID),
			Description:   desc,
			Rating:        int(row.Rating),
			CreatedAt:     row.CreatedAt.Time,
		}
	}
	return result, nil
}

func (r *PostgresParkingRepository) FindRatingByReservationAndDriver(ctx context.Context, reservationID uuid.UUID, driverID uuid.UUID) (*domain.Rating, error) {
	row, err := r.queries.GetRatingByReservationIDAndDriverID(ctx, db.GetRatingByReservationIDAndDriverIDParams{
		ReservationID: types.UUIDToPg(reservationID),
		DriverID:      types.UUIDToPg(driverID),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}

	var desc *string
	if row.Description.Valid {
		d := row.Description.String
		desc = &d
	}

	return &domain.Rating{
		ID:            types.PgToUUID(row.ID),
		DriverID:      types.PgToUUID(row.DriverID),
		ReservationID: types.PgToUUID(row.ReservationID),
		Description:   desc,
		Rating:        int(row.Rating),
		DriverName:    row.DriverName,
		CreatedAt:     row.CreatedAt.Time,
	}, nil
}

func (r *PostgresParkingRepository) CreateRating(ctx context.Context, rating *domain.Rating) error {
	desc := pgtype.Text{Valid: false}
	if rating.Description != nil {
		desc = pgtype.Text{String: *rating.Description, Valid: true}
	}

	_, err := r.queries.CreateRating(ctx, db.CreateRatingParams{
		DriverID:      types.UUIDToPg(rating.DriverID),
		ReservationID: types.UUIDToPg(rating.ReservationID),
		Description:   desc,
		Rating:        int32(rating.Rating),
	})
	return err
}

func pagedResult[T any](data []T, page, limit, total int) *domain.PagedResult[T] {
	totalPages := total / limit
	if total%limit != 0 {
		totalPages++
	}
	return &domain.PagedResult[T]{
		Data:       data,
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	}
}

// Helpers
func mapListRowToDomain(row db.ListParkingsRow) *domain.Parking {
	return &domain.Parking{
		ID:                  types.PgToUUID(row.ID),
		Name:                row.Name,
		Address:             row.Address,
		Status:              domain.ParkingStatus(row.Status),
		Location:            types.NewLatLng(row.Latitude, row.Longitude),
		AvailableSpotsCount: int(row.AvailableSpotsCount),
		PriceFrom:           types.NewMoney(row.PriceFrom),
		Rating:              row.AverageRating,
		CreatedAt:           row.CreatedAt.Time,
		UpdatedAt:           row.UpdatedAt.Time,
	}
}

func mapNearbyRowToDomain(row db.ListParkingsNearbyRow) *domain.Parking {
	dist := row.DistanceKm
	return &domain.Parking{
		ID:                  types.PgToUUID(row.ID),
		Name:                row.Name,
		Address:             row.Address,
		Status:              domain.ParkingStatus(row.Status),
		Location:            types.NewLatLng(row.Latitude, row.Longitude),
		AvailableSpotsCount: int(row.AvailableSpotsCount),
		PriceFrom:           types.NewMoney(row.PriceFrom),
		Rating:              row.AverageRating,
		Distance:            &dist,
		CreatedAt:           row.CreatedAt.Time,
		UpdatedAt:           row.UpdatedAt.Time,
	}
}

func mapGetByIDRowToDomain(row db.GetParkingByIDRow) *domain.Parking {
	return &domain.Parking{
		ID:                  types.PgToUUID(row.ID),
		Name:                row.Name,
		Address:             row.Address,
		Status:              domain.ParkingStatus(row.Status),
		Location:            types.NewLatLng(row.Latitude, row.Longitude),
		AvailableSpotsCount: int(row.AvailableSpotsCount),
		PriceFrom:           types.NewMoney(row.PriceFrom),
		Rating:              row.AverageRating,
		CreatedAt:           row.CreatedAt.Time,
		UpdatedAt:           row.UpdatedAt.Time,
	}
}

func formatPgTime(t pgtype.Time) string {
	totalSeconds := t.Microseconds / 1_000_000
	hours := totalSeconds / 3600
	minutes := (totalSeconds % 3600) / 60
	return fmt.Sprintf("%02d:%02d", hours, minutes)
}
