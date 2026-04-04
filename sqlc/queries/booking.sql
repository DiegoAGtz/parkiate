-- name: CreateReservation :one
INSERT INTO reservations (
    driver_id, parking_spot_id, plate_id, status, total_price, check_in, check_out
) VALUES (
    $1, $2, $3, $4, $5, $6, $7
) RETURNING *;

-- name: GetReservationByID :one
SELECT
    r.*,
    dp.plate_number
FROM reservations r
JOIN driver_plates dp ON r.plate_id = dp.id
WHERE r.id = $1 LIMIT 1;

-- name: GetReservationsByDriverID :many
SELECT
    r.*,
    dp.plate_number
FROM reservations r
JOIN driver_plates dp ON r.plate_id = dp.id
WHERE r.driver_id = $1
AND (sqlc.arg(status_filter)::text = '' OR r.status = sqlc.arg(status_filter)::text)
ORDER BY r.check_in DESC;

-- name: GetConfirmedReservationByDriverID :one
SELECT
    r.*,
    dp.plate_number
FROM reservations r
JOIN driver_plates dp ON r.plate_id = dp.id
WHERE r.driver_id = $1
AND r.status = 'confirmed'
LIMIT 1;

-- name: GetReservationByIDAndDriverID :one
SELECT
    r.*,
    dp.plate_number
FROM reservations r
JOIN driver_plates dp ON r.plate_id = dp.id
WHERE r.id = $1
AND r.driver_id = $2
LIMIT 1;

-- name: UpdateReservationStatus :exec
UPDATE reservations
SET status = $2, updated_at = CURRENT_TIMESTAMP
WHERE id = $1;

-- name: UpdateReservationCheckOutAndPrice :exec
UPDATE reservations
SET check_out = $2, total_price = $3, updated_at = CURRENT_TIMESTAMP
WHERE id = $1;

-- name: CheckOverlap :one
SELECT EXISTS (
    SELECT 1 FROM reservations r
    WHERE r.parking_spot_id = $1
    AND r.status IN ('confirmed', 'pending')
    AND r.check_in < $3
    AND r.check_out > $2
);
