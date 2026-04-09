# Keycloak Integration Fixes Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Fix security gaps, configuration errors, and missing features identified in the Keycloak integration code review.

**Architecture:** Changes span three layers: Docker infrastructure config (`docker-compose.yml`), Keycloak realm JSON (`keycloak/import/`), and Go middleware/routing (`shared/`, `cmd/api/`). A manual Keycloak UI step is required for the Email OTP flow, followed by a realm export.

**Tech Stack:** Docker Compose, Keycloak 24.x, Go (Gin), `golang-jwt/v5`, `keyfunc/v3`.

---

### Task 1: Fix docker-compose.yml (Env Vars Cleanup)

**Files:**
- Modify: `docker-compose.yml`

- [ ] **Step 1: Replace deprecated Keycloak admin env vars**

In `docker-compose.yml`, replace the `keycloak` service environment block:

```yaml
  keycloak:
    image: quay.io/keycloak/keycloak:24.0.0
    command: start-dev --import-realm
    environment:
      KC_BOOTSTRAP_ADMIN_USERNAME: admin
      KC_BOOTSTRAP_ADMIN_PASSWORD: admin
      KC_HTTP_ENABLED: "true"
      KC_HOSTNAME_STRICT: "false"
      KC_HOSTNAME_URL: http://localhost:8081
      KC_HEALTH_ENABLED: "true"
    ports:
      - "8081:8080"
    volumes:
      - ./keycloak/import:/opt/keycloak/data/import
    depends_on:
      - db
```

Changes from current:
- `KEYCLOAK_ADMIN` → `KC_BOOTSTRAP_ADMIN_USERNAME`
- `KEYCLOAK_ADMIN_PASSWORD` → `KC_BOOTSTRAP_ADMIN_PASSWORD`

- [ ] **Step 2: Remove legacy JWT env vars and add AUTH_* vars to app service**

In `docker-compose.yml`, update the `app` service environment block:

```yaml
  app:
    container_name: ${APP_NAME:-parkiate_app}
    build:
      context: .
      target: ${APP_ENV:-development}
    environment:
      DB_USER: ${DB_USER:-parkiate}
      DB_PASSWORD: ${DB_PASSWORD:-parkiate_secret}
      DB_NAME: ${DB_NAME:-parkiate}
      DB_HOST: db
      DB_PORT: 5432
      APP_ENV: ${APP_ENV:-development}
      APP_NAME: ${APP_NAME:-parkiate}
      APP_PORT: ${PORT:-8080}
      AUTH_JWKS_URL: http://keycloak:8080/realms/parkiate/protocol/openid-connect/certs
      AUTH_ISSUER: http://localhost:8081/realms/parkiate
      AUTH_AUDIENCE: parkiate-api
    ports:
      - "${PORT:-8080}:${PORT:-8080}"
    volumes:
      - .:/app
    depends_on:
      db:
        condition: service_healthy
```

Changes from current:
- Removed `JWT_SECRET` and `JWT_EXPIRATION` (legacy, no longer used).
- Added `AUTH_JWKS_URL` pointing to `keycloak:8080` (Docker-internal hostname).
- Added `AUTH_ISSUER` using `localhost:8081` (this is what Keycloak stamps in the `iss` claim, since `KC_HOSTNAME_URL` is `http://localhost:8081`).
- Added `AUTH_AUDIENCE` as `parkiate-api`.

- [ ] **Step 3: Verify docker-compose is valid**

Run: `docker compose config --quiet`
Expected: No output (exit code 0, no syntax errors).

- [ ] **Step 4: Commit**

```bash
git add docker-compose.yml
git commit -m "fix: update keycloak env vars and add AUTH config to app service

Replace deprecated KEYCLOAK_ADMIN with KC_BOOTSTRAP_ADMIN_USERNAME,
remove unused JWT_SECRET/JWT_EXPIRATION, and add AUTH_JWKS_URL/ISSUER/AUDIENCE
pointing to docker-internal keycloak hostname."
```

---

### Task 2: Fix `context.Background()` in JWT Validation

**Files:**
- Modify: `shared/infrastructure/jwt.go`

- [ ] **Step 1: Update `ValidateToken` to accept a context parameter**

