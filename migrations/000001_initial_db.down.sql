-- 000001_initial_db.down.sql

DROP TABLE IF EXISTS "parking_crews";
DROP TABLE IF EXISTS "reservation_amenity_details";
DROP TABLE IF EXISTS "parking_spot_details";
DROP TABLE IF EXISTS "payments";
DROP TABLE IF EXISTS "ratings";
DROP TABLE IF EXISTS "timetables";
DROP TABLE IF EXISTS "reservations";
DROP TABLE IF EXISTS "amenities";
DROP TABLE IF EXISTS "parking_spots";
DROP TABLE IF EXISTS "parking";
DROP TABLE IF EXISTS "payment_methods";
DROP TABLE IF EXISTS "driver_plates";
DROP TABLE IF EXISTS "drivers";
DROP TABLE IF EXISTS "roles";
DROP TABLE IF EXISTS "users";

DROP EXTENSION IF EXISTS "uuid-ossp";
