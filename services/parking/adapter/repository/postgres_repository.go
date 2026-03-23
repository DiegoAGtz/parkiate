package repository

import (
	"context"

	"github.com/diegoagtz/parking/services/parking/domain"
	"github.com/diegoagtz/parking/services/shared/adapter/storage/postgres/db"
	"github.com/diegoagtz/parking/shared/types"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type PostgresParkingRepository struct {
	queries *db.Queries
}

func NewPostgresParkingRepository(queries *db.Queries) *PostgresParkingRepository {
	return &PostgresParkingRepository{queries: queries}
}

func (r *PostgresParkingRepository) FindNearby(ctx context.Context, params domain.FindNearbyParams) ([]*domain.Parking, error) {
	rows, err := r.queries.GetNearbyParking(ctx, db.GetNearbyParkingParams{
		Lat:    params.Lat,
		Lng:    params.Lng,
		Radius: params.RadiusKm,
		Lim:    int32(params.Limit),
	})
	if err != nil {
		return nil, err
	}

	result := make([]*domain.Parking, len(rows))
	for i, row := range rows {
		result[i] = mapParkingRowToDomain(row)
	}
	return result, nil
}

func (r *PostgresParkingRepository) Search(ctx context.Context, params domain.SearchParams) ([]*domain.Parking, error) {
	rows, err := r.queries.SearchParking(ctx, db.SearchParkingParams{
		Query: params.Query,
		Lim:   int32(params.Limit),
		Off:   int32((params.Page - 1) * params.Limit),
	})
	if err != nil {
		return nil, err
	}

	result := make([]*domain.Parking, len(rows))
	for i, row := range rows {
		result[i] = mapSearchRowToDomain(row)
	}
	return result, nil
}

func (r *PostgresParkingRepository) Autocomplete(ctx context.Context, query string) ([]*domain.Parking, error) {
	rows, err := r.queries.AutocompleteParking(ctx, query)
	if err != nil {
		return nil, err
	}

	result := make([]*domain.Parking, len(rows))
	for i, row := range rows {
		uid, _ := uuid.FromBytes(row.ID.Bytes[:])
		result[i] = &domain.Parking{
			ID:   uid,
			Name: row.Description,
		}
	}
	return result, nil
}

func (r *PostgresParkingRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Parking, error) {
	pgID := pgtype.UUID{}
	if err := pgID.Scan(id.String()); err != nil {
		return nil, err
	}

	row, err := r.queries.GetParkingByID(ctx, pgID)
	if err != nil {
		return nil, err
	}

	return mapGetByIDRowToDomain(row), nil
}

func (r *PostgresParkingRepository) FindSpotByID(ctx context.Context, id uuid.UUID) (*domain.ParkingSpot, error) {
	pgID := pgtype.UUID{}
	if err := pgID.Scan(id.String()); err != nil {
		return nil, err
	}

	row, err := r.queries.GetSpotByID(ctx, pgID)
	if err != nil {
		return nil, err
	}

	uid, _ := uuid.FromBytes(row.ID.Bytes[:])
	pID, _ := uuid.FromBytes(row.ParkingID.Bytes[:])
	return &domain.ParkingSpot{
		ID:            uid,
		ParkingID:     pID,
		SpotNumber:    row.SpotNumber,
		Size:          domain.SpotSize(row.Size),
		IsAvailable:   row.IsAvailable,
		PricePerNight: types.NewMoney(row.PricePerNight),
		CreatedAt:     row.CreatedAt.Time,
		UpdatedAt:     row.UpdatedAt.Time,
	}, nil
}

func (r *PostgresParkingRepository) FindSpotsByParkingID(ctx context.Context, parkingID uuid.UUID, availableOnly bool, size string) ([]*domain.ParkingSpot, error) {
	pgParkingID := pgtype.UUID{}
	if err := pgParkingID.Scan(parkingID.String()); err != nil {
		return nil, err
	}

	rows, err := r.queries.GetSpotsByParkingID(ctx, db.GetSpotsByParkingIDParams{
		ParkingID:     pgParkingID,
		AvailableOnly: availableOnly,
		SizeFilter:    size,
	})
	if err != nil {
		return nil, err
	}

	result := make([]*domain.ParkingSpot, len(rows))
	for i, row := range rows {
		uid, _ := uuid.FromBytes(row.ID.Bytes[:])
		pID, _ := uuid.FromBytes(row.ParkingID.Bytes[:])
		result[i] = &domain.ParkingSpot{
			ID:            uid,
			ParkingID:     pID,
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
	pgParkingID := pgtype.UUID{}
	if err := pgParkingID.Scan(parkingID.String()); err != nil {
		return nil, err
	}

	rows, err := r.queries.GetAmenitiesByParkingID(ctx, pgParkingID)
	if err != nil {
		return nil, err
	}

	result := make([]*domain.Amenity, len(rows))
	for i, row := range rows {
		uid, _ := uuid.FromBytes(row.ID.Bytes[:])
		var desc *string
		if row.Description.Valid {
			d := row.Description.String
			desc = &d
		}
		result[i] = &domain.Amenity{
			ID:          uid,
			Name:        row.Name,
			Description: desc,
			Price:       types.NewMoney(row.Price),
			CreatedAt:   row.CreatedAt.Time,
			UpdatedAt:   row.UpdatedAt.Time,
		}
	}
	return result, nil
}

// Helpers
func mapParkingRowToDomain(row db.GetNearbyParkingRow) *domain.Parking {
	uid, _ := uuid.FromBytes(row.ID.Bytes[:])
	return &domain.Parking{
		ID:                  uid,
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

func mapSearchRowToDomain(row db.SearchParkingRow) *domain.Parking {
	uid, _ := uuid.FromBytes(row.ID.Bytes[:])
	return &domain.Parking{
		ID:                  uid,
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

func mapGetByIDRowToDomain(row db.GetParkingByIDRow) *domain.Parking {
	uid, _ := uuid.FromBytes(row.ID.Bytes[:])
	return &domain.Parking{
		ID:                  uid,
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
