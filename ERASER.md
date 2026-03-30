# PARKIATE - Database Schema & Design System

## About this Document
This file serves as the **Single Source of Truth (SSOT)** for the Parkiate database architecture. It uses the [Eraser.io](https://app.eraser.io) format to define entities, relationships, and metadata. By maintaining this file, we ensure that both human developers and LLM agents have a clear, unambiguous map of the data layer.

## Purpose
- **Architectural Alignment:** To prevent "schema drift" where implementation diverges from the original design.
- **Automation Base:** This file is the primary input for generating SQL migrations and `sqlc` models.
- **Onboarding & Context:** It provides immediate context for any agent or developer joining the project.

## Expected Outcomes
- **Predictable Code Generation:** LLMs should be able to derive valid PostgreSQL DDL from this schema.
- **Relational Integrity:** All foreign key relationships must be explicitly defined in the `Relationships` section.
- **Type Safety:** Field types (e.g., `jsonb`, `decimal`, `timestamp`) are chosen to align with Go's `pgx/v5` and `shopspring/decimal` libraries.

## LLM Development Guidelines
- **Strict Adherence:** Never invent fields or tables not present in this document without updating it first.
- **Repository Pattern:** When generating Go code, all data access MUST go through a repository layer as per `GEMINI.md`.
- **Constraint Awareness:** Note that `decimal` is used for financial and geographical data to avoid floating-point errors.

---

# ERD Schema (Eraser.io Format)

title PARKIATE

## Identity & Access
user [icon: user, color: blue] {
  id string pk // UUID - Unique identifier for the user
  name string // Full name
  email string // Unique login email
  password_hash string // Bcrypt hashed password
}

role [icon: shield, color: purple] {
  id string pk // UUID
  tag string // Unique role identifier (e.g. 'admin', 'manager')
  permissions jsonb // Structured permission set
}

driver [icon: user-check, color: orange] {
  id string pk // UUID - Specific profile for users who book spots
  user_id string fk // Reference to identity user
  name string
  email string
  phone string
  notifications_enabled boolean [default: true]
  created_at timestamp
  updated_at timestamp
}

driver_plate [icon: hash, color: gray] {
  id string pk // UUID
  driver_id string fk
  plate_number string // Unique identifier for the vehicle
  is_default boolean [default: false]
  created_at timestamp
}

payment_method [icon: credit-card, color: blue] {
  id string pk // UUID
  driver_id string fk
  type string // Enum: 'card', 'apple_pay', 'google_pay'
  provider_token string // Tokenized payment data (e.g., Stripe/Braintree token)
  last_four string // Last 4 digits for display purposes
  brand string // Card brand (e.g., 'Visa', 'Mastercard')
  is_default boolean [default: false]
  created_at timestamp
}

## Infrastructure
parking [icon: map-pin, color: green] {
  id string pk // UUID
  name string
  address string
  status string // Enum: 'open', 'closed'
  latitude decimal
  longitude decimal
  created_at timestamp
  updated_at timestamp
}

parking_spot [icon: square, color: green] {
  id string pk // UUID
  parking_id string fk // Reference to parent parking
  spot_number string // Human-readable label (e.g. 'B-12')
  size string // Enum: 'compact', 'standard', 'oversized'
  is_available boolean
  price_per_night decimal
  created_at timestamp
  updated_at timestamp
}

amenity [icon: zap, color: yellow] {
  id string pk // UUID
  name string // e.g. 'EV Charging', '24/7 Security'
  description string
  price decimal // Base surcharge for including this amenity
  created_at timestamp
}

## Operations
reservation [icon: truck, color: orange] {
  id string pk // UUID
  driver_id string fk
  parking_spot_id string fk // Reference to the booked spot
  plate_id string fk // Reference to the driver's plate
  status string // Enum: 'pending', 'confirmed', 'completed', 'cancelled'
  total_price decimal // Final price calculated and saved by the backend
  check_in timestamp
  check_out timestamp
  created_at timestamp
  updated_at timestamp
}

timetable [icon: clock, color: blue] {
  id string pk // UUID
  parking_spot_id string fk
  week_day string // Enum: 'monday', 'tuesday', etc.
  open_time time
  close_time time
}

rating [icon: star, color: yellow] {
  id string pk // UUID
  user_id string fk
  reservation_id string fk
  description string
  rating int // Range: 1-5
  created_at timestamp
}

## Transactions
payment [icon: dollar-sign, color: green] {
  id string pk // UUID
  reservation_id string fk
  driver_id string fk
  amount decimal
  currency string // e.g., 'EUR'
  status string // Enum: 'succeeded', 'pending', 'failed'
  method string // Enum: 'card', 'apple_pay', 'google_pay'
  payment_method_id string fk // Nullable, only for card payments
  wallet_token string // Nullable, only for mobile wallet payments
  created_at timestamp
}

## Join & Detail Tables
parking_spot_detail [icon: link, color: gray] {
  parking_spot_id string fk
  amenity_id string fk
  status string // Current status of the amenity at this spot
}

reservation_amenity_detail [icon: link, color: gray] {
  reservation_id string fk
  amenity_id string fk
  price decimal // Historical price at time of booking
}

parking_crew [icon: link, color: gray] {
  parking_id string fk
  user_id string fk
  role_id string fk
}

## Relationships
driver.user_id > user.id
driver_plate.driver_id > driver.id
payment_method.driver_id > driver.id
parking_spot.parking_id > parking.id
reservation.driver_id > driver.id
reservation.parking_spot_id > parking_spot.id
reservation.plate_id > driver_plate.id
payment.reservation_id > reservation.id
payment.driver_id > driver.id
payment.payment_method_id > payment_method.id
parking_spot_detail.parking_spot_id > parking_spot.id
parking_spot_detail.amenity_id > amenity.id
reservation_amenity_detail.reservation_id > reservation.id
reservation_amenity_detail.amenity_id > amenity.id
timetable.parking_spot_id > parking_spot.id
parking_crew.parking_id > parking.id
parking_crew.user_id > user.id
parking_crew.role_id > role.id
rating.user_id > user.id
rating.reservation_id > reservation.id
