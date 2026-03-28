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
	cfg, err := infrastructure.LoadConfig()
	if err != nil {
		log.Fatalf("failed to load configuration: %v", err)
	}

	logger := infrastructure.NewLogger()
	defer logger.Sync()

	logger.Infof("starting %s in %s mode", cfg.AppName, cfg.AppEnv)

	pool, err := pgxpool.New(context.Background(), cfg.DSN())
	if err != nil {
		logger.Fatalf("failed to connect to database: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(context.Background()); err != nil {
		logger.Fatalf("failed to ping database: %v", err)
	}
	logger.Info("successfully connected to database")

	queries := db.New(pool)

	jwtProvider := infrastructure.NewJWTProvider(cfg.JWTSecret)

	userRepo := identity_repo.NewPostgresUserRepository(queries)
	driverRepo := identity_repo.NewPostgresDriverRepository(queries)

	loginUseCase := identity_app.NewLoginUseCase(userRepo, driverRepo, jwtProvider)
	getMeUseCase := identity_app.NewGetMeUseCase(driverRepo)

	authHandler := identity_handler.NewAuthHandler(loginUseCase, getMeUseCase)

	parkingRepo := parking_repo.NewPostgresParkingRepository(queries)
	discoveryUseCase := parking_app.NewDiscoveryUseCase(parkingRepo)
	detailsUseCase := parking_app.NewDetailsUseCase(parkingRepo)

	parkingHandler := parking_handler.NewParkingHandler(discoveryUseCase, detailsUseCase)

	spotProvider := booking_repo.NewSpotProvider(parkingRepo)
	reservationRepo := booking_repo.NewPostgresReservationRepository(pool, queries)
	createReservationUC := booking_app.NewCreateReservationUseCase(reservationRepo, spotProvider)

	reservationHandler := booking_handler.NewReservationHandler(createReservationUC, reservationRepo)

	paymentRepo := payment_repo.NewPostgresPaymentRepository(queries)
	paymentHandler := payment_handler.NewPaymentHandler(paymentRepo)

	plateRepo := identity_repo.NewPostgresPlateRepository(queries)
	driverHandler := identity_handler.NewDriverHandler(driverRepo, plateRepo)

	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	router := gin.Default()

	v1 := router.Group("/v1")
	{

        v1.GET("/health", func(c *gin.Context) {
            c.JSON(http.StatusOK, "OK")
        })

		auth := v1.Group("/auth")
		{
			auth.POST("/login", authHandler.Login)
        }

		v1.GET("/parkings", parkingHandler.Search)

		parking := v1.Group("/parking")
		{
			parking.GET("/nearby", parkingHandler.Nearby)
			parking.GET("/search", parkingHandler.Search)
			parking.GET("/autocomplete", parkingHandler.Autocomplete)
			parking.GET("/:id", parkingHandler.GetByID)
			parking.GET("/:id/spots", parkingHandler.GetSpots)
			parking.GET("/:id/amenities", parkingHandler.GetAmenities)
		}

		protected := v1.Group("/")
		protected.Use(middleware.AuthMiddleware(jwtProvider))
		{
			protected.GET("/auth/me", authHandler.Me)

			reservations := protected.Group("/reservations")
			{
				reservations.POST("", reservationHandler.Create)
				reservations.GET("", reservationHandler.List)
			}

			payments := protected.Group("/payments")
			{
				payments.GET("/methods", paymentHandler.ListMethods)
				payments.POST("/methods", paymentHandler.CreateMethod)
			}

			driver := protected.Group("/driver")
			{
				driver.GET("/plates", driverHandler.GetPlates)
				driver.POST("/plates", driverHandler.CreatePlate)
				driver.PATCH("/preferences", driverHandler.UpdatePreferences)
			}
		}
	}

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
