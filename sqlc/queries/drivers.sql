-- name: CreateDriver :one
INSERT INTO drivers (
    user_id, name, email, phone, notifications_enabled
) VALUES (
    $1, $2, $3, $4, $5
) RETURNING *;

-- name: GetDriverByUserID :one
SELECT * FROM drivers
WHERE user_id = $1 LIMIT 1;

-- name: GetDriverByID :one
SELECT * FROM drivers
WHERE id = $1 LIMIT 1;
