package main

import (
	"context"
	"fmt"
	"log"

	"github.com/diegoagtz/parking/services/shared/adapter/storage/postgres/db"
	"github.com/diegoagtz/parking/shared/infrastructure"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	cfg, err := infrastructure.LoadConfig()
	if err != nil {
		log.Fatalf("failed to load configuration: %v", err)
	}

	dsn := cfg.DSN()

	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		log.Fatalf("failed to create pool: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(context.Background()); err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	queries := db.New(pool)
	ctx := context.Background()

	fmt.Println("🌱 Seeding database...")

	fmt.Println("  - Seeding amenities...")
	evCharging, _ := queries.CreateAmenity(ctx, db.CreateAmenityParams{
		Name:        "EV Charging",
		Description: pgtype.Text{String: "Electric vehicle charging station", Valid: true},
		Price:       decimal.NewFromFloat(5.00),
	})

	security, _ := queries.CreateAmenity(ctx, db.CreateAmenityParams{
		Name:        "24/7 Security",
		Description: pgtype.Text{String: "On-site security personnel and cameras", Valid: true},
		Price:       decimal.NewFromFloat(2.00),
	})

	fmt.Println("  - Seeding users and drivers...")
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)

	users := []struct {
		name  string
		email string
	}{
		{"Diego Admin", "diego@parkiate.com"},
		{"John Driver", "john@example.com"},
		{"Jane Driver", "jane@example.com"},
	}

	for _, u := range users {
		user, err := queries.CreateUser(ctx, db.CreateUserParams{
			Name:         u.name,
			Email:        u.email,
			PasswordHash: string(hashedPassword),
		})
		if err != nil {
			fmt.Printf("    Warning: user %s might already exist\n", u.email)
			continue
		}

		_, err = queries.CreateDriver(ctx, db.CreateDriverParams{
			UserID:               user.ID,
			Name:                 user.Name,
			Email:                user.Email,
			NotificationsEnabled: true,
		})
		if err != nil {
			fmt.Printf("    Error creating driver profile for %s: %v\n", u.email, err)
		}
	}

	fmt.Println("  - Seeding parking facilities...")
	parkings := []struct {
		name      string
		address   string
		lat       float64
		lng       float64
		amenities []pgtype.UUID
	}{
		{"Downtown Central Parking", "123 Main St, City Center", 40.7128, -74.0060, []pgtype.UUID{evCharging.ID, security.ID}},
		{"Harbor Side Spots", "456 Waterfront Ave", 40.7060, -74.0080, []pgtype.UUID{security.ID}},
		{"Green Zone Parking", "789 Park Blvd", 40.7300, -73.9900, []pgtype.UUID{evCharging.ID}},
	}

	for _, p := range parkings {
		parking, err := queries.CreateParking(ctx, db.CreateParkingParams{
			Name:      p.name,
			Address:   p.address,
			Status:    "active",
			Latitude:  decimal.NewFromFloat(p.lat),
			Longitude: decimal.NewFromFloat(p.lng),
		})
		if err != nil {
			fmt.Printf("    Warning: parking %s might already exist\n", p.name)
			continue
		}

		for i := 1; i <= 5; i++ {
			size := "standard"
			if i%3 == 0 {
				size = "compact"
			} else if i%5 == 0 {
				size = "oversized"
			}

			spot, err := queries.CreateParkingSpot(ctx, db.CreateParkingSpotParams{
				ParkingID:     parking.ID,
				SpotNumber:    fmt.Sprintf("A-%d", i),
				Size:          size,
				IsAvailable:   true,
				PricePerNight: decimal.NewFromInt(int64(20 + i)),
			})
			if err != nil {
				continue
			}

			for _, amID := range p.amenities {
				_ = queries.CreateParkingSpotDetail(ctx, db.CreateParkingSpotDetailParams{
					ParkingSpotID: spot.ID,
					AmenityID:     amID,
					Status:        "active",
				})
			}
		}
	}

	fmt.Println("✅ Seeding completed!")
}