Modify the `ValidateToken` method signature and replace `context.Background()` with the caller-provided context:

```go
// ValidateToken parses and validates a JWT, returning the extracted claims.
func (v *TokenValidator) ValidateToken(ctx context.Context, tokenStr string) (*TokenClaims, error) {
	opts := []jwt.ParserOption{
		jwt.WithValidMethods([]string{"RS256", "ES256"}),
	}
	if v.issuer != "" {
		opts = append(opts, jwt.WithIssuer(v.issuer))
	}
	if v.audience != "" {
		opts = append(opts, jwt.WithAudience(v.audience))
	}

	token, err := jwt.Parse(tokenStr, v.jwks.KeyfuncCtx(ctx), opts...)
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrExpiredToken
		}
		return nil, fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return nil, ErrInvalidToken
	}

	sub, _ := claims.GetSubject()
	if sub == "" {
		return nil, fmt.Errorf("%w: missing sub claim", ErrInvalidToken)
	}

	email, _ := claims["email"].(string)
	name, _ := claims["name"].(string)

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

- [ ] **Step 2: Update the caller in auth middleware**

In `shared/middleware/auth.go`, update the `ValidateToken` call to pass the request context:

```go
claims, err := validator.ValidateToken(c.Request.Context(), parts[1])
```

This is the only caller of `ValidateToken`.

- [ ] **Step 3: Run tests to verify nothing is broken**

Run: `go test ./shared/... -race -v`
Expected: All tests pass.

- [ ] **Step 4: Commit**

```bash
git add shared/infrastructure/jwt.go shared/middleware/auth.go
git commit -m "fix: pass request context to JWKS key lookup

ValidateToken now accepts a context parameter instead of using
context.Background(), so JWKS refreshes respect request cancellation
and timeouts."
```

---

### Task 3: Add `realm_access.roles` to Dev Token Generator

The `cmd/devtoken/main.go` tool generates JWTs for local testing, but it does not include `realm_access.roles`. Since RBAC now depends on these claims, dev tokens must include them.

**Files:**
- Modify: `cmd/devtoken/main.go`

- [ ] **Step 1: Add `--roles` flag and include `realm_access` in claims**

Add a roles flag after the existing flags:

```go
roles := flag.String("roles", "driver", "Comma-separated realm roles (e.g. driver,admin)")
```

Add the `strings` import to the import block:

```go
import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)
```

After the existing claims block (after `claims["name"]`), add:

```go
	if *roles != "" {
		roleList := strings.Split(*roles, ",")
		claims["realm_access"] = map[string]interface{}{
			"roles": roleList,
		}
	}
```

- [ ] **Step 2: Update the usage message**

Update the usage `Fprintln` calls to include the new flag:

```go
	if *sub == "" {
		fmt.Fprintln(os.Stderr, "Usage: devtoken --sub <external_auth_id> [--email <email>] [--name <name>] [--roles <roles>] [--exp <duration>]")
		fmt.Fprintln(os.Stderr, "       devtoken --serve-jwks")
		fmt.Fprintln(os.Stderr, "\nExamples:")
		fmt.Fprintln(os.Stderr, "  devtoken --sub seed-diego-001 --name 'Diego Aguilar' --email diego@parkiate.com --roles driver")
		fmt.Fprintln(os.Stderr, "  devtoken --sub admin-001 --roles admin,driver")
		fmt.Fprintln(os.Stderr, "  devtoken --serve-jwks")
		os.Exit(1)
	}
```

- [ ] **Step 3: Build and verify**

Run: `go build ./cmd/devtoken`
Expected: Build succeeds with exit code 0.

- [ ] **Step 4: Commit**

```bash
git add cmd/devtoken/main.go
git commit -m "feat: add --roles flag to devtoken for RBAC testing

