package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	booking_handler "github.com/diegoagtz/parking/services/booking/adapter/handler"
	booking_repo "github.com/diegoagtz/parking/services/booking/adapter/repository"
	booking_app "github.com/diegoagtz/parking/services/booking/application"
	booking_domain "github.com/diegoagtz/parking/services/booking/domain"
	identity_handler "github.com/diegoagtz/parking/services/identity/adapter/handler"
	identity_repo "github.com/diegoagtz/parking/services/identity/adapter/repository"
	identity_app "github.com/diegoagtz/parking/services/identity/application"
	parking_handler "github.com/diegoagtz/parking/services/parking/adapter/handler"
	parking_repo "github.com/diegoagtz/parking/services/parking/adapter/repository"
	parking_app "github.com/diegoagtz/parking/services/parking/application"
	parking_domain "github.com/diegoagtz/parking/services/parking/domain"
	payment_handler "github.com/diegoagtz/parking/services/payment/adapter/handler"
	payment_repo "github.com/diegoagtz/parking/services/payment/adapter/repository"
	payment_app "github.com/diegoagtz/parking/services/payment/application"
	"github.com/diegoagtz/parking/services/shared/adapter/storage/postgres/db"
	shared_adapter "github.com/diegoagtz/parking/shared/adapter"
	"github.com/diegoagtz/parking/shared/infrastructure"
	"github.com/diegoagtz/parking/shared/middleware"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "github.com/diegoagtz/parking/api/docs"
)

// @title						Parkiate API
// @version					1.0
// @description				Parking reservation platform API
//
// @host						localhost:8080
// @BasePath					/api/v1
//
// @securityDefinitions.apikey	BearerAuth
// @in							header
// @name						Authorization
// @description				Enter "Bearer {token}"
func main() {
	cfg, err := infrastructure.LoadConfig()
	if err != nil {
		log.Fatalf("failed to load configuration: %v", err)
	}

	logger := infrastructure.NewLogger()
	defer func() { _ = logger.Sync() }()

	logger.Infof("starting %s in %s mode", cfg.AppName, cfg.AppEnv)

	pool, queries := mustInitDB(cfg, logger)
	defer pool.Close()

	ctx := context.Background()
	tokenValidator, err := infrastructure.NewTokenValidator(ctx, cfg.AuthJWKSURL, cfg.AuthIssuer, cfg.AuthAudience)
	if err != nil {
		logger.Fatalf("failed to create token validator: %v", err)
	}

	driverRepo := identity_repo.NewPostgresDriverRepository(queries)
	provisionUC := identity_app.NewProvisionDriverUseCase(driverRepo)
	provisionAdapter := identity_handler.NewProvisionDriverAdapter(provisionUC)

	driverHandler := buildIdentityHandlers(queries, driverRepo)
	reservationRepo := booking_repo.NewPostgresReservationRepository(queries)
	parkingRepo, parkingHandler := buildParkingHandlers(queries, reservationRepo)
	reservationHandler := buildBookingHandlers(queries, parkingRepo, reservationRepo)
	paymentHandler := buildPaymentHandlers(queries, reservationRepo)

	router := setupRouter(cfg, tokenValidator, provisionAdapter, driverHandler, parkingHandler, reservationHandler, paymentHandler)

	addr := fmt.Sprintf(":%d", cfg.AppPort)
	logger.Infof("server listening on %s", addr)

	srv := &http.Server{
		Addr:    addr,
		Handler: router,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatalf("listen: %s\n", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Fatalf("server forced to shutdown: %v", err)
	}

	logger.Info("server exited")
}

func mustInitDB(cfg *infrastructure.Config, logger *infrastructure.Logger) (*pgxpool.Pool, *db.Queries) {
	pool, err := pgxpool.New(context.Background(), cfg.DSN())
	if err != nil {
		logger.Fatalf("failed to connect to database: %v", err)
	}
	if err := pool.Ping(context.Background()); err != nil {
		logger.Fatalf("failed to ping database: %v", err)
	}
	logger.Info("successfully connected to database")
	return pool, db.New(pool)
}

func buildIdentityHandlers(queries *db.Queries, driverRepo *identity_repo.PostgresDriverRepository) *identity_handler.DriverHandler {
	plateRepo := identity_repo.NewPostgresPlateRepository(queries)

	getMeUC := identity_app.NewGetMeUseCase(driverRepo)
	updateProfileUC := identity_app.NewUpdateDriverProfileUseCase(driverRepo)
	listVehiclesUC := identity_app.NewListVehiclesUseCase(plateRepo)
	createVehicleUC := identity_app.NewCreateVehicleUseCase(plateRepo)
	deleteVehicleUC := identity_app.NewDeleteVehicleUseCase(plateRepo)

	return identity_handler.NewDriverHandler(getMeUC, updateProfileUC, listVehiclesUC, createVehicleUC, deleteVehicleUC)
}

func buildParkingHandlers(queries *db.Queries, reservationRepo booking_domain.ReservationRepository) (parking_domain.ParkingRepository, *parking_handler.ParkingHandler) {
	repo := parking_repo.NewPostgresParkingRepository(queries)
	reservationVerifier := shared_adapter.NewReservationVerifier(reservationRepo)

	discoveryUC := parking_app.NewDiscoveryUseCase(repo)
	detailsUC := parking_app.NewDetailsUseCase(repo)
	timetableUC := parking_app.NewGetTimetableUseCase(repo)
	listRatingsUC := parking_app.NewListRatingsUseCase(repo)
	getRatingUC := parking_app.NewGetRatingUseCase(repo)
	createRatingUC := parking_app.NewCreateRatingUseCase(repo, reservationVerifier)

	handler := parking_handler.NewParkingHandler(discoveryUC, detailsUC, timetableUC, listRatingsUC, getRatingUC, createRatingUC)
	return repo, handler
}

func buildBookingHandlers(queries *db.Queries, parkingRepo parking_domain.ParkingRepository, reservationRepo *booking_repo.PostgresReservationRepository) *booking_handler.ReservationHandler {
	spotProvider := booking_repo.NewSpotProvider(parkingRepo)

	createUC := booking_app.NewCreateReservationUseCase(reservationRepo, spotProvider)
	listUC := booking_app.NewListReservationsUseCase(reservationRepo)
	getConfirmedUC := booking_app.NewGetConfirmedReservationUseCase(reservationRepo)
	extendUC := booking_app.NewExtendReservationUseCase(reservationRepo, spotProvider)
	endUC := booking_app.NewEndReservationUseCase(reservationRepo, spotProvider)
	cancelUC := booking_app.NewCancelReservationUseCase(reservationRepo)

	return booking_handler.NewReservationHandler(createUC, listUC, getConfirmedUC, extendUC, endUC, cancelUC)
}

func buildPaymentHandlers(queries *db.Queries, reservationRepo booking_domain.ReservationRepository) *payment_handler.PaymentHandler {
	paymentMethodRepo := payment_repo.NewPostgresPaymentMethodRepository(queries)
	paymentRepo := payment_repo.NewPostgresPaymentRepository(queries)
	reservationVerifier := shared_adapter.NewReservationVerifier(reservationRepo)

	listMethodsUC := payment_app.NewListPaymentMethodsUseCase(paymentMethodRepo)
	createMethodUC := payment_app.NewCreatePaymentMethodUseCase(paymentMethodRepo)
	deleteMethodUC := payment_app.NewDeletePaymentMethodUseCase(paymentMethodRepo)
	chargeUC := payment_app.NewChargePaymentUseCase(paymentRepo, reservationVerifier)

	return payment_handler.NewPaymentHandler(listMethodsUC, createMethodUC, deleteMethodUC, chargeUC)
}

func setupRouter(
	cfg *infrastructure.Config,
	tokenValidator *infrastructure.TokenValidator,
	provisioner middleware.DriverProvisioner,
	driverHandler *identity_handler.DriverHandler,
	parkingHandler *parking_handler.ParkingHandler,
	reservationHandler *booking_handler.ReservationHandler,
	paymentHandler *payment_handler.PaymentHandler,
) *gin.Engine {
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	router := gin.New()
	router.Use(gin.Recovery())

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := router.Group("/api/v1")
	api.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	registerParkingRoutes(api, parkingHandler)

	protected := api.Group("/")
	protected.Use(middleware.AuthMiddleware(tokenValidator, provisioner))

	// Driver-only routes: reservations, payments, driver profile
	driver := protected.Group("/")
	driver.Use(middleware.RequireRole("driver"))
	registerDriverRoutes(driver, driverHandler)
	registerReservationRoutes(driver, reservationHandler, parkingHandler)
	registerPaymentRoutes(driver, paymentHandler)

	// Admin-only routes
	admin := protected.Group("/admin")
	admin.Use(middleware.RequireRole("admin"))
	admin.GET("/stats", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "Welcome, Administrator"})
	})

	// Manager-only routes (future):
	// manager := protected.Group("/")
	// manager.Use(middleware.RequireRole("manager"))
	// - POST /parkings           → create a new parking facility
	// - PATCH /parkings/:id      → update own parking facility
	// - DELETE /parkings/:id     → deactivate own parking facility
	// - GET /parkings/:id/revenue → view revenue for own parking

	return router
}

