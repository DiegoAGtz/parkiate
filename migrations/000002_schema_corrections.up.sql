-- 000002_schema_corrections.up.sql

-- Add parking_spot_id directly to reservations (replaces reservation_details join table)
ALTER TABLE reservations ADD COLUMN parking_spot_id UUID REFERENCES parking_spots(id);

-- Backfill from reservation_details
UPDATE reservations r
SET parking_spot_id = rd.parking_spot_id
FROM reservation_details rd
WHERE r.id = rd.reservation_id;

-- Make NOT NULL after backfill
ALTER TABLE reservations ALTER COLUMN parking_spot_id SET NOT NULL;

-- Drop the join table
DROP TABLE reservation_details;

-- Add brand column to payment_methods
ALTER TABLE payment_methods ADD COLUMN brand VARCHAR(50);

-- Update parking status values to new enum
UPDATE parking SET status = 'open' WHERE status = 'active';
UPDATE parking SET status = 'closed' WHERE status IN ('inactive', 'under_maintenance');

-- Add payments table for tracking payment transactions
CREATE TABLE "payments" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "reservation_id" UUID NOT NULL REFERENCES "reservations"("id"),
    "driver_id" UUID NOT NULL REFERENCES "drivers"("id"),
    "amount" DECIMAL(12, 2) NOT NULL,
    "currency" VARCHAR(3) NOT NULL DEFAULT 'EUR',
    "status" VARCHAR(50) NOT NULL, -- succeeded, pending, failed
    "method" VARCHAR(50) NOT NULL, -- card, apple_pay, google_pay
    "payment_method_id" UUID REFERENCES "payment_methods"("id"),
    "wallet_token" TEXT,
    "created_at" TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);
