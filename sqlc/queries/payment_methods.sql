-- name: CreatePaymentMethod :one
INSERT INTO payment_methods (
    driver_id, type, provider_token, last_four, is_default
) VALUES (
    $1, $2, $3, $4, $5
) RETURNING *;

-- name: GetPaymentMethodsByDriverID :many
SELECT * FROM payment_methods
WHERE driver_id = $1
ORDER BY created_at DESC;

-- name: DeletePaymentMethod :exec
DELETE FROM payment_methods
WHERE id = $1;
