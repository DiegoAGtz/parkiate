package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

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
	"github.com/diegoagtz/parking/shared/infrastructure"
	"github.com/diegoagtz/parking/shared/middleware"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "github.com/diegoagtz/parking/api/docs"
)

// @title           Parkiate API
// @version         1.0
// @description     Parking reservation platform API
//
// @host            localhost:8080
// @BasePath        /api/v1
//
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Enter "Bearer {token}"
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

	jwtProvider := infrastructure.NewJWTProvider(cfg.JWTSecret)

	authHandler, driverHandler := buildIdentityHandlers(queries, jwtProvider)
	reservationRepo := booking_repo.NewPostgresReservationRepository(queries)
	parkingRepo, parkingHandler := buildParkingHandlers(queries, reservationRepo)
	reservationHandler := buildBookingHandlers(queries, parkingRepo, reservationRepo)
	paymentHandler := buildPaymentHandlers(queries, reservationRepo)

	router := setupRouter(cfg, jwtProvider, authHandler, driverHandler, parkingHandler, reservationHandler, paymentHandler)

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

func buildIdentityHandlers(queries *db.Queries, jwtProvider *infrastructure.JWTProvider) (*identity_handler.AuthHandler, *identity_handler.DriverHandler) {
	userRepo := identity_repo.NewPostgresUserRepository(queries)
	driverRepo := identity_repo.NewPostgresDriverRepository(queries)
	plateRepo := identity_repo.NewPostgresPlateRepository(queries)

	signInUC := identity_app.NewLoginUseCase(userRepo, driverRepo, jwtProvider)
	signUpUC := identity_app.NewSignupUseCase(userRepo, driverRepo, jwtProvider)
	googleSignInUC := identity_app.NewGoogleSignInUseCase()
	appleSignInUC := identity_app.NewAppleSignInUseCase()
	refreshTokenUC := identity_app.NewRefreshTokenUseCase(jwtProvider)
	signOutUC := identity_app.NewSignOutUseCase()

	getMeUC := identity_app.NewGetMeUseCase(driverRepo)
	updateProfileUC := identity_app.NewUpdateDriverProfileUseCase(driverRepo)
	listVehiclesUC := identity_app.NewListVehiclesUseCase(plateRepo)
	createVehicleUC := identity_app.NewCreateVehicleUseCase(plateRepo)
	deleteVehicleUC := identity_app.NewDeleteVehicleUseCase(plateRepo)

	auth := identity_handler.NewAuthHandler(signInUC, signUpUC, googleSignInUC, appleSignInUC, refreshTokenUC, signOutUC)
	driver := identity_handler.NewDriverHandler(getMeUC, updateProfileUC, listVehiclesUC, createVehicleUC, deleteVehicleUC)
	return auth, driver
}

func buildParkingHandlers(queries *db.Queries, reservationRepo booking_domain.ReservationRepository) (parking_domain.ParkingRepository, *parking_handler.ParkingHandler) {
	repo := parking_repo.NewPostgresParkingRepository(queries)
	reservationVerifier := parking_repo.NewReservationVerifier(reservationRepo)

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
	reservationVerifier := payment_repo.NewReservationVerifier(reservationRepo)

	listMethodsUC := payment_app.NewListPaymentMethodsUseCase(paymentMethodRepo)
	createMethodUC := payment_app.NewCreatePaymentMethodUseCase(paymentMethodRepo)
	deleteMethodUC := payment_app.NewDeletePaymentMethodUseCase(paymentMethodRepo)
	chargeUC := payment_app.NewChargePaymentUseCase(paymentRepo, reservationVerifier)

	return payment_handler.NewPaymentHandler(listMethodsUC, createMethodUC, deleteMethodUC, chargeUC)
}

func setupRouter(
	cfg *infrastructure.Config,
	jwtProvider *infrastructure.JWTProvider,
	authHandler *identity_handler.AuthHandler,
	driverHandler *identity_handler.DriverHandler,
	parkingHandler *parking_handler.ParkingHandler,
	reservationHandler *booking_handler.ReservationHandler,
	paymentHandler *payment_handler.PaymentHandler,
) *gin.Engine {
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	router := gin.Default()

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := router.Group("/api/v1")
	api.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	registerAuthRoutes(api, authHandler)
	registerParkingRoutes(api, parkingHandler)

	protected := api.Group("/")
	protected.Use(middleware.AuthMiddleware(jwtProvider))
	registerProtectedAuthRoutes(protected, authHandler)
	registerDriverRoutes(protected, driverHandler)
	registerReservationRoutes(protected, reservationHandler, parkingHandler)
	registerPaymentRoutes(protected, paymentHandler)

	return router
}

func registerAuthRoutes(rg *gin.RouterGroup, h *identity_handler.AuthHandler) {
	auth := rg.Group("/auth")
	auth.POST("/signin/email", h.SignIn)
	auth.POST("/signin/google", h.GoogleSignIn)
	auth.POST("/signin/apple", h.AppleSignIn)
	auth.POST("/signup/email", h.SignUp)
	auth.POST("/refresh", h.RefreshToken)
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

func registerProtectedAuthRoutes(rg *gin.RouterGroup, h *identity_handler.AuthHandler) {
	rg.POST("/auth/signout", h.SignOut)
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
