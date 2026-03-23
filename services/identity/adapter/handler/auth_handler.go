package handler

import (
	"net/http"

	"github.com/diegoagtz/parking/services/identity/application"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type AuthHandler struct {
	loginUseCase *application.LoginUseCase
	getMeUseCase *application.GetMeUseCase
}

func NewAuthHandler(loginUseCase *application.LoginUseCase, getMeUseCase *application.GetMeUseCase) *AuthHandler {
	return &AuthHandler{
		loginUseCase: loginUseCase,
		getMeUseCase: getMeUseCase,
	}
}

func (h *AuthHandler) Login(c *gin.Context) {
	var input application.LoginInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input: " + err.Error()})
		return
	}

	output, err := h.loginUseCase.Execute(c.Request.Context(), input)
	if err != nil {
		if err == application.ErrInvalidCredentials {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, output)
}

func (h *AuthHandler) Me(c *gin.Context) {
	userIDVal, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	userID, ok := userIDVal.(uuid.UUID)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "invalid user id in context"})
		return
	}

	driver, err := h.getMeUseCase.Execute(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, driver)
}
