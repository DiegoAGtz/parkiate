package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// MustDriverID extracts the authenticated driver UUID from Gin context.
// Panics only if the auth middleware is missing (programming error).
func MustDriverID(c *gin.Context) uuid.UUID {
	return c.MustGet("driver_id").(uuid.UUID)
}

// ErrResp builds a standardized error response envelope.
func ErrResp(code, message string) gin.H {
	return gin.H{"error": gin.H{"code": code, "message": message}}
}