Dev tokens now include realm_access.roles in the JWT payload,
defaulting to 'driver'. Supports comma-separated roles."
```

---

### Task 4: Enforce `RequireRole("driver")` on Protected Routes

**Files:**
- Modify: `cmd/api/main.go`
- Modify: `shared/middleware/rbac_test.go`

- [ ] **Step 1: Add test case for driver role requirement**

Add a test case to `shared/middleware/rbac_test.go` to verify a `driver`-specific check works:

```go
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
```

Insert these two cases after the existing `"No roles in context"` case, before the closing `}` of the `tests` slice.

- [ ] **Step 2: Run tests to verify the new cases pass**

Run: `go test ./shared/middleware/ -run TestRequireRole -v`
Expected: All 5 test cases pass (the existing middleware already handles this correctly).

- [ ] **Step 3: Apply `RequireRole("driver")` to protected route groups**

In `cmd/api/main.go`, update the `setupRouter` function. Replace the current protected route registration:

```go
	protected := api.Group("/")
	protected.Use(middleware.AuthMiddleware(tokenValidator, provisionUC))
	registerDriverRoutes(protected, driverHandler)
	registerReservationRoutes(protected, reservationHandler, parkingHandler)
	registerPaymentRoutes(protected, paymentHandler)

	admin := protected.Group("/admin")
	admin.Use(middleware.RequireRole("admin"))
	admin.GET("/stats", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "Welcome, Administrator"})
	})
```

With:

```go
	protected := api.Group("/")
	protected.Use(middleware.AuthMiddleware(tokenValidator, provisionUC))

	// Driver-only routes: reservations, payments, driver profile
	driver := protected.Group("/")
	driver.Use(middleware.RequireRole("driver"))
	registerDriverRoutes(driver, driverHandler)
	registerReservationRoutes(driver, reservationHandler, parkingHandler)
	registerPaymentRoutes(driver, paymentHandler)

	// Admin-only routes
	admin := protected.Group("/admin")
	admin.Use(middleware.RequireRole("admin"))
	admin.GET("/stats", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "Welcome, Administrator"})
	})
```

- [ ] **Step 4: Verify the app builds**

Run: `go build ./cmd/api`
Expected: Build succeeds with exit code 0.

- [ ] **Step 5: Commit**

```bash
git add cmd/api/main.go shared/middleware/rbac_test.go
git commit -m "feat: enforce driver role on reservation, payment, and profile routes

Only users with the 'driver' Keycloak role can access driver-specific
endpoints. Admin and manager roles are now properly separated."
```

---

### Task 5: Fix Realm JSON (Mappers, Audience, Disable ROPC)

**Files:**
- Modify: `keycloak/import/parkiate-realm.json`

- [ ] **Step 1: Update realm JSON with audience mapper and disable ROPC**

Replace the entire contents of `keycloak/import/parkiate-realm.json` with:

```json
{
  "id": "parkiate",
  "realm": "parkiate",
  "enabled": true,
  "roles": {
    "realm": [
      { "name": "admin", "description": "System-wide configuration and platform management" },
      { "name": "manager", "description": "Manages own parking facilities, spots, and revenue" },
      { "name": "driver", "description": "Discovers parkings, books spots, manages profile" }
    ]
  },
  "defaultRoles": ["driver"],
  "clients": [
    {
      "clientId": "parkiate-api",
      "bearerOnly": true,
      "enabled": true,
      "standardFlowEnabled": false,
      "directAccessGrantsEnabled": false,
      "protocolMappers": [
        {
          "name": "audience-mapper",
          "protocol": "openid-connect",
          "protocolMapper": "oidc-audience-mapper",
          "config": {
            "included.client.audience": "parkiate-api",
            "id.token.claim": "false",
            "access.token.claim": "true"
          }
        }
      ]
    },
    {
      "clientId": "parkiate-flutter",
      "publicClient": true,
      "enabled": true,
      "redirectUris": ["com.parkiate.app://*"],
      "webOrigins": ["*"],
      "standardFlowEnabled": true,
      "directAccessGrantsEnabled": false,
      "protocolMappers": [
        {
          "name": "realm-roles-mapper",
          "protocol": "openid-connect",
          "protocolMapper": "oidc-usermodel-realm-role-mapper",
          "config": {
            "claim.name": "realm_access.roles",
            "jsonType.label": "String",
            "multivalued": "true",
            "id.token.claim": "true",
            "access.token.claim": "true",
            "userinfo.token.claim": "true"
          }
        },
        {
          "name": "audience-mapper",
          "protocol": "openid-connect",
          "protocolMapper": "oidc-audience-mapper",
          "config": {
            "included.client.audience": "parkiate-api",
            "id.token.claim": "false",
            "access.token.claim": "true"
          }
        }
      ]
    },
    {
      "clientId": "parkiate-angular",
      "publicClient": true,
      "enabled": true,
      "redirectUris": ["http://localhost:4200/*"],
      "webOrigins": ["http://localhost:4200"],
      "standardFlowEnabled": true,
      "directAccessGrantsEnabled": false,
      "protocolMappers": [
        {
          "name": "realm-roles-mapper",
          "protocol": "openid-connect",
          "protocolMapper": "oidc-usermodel-realm-role-mapper",
          "config": {
            "claim.name": "realm_access.roles",
            "jsonType.label": "String",
            "multivalued": "true",
            "id.token.claim": "true",
            "access.token.claim": "true",
            "userinfo.token.claim": "true"
          }
        },
        {
          "name": "audience-mapper",
          "protocol": "openid-connect",
          "protocolMapper": "oidc-audience-mapper",
          "config": {
            "included.client.audience": "parkiate-api",
            "id.token.claim": "false",
            "access.token.claim": "true"
          }
        }
      ]
    }
  ]
}
```

Key changes from current:
- Added `"defaultRoles": ["driver"]` so new users get the `driver` role automatically.
- Added role descriptions.
- Added `audience-mapper` to all three clients so `aud` claim includes `parkiate-api`.
- Added `realm-roles-mapper` to `parkiate-flutter` and `parkiate-angular` to guarantee `realm_access.roles` appears in the ID token.
- Set `directAccessGrantsEnabled: false` on both public clients (disables ROPC grant).

- [ ] **Step 2: Commit**

```bash
git add keycloak/import/parkiate-realm.json
git commit -m "fix: add audience/role mappers and disable ROPC in realm config

