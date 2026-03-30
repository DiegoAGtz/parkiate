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
	cargaElectrica, _ := queries.CreateAmenity(ctx, db.CreateAmenityParams{
		Name:        "Carga Eléctrica",
		Description: pgtype.Text{String: "Estación de carga para vehículos eléctricos", Valid: true},
		Price:       decimal.NewFromFloat(5.00),
	})

	seguridad, _ := queries.CreateAmenity(ctx, db.CreateAmenityParams{
		Name:        "Seguridad 24/7",
		Description: pgtype.Text{String: "Personal de seguridad y cámaras en sitio", Valid: true},
		Price:       decimal.NewFromFloat(2.00),
	})

	techado, _ := queries.CreateAmenity(ctx, db.CreateAmenityParams{
		Name:        "Techado",
		Description: pgtype.Text{String: "Estacionamiento cubierto con techo", Valid: true},
		Price:       decimal.NewFromFloat(3.00),
	})

	fmt.Println("  - Seeding users and drivers...")
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)

	users := []struct {
		name  string
		email string
	}{
		{"Diego Aguilar", "diego@parkiate.com"},
		{"Carlos Ramírez", "carlos@example.com"},
		{"Valentina Torres", "valentina@example.com"},
		{"Miguel Hernández", "miguel@example.com"},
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
		{
			"Estacionamiento Centro Histórico",
			"Calle Sopeña 12, Centro Histórico, Guanajuato, Gto.",
			21.0194, -101.2574,
			[]pgtype.UUID{cargaElectrica.ID, seguridad.ID, techado.ID},
		},
		{
			"Parking Zona Piel León",
			"Blvd. Adolfo López Mateos 1102, Zona Piel, León, Gto.",
			21.1221, -101.6820,
			[]pgtype.UUID{seguridad.ID, techado.ID},
		},
		{
			"Estacionamiento Centro León",
			"Calle Madero 210, Centro, León, Gto.",
			21.1236, -101.6832,
			[]pgtype.UUID{cargaElectrica.ID, seguridad.ID},
		},
		{
			"Parking Plaza Mayor León",
			"Blvd. López Mateos 2002, Plaza Mayor, León, Gto.",
			21.1023, -101.6714,
			[]pgtype.UUID{techado.ID, seguridad.ID},
		},
		{
			"Estacionamiento Poliforum León",
			"Av. Torres Landa 1698, Col. San Carlos, León, Gto.",
			21.1317, -101.6549,
			[]pgtype.UUID{cargaElectrica.ID, techado.ID},
		},
		{
			"Parking La Cúspide León",
			"Av. Insurgentes 424, Col. Jardines del Moral, León, Gto.",
			21.1189, -101.6621,
			[]pgtype.UUID{seguridad.ID},
		},
		{
			"Estacionamiento Plaza Celaya",
			"Av. Adolfo López Mateos Ote. 1005, Los Ángeles, Celaya, Gto.",
			20.5255, -100.8181,
			[]pgtype.UUID{cargaElectrica.ID},
		},
		{
			"Parking Irapuato Centro",
			"Av. Insurgentes 430, Centro, Irapuato, Gto.",
			20.6767, -101.3493,
			[]pgtype.UUID{seguridad.ID},
		},
	}

	for _, p := range parkings {
		parking, err := queries.CreateParking(ctx, db.CreateParkingParams{
			Name:      p.name,
			Address:   p.address,
			Status:    "open",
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