func registerParkingRoutes(rg *gin.RouterGroup, h *parking_handler.ParkingHandler) {
	parkings := rg.Group("/parkings")
	parkings.GET("", h.List)
	parkings.GET("/pins", h.Pins)
	parkings.GET("/:parkingId", h.GetByID)
	parkings.GET("/:parkingId/spots", h.GetSpots)
	parkings.GET("/:parkingId/amenities", h.GetAmenities)
	parkings.GET("/:parkingId/timetable", h.GetTimetable)
	parkings.GET("/:parkingId/ratings", h.ListRatings)
}

func registerDriverRoutes(rg *gin.RouterGroup, h *identity_handler.DriverHandler) {
	drivers := rg.Group("/drivers/me")
	drivers.GET("", h.Me)
	drivers.PATCH("", h.UpdateProfile)
	drivers.GET("/vehicles", h.ListVehicles)
	drivers.POST("/vehicles", h.CreateVehicle)
	drivers.DELETE("/vehicles/:plate", h.DeleteVehicle)
}

func registerReservationRoutes(rg *gin.RouterGroup, rh *booking_handler.ReservationHandler, ph *parking_handler.ParkingHandler) {
	reservations := rg.Group("/reservations")
	reservations.GET("", rh.List)
	reservations.POST("", rh.Create)
	reservations.GET("/confirmed", rh.GetConfirmed)
	reservations.PATCH("/:id/extend", rh.Extend)
	reservations.PATCH("/:id/end", rh.End)
	reservations.DELETE("/:id", rh.Cancel)
	reservations.GET("/:reservationId/rating", ph.GetRating)
	reservations.POST("/:reservationId/rating", ph.CreateRating)
}

func registerPaymentRoutes(rg *gin.RouterGroup, h *payment_handler.PaymentHandler) {
	payments := rg.Group("/payments")
	payments.GET("/methods", h.ListMethods)
	payments.POST("/methods", h.CreateMethod)
	payments.DELETE("/methods/:id", h.DeleteMethod)
	payments.POST("/charge", h.Charge)
}
