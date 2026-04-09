-- 000001_initial_db.up.sql
-- Consolidated initial schema (combines all prior migrations)

-- Enable UUID extension
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Identity & Access
CREATE TABLE "users" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "name" VARCHAR(255) NOT NULL,
    "email" VARCHAR(255) UNIQUE NOT NULL,
    "external_auth_id" VARCHAR(255) UNIQUE NOT NULL,
    "created_at" TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE "roles" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "tag" VARCHAR(50) UNIQUE NOT NULL,
    "permissions" JSONB NOT NULL DEFAULT '{}'
);

CREATE TABLE "drivers" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "external_auth_id" VARCHAR(255) UNIQUE NOT NULL,
    "name" VARCHAR(255) NOT NULL,
    "email" VARCHAR(255) NOT NULL,
    "phone" VARCHAR(20),
    "notifications_enabled" BOOLEAN NOT NULL DEFAULT TRUE,
    "created_at" TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE "driver_plates" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "driver_id" UUID NOT NULL REFERENCES "drivers"("id") ON DELETE CASCADE,
    "plate_number" VARCHAR(20) NOT NULL,
    "is_default" BOOLEAN NOT NULL DEFAULT FALSE,
    "created_at" TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE("driver_id", "plate_number")
);

CREATE TABLE "payment_methods" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "driver_id" UUID NOT NULL REFERENCES "drivers"("id") ON DELETE CASCADE,
    "type" VARCHAR(50) NOT NULL, -- card, apple_pay, google_pay
    "provider_token" VARCHAR(255) NOT NULL,
    "last_four" VARCHAR(4),
    "brand" VARCHAR(50),
    "is_default" BOOLEAN NOT NULL DEFAULT FALSE,
    "created_at" TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Infrastructure
CREATE TABLE "parking" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "name" VARCHAR(255) NOT NULL,
    "address" TEXT NOT NULL,
    "status" VARCHAR(50) NOT NULL, -- open, closed
    "latitude" DECIMAL(10, 8) NOT NULL,
    "longitude" DECIMAL(11, 8) NOT NULL,
    "created_at" TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE "parking_spots" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "parking_id" UUID NOT NULL REFERENCES "parking"("id") ON DELETE CASCADE,
    "spot_number" VARCHAR(50) NOT NULL,
    "size" VARCHAR(50) NOT NULL, -- compact, standard, oversized
    "is_available" BOOLEAN NOT NULL DEFAULT TRUE,
    "price_per_night" DECIMAL(12, 2) NOT NULL,
    "created_at" TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE "amenities" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "name" VARCHAR(100) NOT NULL,
    "description" TEXT,
    "price" DECIMAL(12, 2) NOT NULL DEFAULT 0.00,
    "created_at" TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Operations
CREATE TABLE "reservations" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "driver_id" UUID NOT NULL REFERENCES "drivers"("id"),
    "plate_id" UUID NOT NULL REFERENCES "driver_plates"("id"),
    "parking_spot_id" UUID NOT NULL REFERENCES "parking_spots"("id"),
    "status" VARCHAR(50) NOT NULL, -- pending, confirmed, completed, cancelled
    "total_price" DECIMAL(12, 2) NOT NULL,
    "check_in" TIMESTAMP WITH TIME ZONE NOT NULL,
    "check_out" TIMESTAMP WITH TIME ZONE NOT NULL,
    "created_at" TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE "timetables" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "parking_spot_id" UUID NOT NULL REFERENCES "parking_spots"("id") ON DELETE CASCADE,
    "week_day" VARCHAR(20) NOT NULL, -- monday, tuesday, etc.
    "open_time" TIME NOT NULL,
    "close_time" TIME NOT NULL
);

CREATE TABLE "ratings" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "driver_id" UUID NOT NULL REFERENCES "drivers"("id"),
    "reservation_id" UUID NOT NULL REFERENCES "reservations"("id"),
    "description" TEXT,
    "rating" INTEGER NOT NULL CHECK (rating >= 1 AND rating <= 5),
    "created_at" TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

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

-- Join & Detail Tables
CREATE TABLE "parking_spot_details" (
    "parking_spot_id" UUID NOT NULL REFERENCES "parking_spots"("id") ON DELETE CASCADE,
    "amenity_id" UUID NOT NULL REFERENCES "amenities"("id") ON DELETE CASCADE,
    "status" VARCHAR(50) NOT NULL,
    PRIMARY KEY ("parking_spot_id", "amenity_id")
);

CREATE TABLE "reservation_amenity_details" (
    "reservation_id" UUID NOT NULL REFERENCES "reservations"("id") ON DELETE CASCADE,
    "amenity_id" UUID NOT NULL REFERENCES "amenities"("id") ON DELETE CASCADE,
    "price" DECIMAL(12, 2) NOT NULL,
    PRIMARY KEY ("reservation_id", "amenity_id")
);

CREATE TABLE "parking_crews" (
    "parking_id" UUID NOT NULL REFERENCES "parking"("id") ON DELETE CASCADE,
    "user_id" UUID NOT NULL REFERENCES "users"("id") ON DELETE CASCADE,
    "role_id" UUID NOT NULL REFERENCES "roles"("id") ON DELETE CASCADE,
    PRIMARY KEY ("parking_id", "user_id")
);
