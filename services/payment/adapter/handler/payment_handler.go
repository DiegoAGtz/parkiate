package handler

import (
	"net/http"

	"github.com/diegoagtz/parking/services/payment/domain"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type PaymentHandler struct {
	repo domain.PaymentRepository
}

func NewPaymentHandler(repo domain.PaymentRepository) *PaymentHandler {
	return &PaymentHandler{repo: repo}
}

func (h *PaymentHandler) ListMethods(c *gin.Context) {
	userIDVal, _ := c.Get("user_id")
	userID := userIDVal.(uuid.UUID)

	// Simplified: assuming driver_id == user_id for now or link needed
	methods, err := h.repo.FindByDriverID(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, methods)
}

func (h *PaymentHandler) CreateMethod(c *gin.Context) {
	userIDVal, _ := c.Get("user_id")
	userID := userIDVal.(uuid.UUID)

	var input struct {
		Type          string `json:"type" validate:"required"`
		ProviderToken string `json:"provider_token" validate:"required"`
		LastFour      string `json:"last_four"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input: " + err.Error()})
		return
	}

	var lastFour *string
	if input.LastFour != "" {
		lf := input.LastFour
		lastFour = &lf
	}

	method := &domain.PaymentMethod{
		ID:            uuid.New(),
		DriverID:      userID,
		Type:          domain.PaymentMethodType(input.Type),
		ProviderToken: input.ProviderToken,
		LastFour:      lastFour,
		IsDefault:     false,
	}

	if err := h.repo.Create(c.Request.Context(), method); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, method)
}
