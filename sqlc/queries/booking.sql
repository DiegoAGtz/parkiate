-- name: CreateReservation :one
INSERT INTO reservations (
    driver_id, plate_id, status, total_price, check_in, check_out
) VALUES (
    $1, $2, $3, $4, $5, $6
) RETURNING *;

-- name: CreateReservationDetail :exec
INSERT INTO reservation_details (
    reservation_id, parking_spot_id
) VALUES (
    $1, $2
);

-- name: GetReservationByID :one
SELECT 
    r.*,
    rd.parking_spot_id,
    dp.plate_number
FROM reservations r
JOIN reservation_details rd ON r.id = rd.reservation_id
JOIN driver_plates dp ON r.plate_id = dp.id
WHERE r.id = $1 LIMIT 1;

-- name: GetReservationsByDriverID :many
SELECT 
    r.*,
    rd.parking_spot_id,
    dp.plate_number
FROM reservations r
JOIN reservation_details rd ON r.id = rd.reservation_id
JOIN driver_plates dp ON r.plate_id = dp.id
WHERE r.driver_id = $1
AND ($2::text = '' OR r.status = $2::text)
ORDER BY r.check_in DESC;

-- name: UpdateReservationStatus :exec
UPDATE reservations
SET status = $2, updated_at = CURRENT_TIMESTAMP
WHERE id = $1;

-- name: CheckOverlap :one
SELECT EXISTS (
    SELECT 1 FROM reservations r
    JOIN reservation_details rd ON r.id = rd.reservation_id
    WHERE rd.parking_spot_id = $1
    AND r.status IN ('confirmed', 'pending')
    AND r.check_in < $3
    AND r.check_out > $2
);
