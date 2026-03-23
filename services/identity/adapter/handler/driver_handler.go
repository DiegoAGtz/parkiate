package handler

import (
	"net/http"

	"github.com/diegoagtz/parking/services/identity/domain"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type DriverHandler struct {
	driverRepo domain.DriverRepositoryWithPreferences
	plateRepo  domain.PlateRepository
}

func NewDriverHandler(driverRepo domain.DriverRepositoryWithPreferences, plateRepo domain.PlateRepository) *DriverHandler {
	return &DriverHandler{
		driverRepo: driverRepo,
		plateRepo:  plateRepo,
	}
}

func (h *DriverHandler) GetPlates(c *gin.Context) {
	userIDVal, _ := c.Get("user_id")
	userID := userIDVal.(uuid.UUID)

	plates, err := h.plateRepo.FindByDriverID(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, plates)
}

func (h *DriverHandler) CreatePlate(c *gin.Context) {
	userIDVal, _ := c.Get("user_id")
	userID := userIDVal.(uuid.UUID)

	var input struct {
		PlateNumber string `json:"plate_number" validate:"required"`
		IsDefault   bool   `json:"is_default"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input: " + err.Error()})
		return
	}

	plate := &domain.Plate{
		ID:          uuid.New(),
		DriverID:    userID,
		PlateNumber: input.PlateNumber,
		IsDefault:   input.IsDefault,
	}

	if err := h.plateRepo.Create(c.Request.Context(), plate); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, plate)
}

func (h *DriverHandler) UpdatePreferences(c *gin.Context) {
	userIDVal, _ := c.Get("user_id")
	userID := userIDVal.(uuid.UUID)

	var input struct {
		NotificationsEnabled bool `json:"notifications_enabled"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input: " + err.Error()})
		return
	}

	if err := h.driverRepo.UpdatePreferences(c.Request.Context(), userID, input.NotificationsEnabled); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true})
}
