-- name: CreateUser :one
INSERT INTO users (
    name, email, external_auth_id
) VALUES (
    $1, $2, $3
) RETURNING *;

-- name: GetUserByExternalAuthID :one
SELECT * FROM users
WHERE external_auth_id = $1 LIMIT 1;

-- name: GetUserByID :one
SELECT * FROM users
WHERE id = $1 LIMIT 1;
