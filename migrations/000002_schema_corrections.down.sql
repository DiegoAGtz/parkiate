-- 000002_schema_corrections.down.sql

-- Revert parking status values
UPDATE parking SET status = 'active' WHERE status = 'open';
UPDATE parking SET status = 'inactive' WHERE status = 'closed';

-- Remove brand column from payment_methods
ALTER TABLE payment_methods DROP COLUMN IF EXISTS brand;

-- Recreate reservation_details join table
CREATE TABLE "reservation_details" (
    "reservation_id" UUID PRIMARY KEY REFERENCES "reservations"("id") ON DELETE CASCADE,
    "parking_spot_id" UUID NOT NULL REFERENCES "parking_spots"("id")
);

-- Backfill reservation_details from reservations
INSERT INTO reservation_details (reservation_id, parking_spot_id)
SELECT id, parking_spot_id FROM reservations;

-- Drop payments table
DROP TABLE IF EXISTS payments;

-- Remove parking_spot_id from reservations
ALTER TABLE reservations DROP COLUMN parking_spot_id;
