-- name: CreatePayment :one
INSERT INTO payments (
    reservation_id, driver_id, amount, currency, status, method, payment_method_id, wallet_token
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8
) RETURNING *;
