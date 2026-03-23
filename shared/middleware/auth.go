package middleware

import (
	"net/http"
	"strings"

	"github.com/diegoagtz/parking/shared/infrastructure"
	"github.com/gin-gonic/gin"
)

// AuthMiddleware secures routes by validating JWT
func AuthMiddleware(jwtProvider *infrastructure.JWTProvider) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid authorization header format"})
			return
		}

		tokenStr := parts[1]
		userID, err := jwtProvider.ValidateToken(tokenStr)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
			return
		}

		// Store user_id in context for handlers to use
		c.Set("user_id", userID)
		c.Next()
	}
}