Add audience-mapper to all clients so aud claim matches parkiate-api.
Add realm-roles-mapper to public clients for ID token role visibility.
Disable directAccessGrantsEnabled (ROPC) on public clients.
Set default role to driver for new registrations."
```

---

### Task 6: Configure Email OTP Flow in Keycloak (Manual)

This task must be performed manually via the Keycloak Admin UI. The resulting configuration will be captured in Task 7 via a realm export.

**Prerequisites:** Run `task infra:up` and wait for Keycloak to start. Access the Admin Console at `http://localhost:8081`.

- [ ] **Step 1: Log in to Keycloak Admin Console**

1. Open `http://localhost:8081` in a browser.
2. Click **Administration Console**.
3. Log in with `admin` / `admin`.
4. Select the **parkiate** realm from the dropdown (top-left).

- [ ] **Step 2: Configure SMTP Server (Mailpit)**

1. Go to **Realm settings** → **Email** tab.
2. Fill in:
   - **From:** `auth@parkiate.com`
   - **Host:** `mailpit`
   - **Port:** `1025`
   - **Enable SSL:** OFF
   - **Enable StartTLS:** OFF
   - **Enable Authentication:** OFF
3. Click **Test connection** to verify. (Check Mailpit at `http://localhost:8025` to see the test email.)
4. Click **Save**.

- [ ] **Step 3: Create the Email OTP Authentication Flow**

1. Go to **Authentication** → **Flows** tab.
2. Click **Create flow**.
3. Fill in:
   - **Name:** `browser-email-otp`
   - **Description:** `Browser flow with Email OTP as primary authentication`
   - **Top level flow type:** `basic-flow`
4. Click **Create**.

- [ ] **Step 4: Add Execution Steps to the Flow**

1. In the newly created `browser-email-otp` flow, click **Add step**.
2. Search and add: **Cookie** → set requirement to **Alternative**.
3. Click **Add step** again.
4. Search and add: **Kerberos** → set requirement to **Disabled** (or skip adding it).
5. Click **Add sub-flow**.
   - **Name:** `email-otp-or-password`
   - **Flow type:** `basic-flow`
   - Set requirement to **Alternative**.
