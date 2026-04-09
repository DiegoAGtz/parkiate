# Keycloak Integration Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace manual JWT verification with a self-hosted Keycloak IAM, supporting Email OTP (password-less) and Role-Based Access Control (RBAC).

**Architecture:** Keycloak acts as the Identity Provider (IdP). The Go backend validates JWTs using JWKS and extracts roles from the `realm_access` claim for RBAC.

**Tech Stack:** Keycloak, Go (Gin), Mailpit (Local SMTP).

---

### Task 1: Docker & Infrastructure Setup

**Files:**
- Modify: `docker-compose.yml`
- Modify: `shared/infrastructure/config.go`
- Modify: `.env.example`

- [ ] **Step 1: Add Keycloak and Mailpit to Docker Compose**

Update `docker-compose.yml` to include Keycloak and Mailpit.
```yaml
  keycloak:
    image: quay.io/keycloak/keycloak:24.0.0
    command: start-dev --import-realm
    environment:
      KC_BOOTSTRAP_ADMIN_USERNAME: admin
      KC_BOOTSTRAP_ADMIN_PASSWORD: admin
      KC_HTTP_ENABLED: "true"
      KC_HOSTNAME_STRICT: "false"
      KC_HEALTH_ENABLED: "true"
    ports:
      - "8081:8080"
    volumes:
      - ./keycloak/import:/opt/keycloak/data/import
    depends_on:
      - postgres

  mailpit:
    image: axllent/mailpit
    ports:
      - "1025:1025"
      - "8025:8025"
```

- [ ] **Step 2: Update configuration struct**

Modify `shared/infrastructure/config.go` to include Keycloak-related environment variables.
```go
type Config struct {
    // ... (existing fields)
    AuthJWKSURL  string `env:"AUTH_JWKS_URL" envDefault:"http://localhost:8081/realms/parkiate/protocol/openid-connect/certs"`
    AuthIssuer   string `env:"AUTH_ISSUER" envDefault:"http://localhost:8081/realms/parkiate"`
    AuthAudience string `env:"AUTH_AUDIENCE" envDefault:"parkiate-api"`
}
```

- [ ] **Step 3: Update .env.example**

Add the new environment variables to `.env.example`.

- [ ] **Step 4: Commit**

```bash
git add docker-compose.yml shared/infrastructure/config.go .env.example
git commit -m "chore: add keycloak and mailpit to infra"
```

---

### Task 2: Role-Aware JWT Validation

**Files:**
- Modify: `shared/infrastructure/jwt.go`

- [ ] **Step 1: Update TokenClaims to include Roles**

Modify `shared/infrastructure/jwt.go`:
```go
type TokenClaims struct {
    ExternalAuthID string
    Email          string
    Name           string
    Roles          []string
}
```

- [ ] **Step 2: Update ValidateToken to extract roles**

Extract the `roles` from the `realm_access` claim.
```go
func (v *TokenValidator) ValidateToken(tokenStr string) (*TokenClaims, error) {
    // ... (existing parsing and basic validation)
    
    claims, ok := token.Claims.(jwt.MapClaims)
    if !ok || !token.Valid {
        return nil, ErrInvalidToken
    }

    sub, _ := claims.GetSubject()
    email, _ := claims["email"].(string)
    name, _ := claims["name"].(string)

    // Extract Roles
    roles := []string{}
    if realmAccess, ok := claims["realm_access"].(map[string]interface{}); ok {
        if r, ok := realmAccess["roles"].([]interface{}); ok {
            for _, role := range r {
                if rs, ok := role.(string); ok {
                    roles = append(roles, rs)
                }
            }
        }
    }

    return &TokenClaims{
        ExternalAuthID: sub,
        Email:          email,
        Name:           name,
        Roles:          roles,
    }, nil
}
```

- [ ] **Step 3: Commit**

```bash
git add shared/infrastructure/jwt.go
git commit -m "feat: extract roles from keycloak jwt"
```

---

### Task 3: Auth Middleware Role Injection

**Files:**
- Modify: `shared/middleware/auth.go`

