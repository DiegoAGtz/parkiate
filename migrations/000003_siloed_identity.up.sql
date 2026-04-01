-- 000003_siloed_identity.up.sql
-- Decouple users (staff) and drivers (customers) into independent entities.
-- Delegate authentication to an external provider (JWKS-based).

-- Step 1: Add external_auth_id to both tables (nullable initially for backfill)
ALTER TABLE drivers ADD COLUMN external_auth_id VARCHAR(255) UNIQUE;
ALTER TABLE users ADD COLUMN external_auth_id VARCHAR(255) UNIQUE;

-- Step 2: Migrate ratings FK from users to drivers
-- Backfill: replace user_id values with the corresponding driver_id
UPDATE ratings SET user_id = (
    SELECT d.id FROM drivers d WHERE d.user_id = ratings.user_id
);

-- Drop old FK to users, rename column, add new FK to drivers
ALTER TABLE ratings DROP CONSTRAINT ratings_user_id_fkey;
ALTER TABLE ratings RENAME COLUMN user_id TO driver_id;
ALTER TABLE ratings ADD CONSTRAINT ratings_driver_id_fkey
    FOREIGN KEY (driver_id) REFERENCES drivers(id);

-- Step 3: Drop legacy columns
ALTER TABLE users DROP COLUMN password_hash;
ALTER TABLE drivers DROP COLUMN user_id;

-- Step 4: Make external_auth_id NOT NULL now that user_id is gone
ALTER TABLE drivers ALTER COLUMN external_auth_id SET NOT NULL;
ALTER TABLE users ALTER COLUMN external_auth_id SET NOT NULL;
