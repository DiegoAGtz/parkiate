package types

import (
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// UUIDToPg converts a google/uuid.UUID to a pgtype.UUID for database queries.
func UUIDToPg(id uuid.UUID) pgtype.UUID {
	return pgtype.UUID{Bytes: id, Valid: true}
}

// PgToUUID converts a pgtype.UUID to a google/uuid.UUID.
func PgToUUID(pg pgtype.UUID) uuid.UUID {
	return uuid.UUID(pg.Bytes)
}
