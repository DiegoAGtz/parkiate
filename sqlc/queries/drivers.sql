-- name: CreateDriver :one
INSERT INTO drivers (
    external_auth_id, name, email, phone, notifications_enabled
) VALUES (
    $1, $2, $3, $4, $5
) RETURNING *;

-- name: GetDriverByExternalAuthID :one
SELECT * FROM drivers
WHERE external_auth_id = $1 LIMIT 1;

-- name: GetDriverByID :one
SELECT * FROM drivers
WHERE id = $1 LIMIT 1;

-- name: UpdateDriverProfile :one
UPDATE drivers
SET
    name = COALESCE(sqlc.narg(name)::varchar, name),
    phone = COALESCE(sqlc.narg(phone)::varchar, phone),
    updated_at = CURRENT_TIMESTAMP
WHERE id = sqlc.arg(id)
RETURNING *;
