package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestRequireRole(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name           string
		userRoles      []string
		requiredRole   string
		expectedStatus int
	}{
		{
			name:           "User has required role",
			userRoles:      []string{"admin", "user"},
			requiredRole:   "admin",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "User does not have required role",
			userRoles:      []string{"user"},
			requiredRole:   "admin",
			expectedStatus: http.StatusForbidden,
		},
		{
			name:           "No roles in context",
			userRoles:      nil,
			requiredRole:   "admin",
			expectedStatus: http.StatusForbidden,
		},
		{
			name:           "Driver role grants access to driver-only routes",
			userRoles:      []string{"driver"},
			requiredRole:   "driver",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Admin without driver role is denied driver-only routes",
			userRoles:      []string{"admin"},
			requiredRole:   "driver",
			expectedStatus: http.StatusForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := gin.New()
			r.Use(func(c *gin.Context) {
				if tt.userRoles != nil {
					c.Set("roles", tt.userRoles)
				}
				c.Next()
			})
			r.GET("/test", RequireRole(tt.requiredRole), func(c *gin.Context) {
				c.Status(http.StatusOK)
			})

			w := httptest.NewRecorder()
			req, _ := http.NewRequest(http.MethodGet, "/test", nil)
			r.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}
