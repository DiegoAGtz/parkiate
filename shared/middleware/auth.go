package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/diegoagtz/parking/shared/infrastructure"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// DriverProvisioner resolves external auth claims to an internal driver identity.
type DriverProvisioner interface {
	Execute(ctx context.Context, input ProvisionDriverInput) (*ProvisionedDriver, error)
}

// ProvisionDriverInput holds the claims needed to provision a driver.
type ProvisionDriverInput struct {
	ExternalAuthID string
	Name           string
	Email          string
}

// ProvisionedDriver holds the result of provisioning.
type ProvisionedDriver struct {
	ID uuid.UUID
}

// AuthMiddleware validates external auth provider JWTs and resolves the caller to an internal driver ID.
// If the driver does not yet exist, it is auto-provisioned from the token claims.
func AuthMiddleware(validator *infrastructure.TokenValidator, provisioner DriverProvisioner) gin.HandlerFunc {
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

		claims, err := validator.ValidateToken(c.Request.Context(), parts[1])
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
			return
		}

		driver, err := provisioner.Execute(c.Request.Context(), ProvisionDriverInput{
			ExternalAuthID: claims.ExternalAuthID,
			Name:           claims.Name,
			Email:          claims.Email,
		})
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Failed to resolve driver identity"})
			return
		}

		c.Set("driver_id", driver.ID)
		c.Set("roles", claims.Roles)
		c.Next()
	}
}
