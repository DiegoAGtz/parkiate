# Parkiate Backend

Backend API for Parkiate, a parking reservation platform that connects drivers with parking facilities.

## Tech Stack

- **Go 1.26** with [Gin](https://github.com/gin-gonic/gin) web framework
- **PostgreSQL 18** with [pgx/v5](https://github.com/jackc/pgx) driver
- **SQLC** for typesafe SQL query generation
- **Keycloak** for authentication (JWT via JWKS)
- **Task** ([taskfile.dev](https://taskfile.dev)) as task runner
- **Docker Compose** for local development

## Architecture

Modular monolith with hexagonal (ports & adapters) design. Four bounded contexts:

| Context    | Path                 | Responsibility                       |
|------------|----------------------|--------------------------------------|
| Identity   | `services/identity/` | Drivers, vehicles, JWT auth          |
| Parking    | `services/parking/`  | Facility discovery, spots, ratings   |
| Booking    | `services/booking/`  | Reservation lifecycle, pricing       |
| Payment    | `services/payment/`  | Payment method tokens                |

Each context follows a three-layer layout:

```
services/{context}/
  domain/       # Entities, value objects, port interfaces
  application/  # Use cases
  adapter/
    handler/    # Gin HTTP handlers (inbound)
    repository/ # SQLC-backed repos (outbound)
```

## Prerequisites

- [Go 1.26+](https://go.dev/dl/)
- [Docker](https://docs.docker.com/get-docker/) and Docker Compose
- [Task](https://taskfile.dev/installation/)
- [golang-migrate](https://github.com/golang-migrate/migrate) CLI (for migration commands)
- [SQLC](https://docs.sqlc.dev/en/latest/overview/install.html) (for query codegen)
- [golangci-lint](https://golangci-lint.run/welcome/install/) (for linting)

## Getting Started

1. **Clone and configure:**

   ```bash
   git clone https://github.com/diegoagtz/parking.git
   cd parking
   cp .env.example .env
   ```

2. **Start everything (Docker + DB + migrations + build):**

   ```bash
   task init
   ```

   Or with seed data:

   ```bash
   task init:seeded
   ```

3. **Run the API with hot reload:**

   ```bash
   task dev:api
   ```

   The API will be available at `http://localhost:8080`.

4. **Swagger docs:**

   ```bash
   task swagger         # Generate Swagger docs
   task swagger:fmt     # Format Swagger annotations
   ```

   Browse the API docs at `http://localhost:8080/swagger/index.html`.

## Services

Docker Compose provides these services:

| Service  | Port(s)    | Description                          |
|----------|------------|--------------------------------------|
| db       | 5432       | PostgreSQL 18                        |
| app      | 8080       | API server (with hot reload via Air) |
| keycloak | 8081       | Identity provider (admin: admin/admin) |
| mailpit  | 8025, 1025 | Email testing (web UI + SMTP)        |

## Available Commands

All commands use [Task](https://taskfile.dev):

```bash
# Setup
task init              # Docker up, create DB, migrate, build
task init:seeded       # Same as init + seed data

# Development
task dev:api           # Start API with hot reload
task build             # Build binaries to bin/
task fmt               # Format code (gofmt)
task lint              # Run golangci-lint

# Testing
task test              # Unit tests with -race and coverage
task test:integration  # Integration tests (build tag: integration)

# Database
task sqlc              # Regenerate Go from SQL queries
task migrate:up        # Apply pending migrations
task migrate:down      # Rollback one migration
task migrate:create name=<name>  # Create new migration files
task db:seed           # Populate DB with dummy data
task db:cli            # Open psql shell

# Auth tokens
task token:driver      # Get a Bearer token for the default driver
task token:admin       # Get a Bearer token for the default admin
task token:manager     # Get a Bearer token for the default manager
task token USER=<email> PASS=<password>  # Custom user token

# Keycloak
task keycloak:reset    # Reset Keycloak (re-imports realm on next start)
```

Run a single test:

```bash
go test -run TestFunctionName ./services/booking/application/...
```

## Authentication

The API uses [Keycloak](https://www.keycloak.org/) as identity provider. Tokens are validated via JWKS (RS256).

### Default Users

| Role    | Email                  | Password     |
|---------|------------------------|--------------|
| Admin   | `admin@parkiate.dev`   | `admin123`   |
| Driver  | `driver@parkiate.dev`  | `driver123`  |
| Manager | `manager@parkiate.dev` | `manager123` |

### Getting a Token

Use the token tasks to get a Bearer token ready to use:

```bash
task token:driver    # outputs "Bearer eyJhbG..." and copies to clipboard
task token:admin
task token:manager
```

For a custom user:

```bash
task token USER=myuser@parkiate.dev PASS=mypassword
```

The token is printed to stdout and automatically copied to the clipboard (supports `pbcopy`, `xclip`, `xsel`, and `wl-copy`).

### Using the Token

Pass it in the `Authorization` header:

```bash
curl -H "Authorization: Bearer eyJhbG..." http://localhost:8080/api/v1/drivers/me
```

The Keycloak admin console is available at `http://localhost:8081` (credentials: `admin` / `admin`).

### Client Applications

Both Angular and Flutter apps are configured for OAuth 2.0 Authorization Code Flow (standard for SPAs and native apps).

#### Authorization Code Flow

```
1. User clicks "Login" in app
2. App redirects to Keycloak login page
3. User logs in
4. Keycloak redirects back to app with authorization code
5. App exchanges code for access_token and refresh_token
6. App stores tokens and uses access_token in Authorization header
```

#### Angular Setup

Install `angular-oauth2-oidc`:

```bash
npm install angular-oauth2-oidc
```

Configure in your `AppModule`:

```typescript
import { AuthModule } from 'angular-oauth2-oidc';

@NgModule({
  imports: [AuthModule.forRoot()],
  // ...
})
export class AppModule {}
```

Create an auth service:

```typescript
import { Injectable } from '@angular/core';
import { OAuthService } from 'angular-oauth2-oidc';

@Injectable({ providedIn: 'root' })
export class AuthService {
  constructor(private oauth: OAuthService) {
    this.oauth.config = {
      clientId: 'parkiate-angular',
      redirectUrl: window.location.origin + '/callback',
      issuer: 'http://localhost:8081/realms/parkiate',
      scope: 'openid profile email',
      responseType: 'code',
    };
    this.oauth.loadDiscoveryDocument();
  }

  login() {
    this.oauth.initLoginFlow();
  }

  logout() {
    this.oauth.logOut();
  }

  getToken(): string {
    return this.oauth.getAccessToken();
  }
}
```

Add to HTTP interceptor:

```typescript
import { Injectable } from '@angular/core';
import { HttpInterceptor, HttpRequest, HttpHandler, HttpEvent } from '@angular/common/http';
import { Observable } from 'rxjs';
import { AuthService } from './auth.service';

@Injectable()
export class AuthInterceptor implements HttpInterceptor {
  constructor(private auth: AuthService) {}

  intercept(req: HttpRequest<any>, next: HttpHandler): Observable<HttpEvent<any>> {
    const token = this.auth.getToken();
    if (token) {
      req = req.clone({
        setHeaders: { Authorization: `Bearer ${token}` }
      });
    }
    return next.handle(req);
  }
}
```

#### Flutter Setup

Add dependencies to `pubspec.yaml`:

```yaml
dependencies:
  flutter_appauth: ^6.0.0
  flutter_secure_storage: ^9.0.0
```

Create an auth service:

```dart
import 'package:flutter_appauth/flutter_appauth.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';

class AuthService {
  static const appAuth = FlutterAppAuth();
  static const storage = FlutterSecureStorage();

  static Future<bool> login() async {
    try {
      final result = await appAuth.authorizeAndExchangeCode(
        AuthorizationTokenRequest(
          'parkiate-flutter',
          'com.parkiate.app://callback',
          issuer: 'http://localhost:8081/realms/parkiate',
          scopes: ['openid', 'profile', 'email'],
          promptValues: ['login'],
        ),
      );

      if (result != null) {
        await storage.write(key: 'access_token', value: result.accessToken);
        await storage.write(key: 'refresh_token', value: result.refreshToken);
        return true;
      }
    } catch (e) {
      print('Login failed: $e');
    }
    return false;
  }

  static Future<String?> getToken() async {
    return await storage.read(key: 'access_token');
  }

  static Future<void> logout() async {
    await storage.delete(key: 'access_token');
    await storage.delete(key: 'refresh_token');
  }
}
```

Configure deep linking in `AndroidManifest.xml`:

```xml
<activity android:name=".MainActivity">
  <intent-filter>
    <action android:name="android.intent.action.VIEW" />
    <category android:name="android.intent.category.DEFAULT" />
    <category android:name="android.intent.category.BROWSABLE" />
    <data
      android:scheme="com.parkiate.app"
      android:host="callback" />
  </intent-filter>
</activity>
```

Use in HTTP requests (via a custom Dio interceptor or similar):

```dart
final token = await AuthService.getToken();
final dio = Dio();
dio.options.headers['Authorization'] = 'Bearer $token';
```

## Environment Variables

See `.env.example` for all available variables:

| Variable       | Default                  | Description                    |
|----------------|--------------------------|--------------------------------|
| `DB_USER`      | `parkiate`               | PostgreSQL user                |
| `DB_PASSWORD`  | `parkiate_secret`        | PostgreSQL password            |
| `DB_NAME`      | `parkiate`               | Database name                  |
| `DB_HOST`      | `localhost`              | Database host                  |
| `DB_PORT`      | `5432`                   | Database port                  |
| `DB_SSL_MODE`  | `disable`                | PostgreSQL SSL mode            |
| `APP_ENV`      | `development`            | Environment (development/production) |
| `APP_NAME`     | `parkiate`               | Application name               |
| `APP_PORT`     | `8080`                   | API server port                |
| `AUTH_JWKS_URL` | *(see .env.example)*    | Keycloak JWKS endpoint         |
| `AUTH_ISSUER`  | *(see .env.example)*     | Expected JWT issuer            |
| `AUTH_AUDIENCE`| `parkiate-api`           | Expected JWT audience          |

## Project Structure

```
cmd/
  api/           # API server entrypoint
  seed/          # Database seeder
  worker/        # Background worker
services/
  identity/      # Driver profiles, vehicles
  parking/       # Parking facilities, spots, ratings
  booking/       # Reservations
  payment/       # Payment methods
  shared/        # Shared DB layer (SQLC generated code)
shared/
  adapter/       # Cross-context adapters (ReservationVerifier)
  handler/       # Shared HTTP helpers (MustDriverID, ErrResp)
  infrastructure/# Config, logger, JWT
  middleware/    # Auth middleware
  types/         # Money, LatLng value objects
sqlc/            # SQL queries and SQLC config
migrations/      # Database migrations
keycloak/        # Keycloak realm import config
api/             # Swagger/OpenAPI types
```
