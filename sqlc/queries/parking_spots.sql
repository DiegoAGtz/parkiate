-- name: GetSpotByID :one
SELECT * FROM parking_spots
WHERE id = $1 LIMIT 1;
