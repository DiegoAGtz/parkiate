-- name: CreateDriverPlate :one
INSERT INTO driver_plates (
    driver_id, plate_number, is_default
) VALUES (
    $1, $2, $3
) RETURNING *;

-- name: GetDriverPlates :many
SELECT * FROM driver_plates
WHERE driver_id = $1
ORDER BY created_at DESC;

-- name: DeleteDriverPlate :exec
DELETE FROM driver_plates
WHERE driver_id = $1 AND plate_number = $2;

-- name: UpdateDriverPreferences :exec
UPDATE drivers
SET notifications_enabled = $2, updated_at = CURRENT_TIMESTAMP
WHERE id = $1;
