package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	identity_handler "github.com/diegoagtz/parking/services/identity/adapter/handler"
	identity_repo "github.com/diegoagtz/parking/services/identity/adapter/repository"
	identity_app "github.com/diegoagtz/parking/services/identity/application"
	booking_handler "github.com/diegoagtz/parking/services/booking/adapter/handler"
	booking_repo "github.com/diegoagtz/parking/services/booking/adapter/repository"
	booking_app "github.com/diegoagtz/parking/services/booking/application"
	parking_handler "github.com/diegoagtz/parking/services/parking/adapter/handler"
	parking_repo "github.com/diegoagtz/parking/services/parking/adapter/repository"
	parking_app "github.com/diegoagtz/parking/services/parking/application"
	payment_handler "github.com/diegoagtz/parking/services/payment/adapter/handler"
	payment_repo "github.com/diegoagtz/parking/services/payment/adapter/repository"
	"github.com/diegoagtz/parking/services/shared/adapter/storage/postgres/db"
	"github.com/diegoagtz/parking/shared/infrastructure"
	"github.com/diegoagtz/parking/shared/middleware"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	// 1. Load Configuration
	cfg, err := infrastructure.LoadConfig()
	if err != nil {
		log.Fatalf("failed to load configuration: %v", err)
	}

	// 2. Initialize Logger
	logger := infrastructure.NewLogger()
	defer logger.Sync()

	logger.Infof("starting %s in %s mode", cfg.AppName, cfg.AppEnv)

	// 3. Initialize Database Pool
	pool, err := pgxpool.New(context.Background(), cfg.DSN())
	if err != nil {
		logger.Fatalf("failed to connect to database: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(context.Background()); err != nil {
		logger.Fatalf("failed to ping database: %v", err)
	}
	logger.Info("successfully connected to database")

	// 4. Initialize SQLC Queries
	queries := db.New(pool)

	// 5. Initialize Infrastructure Providers
	jwtProvider := infrastructure.NewJWTProvider(cfg.JWTSecret)

	// 6. Initialize Identity Service
	userRepo := identity_repo.NewPostgresUserRepository(queries)
	driverRepo := identity_repo.NewPostgresDriverRepository(queries)

	loginUseCase := identity_app.NewLoginUseCase(userRepo, driverRepo, jwtProvider)
	getMeUseCase := identity_app.NewGetMeUseCase(driverRepo)

	authHandler := identity_handler.NewAuthHandler(loginUseCase, getMeUseCase)

	// 7. Initialize Parking Service
	parkingRepo := parking_repo.NewPostgresParkingRepository(queries)
	discoveryUseCase := parking_app.NewDiscoveryUseCase(parkingRepo)
	detailsUseCase := parking_app.NewDetailsUseCase(parkingRepo)

	parkingHandler := parking_handler.NewParkingHandler(discoveryUseCase, detailsUseCase)

	// 8. Initialize Booking Service
	spotProvider := booking_repo.NewSpotProvider(parkingRepo)
	reservationRepo := booking_repo.NewPostgresReservationRepository(pool, queries)
	createReservationUC := booking_app.NewCreateReservationUseCase(reservationRepo, spotProvider)

	reservationHandler := booking_handler.NewReservationHandler(createReservationUC, reservationRepo)

	// 9. Initialize Payment Service
	paymentRepo := payment_repo.NewPostgresPaymentRepository(queries)
	paymentHandler := payment_handler.NewPaymentHandler(paymentRepo)

	// 10. Initialize Driver Profile Features
	plateRepo := identity_repo.NewPostgresPlateRepository(queries)
	driverHandler := identity_handler.NewDriverHandler(driverRepo, plateRepo)

	// 11. Setup Router
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	router := gin.Default()

	// v1 API Group
	v1 := router.Group("/v1")
	{
		// Auth routes (Public)
		auth := v1.Group("/auth")
		{
			auth.POST("/login", authHandler.Login)
		}

		// Parking routes (Public)
		parking := v1.Group("/parking")
		{
			parking.GET("/nearby", parkingHandler.Nearby)
			parking.GET("/search", parkingHandler.Search)
			parking.GET("/autocomplete", parkingHandler.Autocomplete)
			parking.GET("/:id", parkingHandler.GetByID)
			parking.GET("/:id/spots", parkingHandler.GetSpots)
			parking.GET("/:id/amenities", parkingHandler.GetAmenities)
		}

		// Protected routes
		protected := v1.Group("/")
		protected.Use(middleware.AuthMiddleware(jwtProvider))
		{
			protected.GET("/auth/me", authHandler.Me)

			// Reservations
			reservations := protected.Group("/reservations")
			{
				reservations.POST("", reservationHandler.Create)
				reservations.GET("", reservationHandler.List)
			}

			// Payments
			payments := protected.Group("/payments")
			{
				payments.GET("/methods", paymentHandler.ListMethods)
				payments.POST("/methods", paymentHandler.CreateMethod)
			}

			// Driver Profile
			driver := protected.Group("/driver")
			{
				driver.GET("/plates", driverHandler.GetPlates)
				driver.POST("/plates", driverHandler.CreatePlate)
				driver.PATCH("/preferences", driverHandler.UpdatePreferences)
			}
		}
	}

	// 12. Start Server
	addr := fmt.Sprintf(":%d", cfg.AppPort)
	logger.Infof("server listening on %s", addr)

	srv := &http.Server{
		Addr:    addr,
		Handler: router,
	}

	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Fatalf("listen: %s\n", err)
	}
}
