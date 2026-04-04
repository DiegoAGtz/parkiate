-- name: CreateParking :one
INSERT INTO parking (
    name, address, status, latitude, longitude
) VALUES (
    $1, $2, $3, $4, $5
) RETURNING *;

-- name: CreateParkingSpot :one
INSERT INTO parking_spots (
    parking_id, spot_number, size, is_available, price_per_night
) VALUES (
    $1, $2, $3, $4, $5
) RETURNING *;

-- name: CreateAmenity :one
INSERT INTO amenities (
    name, description, price
) VALUES (
    $1, $2, $3
) RETURNING *;

-- name: CreateParkingSpotDetail :exec
INSERT INTO parking_spot_details (
    parking_spot_id, amenity_id, status
) VALUES (
    $1, $2, $3
);

-- name: ListParkings :many
SELECT
    p.*,
    COALESCE((SELECT COUNT(*) FROM parking_spots ps WHERE ps.parking_id = p.id AND ps.is_available = true), 0)::bigint as available_spots_count,
    COALESCE((SELECT MIN(price_per_night) FROM parking_spots ps WHERE ps.parking_id = p.id), 0.0)::numeric as price_from,
    COALESCE((SELECT AVG(r.rating)::float FROM ratings r
     JOIN reservations res ON r.reservation_id = res.id
     JOIN parking_spots ps ON res.parking_spot_id = ps.id
     WHERE ps.parking_id = p.id), 0.0)::float as average_rating
FROM parking p
WHERE p.status = 'open'
AND (sqlc.arg(query)::text = '' OR p.name ILIKE '%' || sqlc.arg(query)::text || '%' OR p.address ILIKE '%' || sqlc.arg(query)::text || '%')
ORDER BY p.name ASC
LIMIT sqlc.arg(lim)::int OFFSET sqlc.arg(off)::int;

-- name: ListParkingsNearby :many
SELECT
    p.*,
    COALESCE((SELECT COUNT(*) FROM parking_spots ps WHERE ps.parking_id = p.id AND ps.is_available = true), 0)::bigint as available_spots_count,
    COALESCE((SELECT MIN(price_per_night) FROM parking_spots ps WHERE ps.parking_id = p.id), 0.0)::numeric as price_from,
    COALESCE((SELECT AVG(r.rating)::float FROM ratings r
     JOIN reservations res ON r.reservation_id = res.id
     JOIN parking_spots ps ON res.parking_spot_id = ps.id
     WHERE ps.parking_id = p.id), 0.0)::float as average_rating,
    (6371 * acos(cos(radians(sqlc.arg(lat)::float)) * cos(radians(p.latitude)) * cos(radians(p.longitude) - radians(sqlc.arg(lng)::float)) + sin(radians(sqlc.arg(lat)::float)) * sin(radians(p.latitude))))::float as distance_km
FROM parking p
WHERE p.status = 'open'
AND (6371 * acos(cos(radians(sqlc.arg(lat)::float)) * cos(radians(p.latitude)) * cos(radians(p.longitude) - radians(sqlc.arg(lng)::float)) + sin(radians(sqlc.arg(lat)::float)) * sin(radians(p.latitude)))) < sqlc.arg(radius_km)::float
AND (sqlc.arg(query)::text = '' OR p.name ILIKE '%' || sqlc.arg(query)::text || '%' OR p.address ILIKE '%' || sqlc.arg(query)::text || '%')
ORDER BY distance_km ASC
LIMIT sqlc.arg(lim)::int OFFSET sqlc.arg(off)::int;

-- name: ListParkingPins :many
SELECT id, name, latitude, longitude
FROM parking
WHERE status = 'open'
AND (sqlc.arg(query)::text = '' OR name ILIKE '%' || sqlc.arg(query)::text || '%' OR address ILIKE '%' || sqlc.arg(query)::text || '%')
ORDER BY name ASC
LIMIT sqlc.arg(lim)::int OFFSET sqlc.arg(off)::int;

-- name: ListParkingPinsNearby :many
SELECT id, name, latitude, longitude,
    (6371 * acos(cos(radians(sqlc.arg(lat)::float)) * cos(radians(latitude)) * cos(radians(longitude) - radians(sqlc.arg(lng)::float)) + sin(radians(sqlc.arg(lat)::float)) * sin(radians(latitude))))::float as distance_km
