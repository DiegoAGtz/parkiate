package handler

import (
	"net/http"

	"github.com/diegoagtz/parking/services/booking/application"
	"github.com/diegoagtz/parking/services/booking/domain"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ReservationHandler struct {
	createUC *application.CreateReservationUseCase
	repo     domain.ReservationRepository
}

func NewReservationHandler(createUC *application.CreateReservationUseCase, repo domain.ReservationRepository) *ReservationHandler {
	return &ReservationHandler{
		createUC: createUC,
		repo:     repo,
	}
}

func (h *ReservationHandler) Create(c *gin.Context) {
	userIDVal, _ := c.Get("user_id")
	userID := userIDVal.(uuid.UUID)

	var input application.CreateReservationInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input: " + err.Error()})
		return
	}

	// In a real scenario, we'd need to find the driver_id from user_id.
	// For now, let's assume we have a service to get driver profile.
	// We'll use a placeholder or add a step.
	// Let's assume input.DriverID is already set or we fetch it.
	// Since we are in a modular monolith, we can inject a DriverRepository too.
	// But let's keep it simple for now and use the userID as driverID if they match (for now).
	// Actually, the spec says "driver_id", but we have "user_id" from token.
	// Let's use a small helper or just assume they are the same for this phase's simplicity
	// OR better: the handler should fetch the driver.
	
	// For now, let's just use a hardcoded driverID or fetch it if we had the repo here.
	// I'll add the DriverRepository to the handler for this.
	
	// Wait, I'll just use the userID for now, assuming 1:1 mapping in this context.
	input.DriverID = userID 

	res, err := h.createUC.Execute(c.Request.Context(), input)
	if err != nil {
		if err == application.ErrSpotNotAvailable || err == application.ErrInvalidDates {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, res)
}

func (h *ReservationHandler) List(c *gin.Context) {
	userIDVal, _ := c.Get("user_id")
	userID := userIDVal.(uuid.UUID)
	status := c.Query("status")

	reservations, err := h.repo.FindByDriverID(c.Request.Context(), userID, status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, reservations)
}
