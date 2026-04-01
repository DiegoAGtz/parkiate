-- 000003_siloed_identity.down.sql
-- Reverse the siloed identity migration.
-- WARNING: This migration is lossy — password_hash and user_id data cannot be restored.

-- Step 1: Re-add legacy columns
ALTER TABLE users ADD COLUMN password_hash VARCHAR(255);
ALTER TABLE drivers ADD COLUMN user_id UUID;

-- Step 2: Revert ratings FK from drivers back to users
ALTER TABLE ratings DROP CONSTRAINT ratings_driver_id_fkey;
ALTER TABLE ratings RENAME COLUMN driver_id TO user_id;
ALTER TABLE ratings ADD CONSTRAINT ratings_user_id_fkey
    FOREIGN KEY (user_id) REFERENCES users(id);

-- Step 3: Drop external_auth_id columns
ALTER TABLE drivers DROP COLUMN external_auth_id;
ALTER TABLE users DROP COLUMN external_auth_id;
