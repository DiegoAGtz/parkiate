package infrastructure

import (
	"context"
	"errors"
	"fmt"

	"github.com/MicahParks/keyfunc/v3"
	"github.com/golang-jwt/jwt/v5"
)

var (
	ErrInvalidToken = errors.New("invalid token")
	ErrExpiredToken = errors.New("expired token")
)

// TokenClaims holds the identity information extracted from an external auth provider's JWT.
type TokenClaims struct {
	ExternalAuthID string
	Email          string
	Name           string
	Roles          []string
}

// TokenValidator validates JWTs issued by an external auth provider using JWKS.
type TokenValidator struct {
	jwks     keyfunc.Keyfunc
	issuer   string
	audience string
}

// NewTokenValidator creates a validator that fetches the provider's JWKS keys.
// issuer and audience are optional — pass empty strings to skip those checks.
// The provided context controls the JWKS background refresh lifecycle.
func NewTokenValidator(ctx context.Context, jwksURL, issuer, audience string) (*TokenValidator, error) {
	jwks, err := keyfunc.NewDefaultCtx(ctx, []string{jwksURL})
	if err != nil {
		return nil, fmt.Errorf("failed to create JWKS keyfunc: %w", err)
	}
	return &TokenValidator{
		jwks:     jwks,
		issuer:   issuer,
		audience: audience,
	}, nil
}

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