FROM parking
WHERE status = 'open'
AND (6371 * acos(cos(radians(sqlc.arg(lat)::float)) * cos(radians(latitude)) * cos(radians(longitude) - radians(sqlc.arg(lng)::float)) + sin(radians(sqlc.arg(lat)::float)) * sin(radians(latitude)))) < sqlc.arg(radius_km)::float
AND (sqlc.arg(query)::text = '' OR name ILIKE '%' || sqlc.arg(query)::text || '%' OR address ILIKE '%' || sqlc.arg(query)::text || '%')
ORDER BY distance_km ASC
LIMIT sqlc.arg(lim)::int OFFSET sqlc.arg(off)::int;

-- name: CountParkings :one
SELECT COUNT(*)::bigint
FROM parking p
WHERE p.status = 'open'
AND (sqlc.arg(query)::text = '' OR p.name ILIKE '%' || sqlc.arg(query)::text || '%' OR p.address ILIKE '%' || sqlc.arg(query)::text || '%');

-- name: CountParkingsNearby :one
SELECT COUNT(*)::bigint
FROM parking p
WHERE p.status = 'open'
AND (6371 * acos(cos(radians(sqlc.arg(lat)::float)) * cos(radians(p.latitude)) * cos(radians(p.longitude) - radians(sqlc.arg(lng)::float)) + sin(radians(sqlc.arg(lat)::float)) * sin(radians(p.latitude)))) < sqlc.arg(radius_km)::float
AND (sqlc.arg(query)::text = '' OR p.name ILIKE '%' || sqlc.arg(query)::text || '%' OR p.address ILIKE '%' || sqlc.arg(query)::text || '%');

-- name: GetParkingByID :one
SELECT
    p.*,
    COALESCE((SELECT COUNT(*) FROM parking_spots ps WHERE ps.parking_id = p.id AND ps.is_available = true), 0)::bigint as available_spots_count,
    COALESCE((SELECT MIN(price_per_night) FROM parking_spots ps WHERE ps.parking_id = p.id), 0.0)::numeric as price_from,
    COALESCE((SELECT AVG(r.rating)::float FROM ratings r
     JOIN reservations res ON r.reservation_id = res.id
     JOIN parking_spots ps ON res.parking_spot_id = ps.id
     WHERE ps.parking_id = p.id), 0.0)::float as average_rating
FROM parking p
WHERE p.id = $1 LIMIT 1;

-- name: GetSpotsByParkingID :many
SELECT * FROM parking_spots
WHERE parking_id = $1
AND (sqlc.arg(available_only)::boolean = false OR is_available = true)
AND (sqlc.arg(size_filter)::text = '' OR size = sqlc.arg(size_filter)::text);

-- name: GetAmenitiesByParkingID :many
SELECT DISTINCT a.*
FROM amenities a
JOIN parking_spot_details psd ON a.id = psd.amenity_id
JOIN parking_spots ps ON psd.parking_spot_id = ps.id
WHERE ps.parking_id = $1;

-- name: GetTimetableByParkingID :many
SELECT t.*
FROM timetables t
JOIN parking_spots ps ON t.parking_spot_id = ps.id
WHERE ps.parking_id = $1
ORDER BY t.week_day;

-- name: GetRatingsByParkingID :many
SELECT r.*, d.name as driver_name
FROM ratings r
JOIN drivers d ON r.driver_id = d.id
JOIN reservations res ON r.reservation_id = res.id
JOIN parking_spots ps ON res.parking_spot_id = ps.id
WHERE ps.parking_id = $1
ORDER BY r.created_at DESC;

-- name: GetRatingByReservationIDAndDriverID :one
SELECT r.*, d.name as driver_name
FROM ratings r
JOIN drivers d ON r.driver_id = d.id
WHERE r.reservation_id = $1
AND r.driver_id = $2
LIMIT 1;

-- name: CreateRating :one
INSERT INTO ratings (
    driver_id, reservation_id, description, rating
) VALUES (
    $1, $2, $3, $4
) RETURNING *;