6. Inside the `email-otp-or-password` sub-flow:
   - Click **Add step** → search **Username Form** → set to **Required**. (This presents the email/username input.)
   - Click **Add sub-flow**:
     - **Name:** `auth-method-choice`
     - **Flow type:** `basic-flow`
     - Set requirement to **Required**.
   - Inside `auth-method-choice`:
     - Click **Add step** → search **Email OTP** → set to **Alternative**.
     - Click **Add step** → search **Password** → set to **Alternative**.

The final flow structure should look like:

```
browser-email-otp
├── Cookie                      [Alternative]
└── email-otp-or-password       [Alternative]  (sub-flow)
    ├── Username Form           [Required]
    └── auth-method-choice      [Required]     (sub-flow)
        ├── Email OTP           [Alternative]
        └── Password            [Alternative]
```

- [ ] **Step 5: Bind the Flow to the Browser Login**

1. Go to **Authentication** → **Flows** tab.
2. In the top-right dropdown (or the bindings section), click the **Action menu (⋮)** next to `browser-email-otp` and select **Bind flow**.
3. Set **Browser flow** binding to: `browser-email-otp`.
4. Alternatively: Go to **Authentication** → **Bindings** tab → set **Browser flow** to `browser-email-otp` → **Save**.

- [ ] **Step 6: Test the Flow**

1. Open an incognito/private browser window.
2. Navigate to: `http://localhost:8081/realms/parkiate/account/`
3. You should see a login page asking for email/username.
4. Enter a test user's email, then verify you're presented with the Email OTP option.
5. Check `http://localhost:8025` (Mailpit UI) for the OTP email.
6. Enter the OTP to complete login.

---

### Task 7: Export Realm and Replace Import File

After completing Task 6, export the fully configured realm from Keycloak.

**Files:**
- Modify: `keycloak/import/parkiate-realm.json`

- [ ] **Step 1: Export the realm via Admin Console**

1. In the Keycloak Admin Console, select the **parkiate** realm.
2. Go to **Realm settings** → **Action** menu (top-right) → **Partial export**.
3. Enable:
   - **Export groups and roles:** ON
   - **Export clients:** ON
4. Click **Export**.
5. A JSON file will be downloaded (e.g., `realm-export-parkiate.json`).

- [ ] **Step 2: Replace the import file**

Copy the exported file to replace the current realm import:

```bash
cp ~/Downloads/realm-export-parkiate.json keycloak/import/parkiate-realm.json
```

(Adjust the source path to wherever your browser saved the download.)

- [ ] **Step 3: Verify re-import works**

Destroy and recreate the Keycloak container to test the import:

```bash
docker compose rm -sf keycloak
docker compose up -d keycloak
```

Wait ~30 seconds for Keycloak to start. Then verify:
1. Open `http://localhost:8081` → Admin Console → `admin`/`admin`.
2. Select the `parkiate` realm.
3. Go to **Authentication** → **Flows** → confirm `browser-email-otp` exists.
4. Go to **Realm settings** → **Email** → confirm SMTP is configured.
5. Go to **Clients** → `parkiate-flutter` → **Client scopes** → confirm audience mapper is present.

- [ ] **Step 4: Commit**

```bash
git add keycloak/import/parkiate-realm.json
git commit -m "chore: replace realm import with full Keycloak export

Includes Email OTP browser flow, SMTP configuration for Mailpit,
audience and role mappers, and ROPC disabled on public clients."
```

---

### Task 8: Document Future Manager Routes

**Files:**
- Modify: `cmd/api/main.go` (comment only)

- [ ] **Step 1: Add a documented placeholder group for manager routes**

In `cmd/api/main.go`, inside `setupRouter`, add the following comment block after the `admin` group (after the `admin.GET("/stats", ...)` line):

```go
	// Manager-only routes (future):
	// manager := protected.Group("/")
	// manager.Use(middleware.RequireRole("manager"))
	// - POST /parkings           → create a new parking facility
	// - PATCH /parkings/:id      → update own parking facility
	// - DELETE /parkings/:id     → deactivate own parking facility
	// - GET /parkings/:id/revenue → view revenue for own parking
```

- [ ] **Step 2: Commit**

```bash
git add cmd/api/main.go
git commit -m "docs: document planned manager-only routes in setupRouter"
```