- [ ] **Step 1: Inject roles into context**

Modify `shared/middleware/auth.go` to store the roles in the Gin context.
```go
func AuthMiddleware(validator *infrastructure.TokenValidator, provisionUC *application.ProvisionDriverUseCase) gin.HandlerFunc {
    return func(c *gin.Context) {
        // ... (existing header extraction)
        
        claims, err := validator.ValidateToken(parts[1])
        if err != nil {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
            return
        }

        // ... (existing driver provisioning)

        c.Set("driver_id", driver.ID)
        c.Set("roles", claims.Roles) // NEW: store roles
        c.Next()
    }
}
```

- [ ] **Step 2: Commit**

```bash
git add shared/middleware/auth.go
git commit -m "feat: inject keycloak roles into gin context"
```

---

### Task 4: RBAC Middleware Helper

**Files:**
- Create: `shared/middleware/rbac.go`

- [ ] **Step 1: Implement RequireRole middleware**

```go
package middleware

import (
	"net/http"
	"github.com/gin-gonic/gin"
)

// RequireRole checks if the user has the specified role.
func RequireRole(allowedRole string) gin.HandlerFunc {
	return func(c *gin.Context) {
		roles, exists := c.Get("roles")
		if !exists {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "No roles found in context"})
			return
		}

		roleList, ok := roles.([]string)
		if !ok {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Invalid role data format"})
			return
		}

		for _, r := range roleList {
			if r == allowedRole {
				c.Next()
				return
			}
		}

		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Access denied: insufficient permissions"})
	}
}
```

- [ ] **Step 2: Commit**

```bash
git add shared/middleware/rbac.go
git commit -m "feat: implement RBAC middleware helper"
```

---

### Task 5: Apply RBAC to Routes

**Files:**
- Modify: `cmd/api/main.go`

- [ ] **Step 1: Create a protected admin group and demonstrate RBAC**

Modify `setupRouter` in `cmd/api/main.go`:
```go
func setupRouter(...) *gin.Engine {
    // ... (existing groups)
    
    protected := api.Group("/")
    protected.Use(middleware.AuthMiddleware(tokenValidator, provisionUC))
    
    // Admin-only group
    admin := protected.Group("/admin")
    admin.Use(middleware.RequireRole("admin"))
    admin.GET("/stats", func(c *gin.Context) {
        c.JSON(http.StatusOK, gin.H{"message": "Welcome, Administrator"})
    })

    // Manager-protected parking routes (if needed in the future)
    // parkings := protected.Group("/parkings")
    // parkings.POST("", middleware.RequireRole("manager"), parkingHandler.Create)
    
    registerDriverRoutes(protected, driverHandler)
    registerReservationRoutes(protected, reservationHandler, parkingHandler)
    registerPaymentRoutes(protected, paymentHandler)

    return router
}
```

- [ ] **Step 2: Commit**

```bash
git add cmd/api/main.go
git commit -m "feat: apply initial RBAC to admin routes"
```

---

### Task 6: Keycloak Realm Configuration (Dev)

**Files:**
- Create: `keycloak/import/parkiate-realm.json`

- [ ] **Step 1: Create a basic Realm JSON with Email OTP enabled**

```json
{
  "realm": "parkiate",
  "enabled": true,
  "roles": {
    "realm": [
      { "name": "admin" },
      { "name": "manager" },
      { "name": "driver" }
    ]
  },
  "clients": [
    {
      "clientId": "parkiate-api",
      "bearerOnly": true,
      "enabled": true
    },
    {
      "clientId": "parkiate-flutter",
      "publicClient": true,
      "redirectUris": ["com.parkiate.app://*"],
      "enabled": true
    }
  ],
  "smtpServer": {
    "host": "mailpit",
    "port": "1025",
    "from": "auth@parkiate.com"
  },
  "browserFlow": "browser-otp-flow"
}
```
*Note: This is a simplified example. A full export would be generated via the UI and saved here.*

- [ ] **Step 2: Commit**

```bash
git add keycloak/import/parkiate-realm.json
git commit -m "chore: add initial keycloak realm import"
```
