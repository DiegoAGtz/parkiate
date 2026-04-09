# Design Specification: Keycloak Integration for Parkiate

**Date:** April 1, 2026
**Status:** Approved (Conceptual)
**Topic:** Identity & Access Management (IAM) with Keycloak

## 1. Objective
Replace the current manual JWT verification with a robust, self-hosted Keycloak IAM solution to handle authentication, registration, and role-based access control (RBAC).

## 2. Architecture Overview

### 2.1 Component Diagram
- **Keycloak (Self-Hosted):** The Identity Provider (IdP). Stores credentials, handles OIDC flows (Login, MFA, Password Reset), and manages Global Roles (`admin`, `manager`, `driver`).
- **Go Backend:** The Resource Server. Validates JWTs issued by Keycloak via JWKS and enforces RBAC.
- **Flutter App:** Client for "Drivers". Uses OIDC redirect for login.
- **Angular App:** Client for "Managers/Admins". Uses OIDC redirect for login.

### 2.2 Role Model (Global Roles)
1.  **`admin`:** System-wide configuration, platform-level settings, approving new parkings, and global statistics.
2.  **`manager`:** Can create/manage their own parking facilities, spots, and view their own revenue.
3.  **`driver`:** Can discover parkings, book spots, and manage their own profile/vehicles.

## 3. Data Flow

### 3.1 Authentication (Hybrid & Password-less)
- **Primary Flow (Email OTP):** 
    1. User enters their email on the Keycloak login page.
    2. Keycloak sends a 6-digit one-time password (OTP) to the user's email via SMTP.
    3. User enters the OTP on the Keycloak page to complete authentication.
- **Fallback Flow:** Users can choose to sign in with their traditional **Password** if they prefer or if email delivery fails.
- **Login:** Redirect to Keycloak (Custom Theme). Keycloak issues an OIDC JWT upon successful OTP/Password validation.
- **Session:** Managed by OIDC libraries in Flutter/Angular. Tokens are sent in the `Authorization: Bearer <token>` header to the Go API.

### 3.2 Registration & Onboarding
1.  User registers on the Keycloak-hosted page (Email, Password, Name).
2.  Keycloak redirects back to the app with a JWT.
3.  The app checks if a local profile exists via `GET /drivers/me`.
4.  If 404, the app shows the **Custom Onboarding UI** (e.g., Plate registration for Drivers).
5.  Onboarding data is sent to the Go API, which links it to the `sub` (External ID) from the JWT.

## 4. Technical Implementation details

### 4.1 Keycloak Configuration
- **Realm:** `parkiate`
- **Authentication Flow:** 
    - Configure a custom "Browser" flow that prioritizes "Email OTP" (Password-less).
    - Set up an **SMTP Server** (e.g., Mailpit for dev, SendGrid/SES for prod) in Keycloak for OTP delivery.
- **Clients:**
    - `parkiate-flutter`: Public client (PKCE enabled).
    - `parkiate-angular`: Public client (PKCE enabled).
    - `parkiate-api`: Bearer-only client (for backend validation).
- **Mappers:** Ensure `realm_access.roles` is included in the JWT.

### 4.2 Go Backend Updates
- **Middleware:** `AuthMiddleware` will be updated to:
    1. Validate the JWT signature using Keycloak's JWKS endpoint.
    2. Extract the `sub` claim (Internal `external_auth_id`).
    3. Extract the `realm_access.roles` and inject them into the Gin context (e.g., `c.Set("roles", claims.Roles)`).
- **Authorization Helpers:** Create a helper (e.g., `RequireRole(role string)`) to protect specific endpoints:
    - `POST /parkings` -> `RequireRole("manager")`
    - `GET /admin/stats` -> `RequireRole("admin")`

### 4.3 Database Schema
- The `users` and `drivers` tables will retain their current structure but the `external_auth_id` column will strictly store the Keycloak `sub` UUID.
- No password hashing or storage will occur in the Go database.

## 5. Security Considerations
- **HTTPS:** Mandatory for all traffic (Keycloak & API).
- **Token Validation:** Every request MUST validate the `iss` (Issuer) and `aud` (Audience) claims.
- **RBAC:** Roles are managed in Keycloak, but their application is enforced in the Go backend code to prevent "Insecure Direct Object Reference" (IDOR) or privilege escalation.

## 6. Testing Strategy
- **Unit Tests:** Mock the `TokenValidator` to test RBAC logic in handlers.
- **Integration Tests:** Use a temporary Keycloak container (Testcontainers) to verify the full OIDC handshake and JWKS validation.
