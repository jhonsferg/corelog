package authtoken

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type Claims struct {
	UserID uuid.UUID `json:"sub"`
	Role   string    `json:"role"`
	jwt.RegisteredClaims
}

var ErrInvalidToken = errors.New("authtoken: invalid or expired token")

// Generate issues a token without an associated session. Login tokens use GenerateWithSession.
func Generate(secret string, ttl time.Duration, userID uuid.UUID, role string) (string, error) {
	return GenerateWithSession(secret, ttl, userID, role, uuid.Nil)
}

// GenerateWithSession issues a token tied to a session (jti). The middleware can revoke it.
func GenerateWithSession(secret string, ttl time.Duration, userID uuid.UUID, role string, sessionID uuid.UUID) (string, error) {
	claims := Claims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        sessionIDClaim(sessionID),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(ttl)),
			Issuer:    "corelog-api",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// SessionID returns the session of the token, or uuid.Nil if the token has no session.
func (c *Claims) SessionID() uuid.UUID {
	id, err := uuid.Parse(c.ID)
	if err != nil {
		return uuid.Nil
	}
	return id
}

func sessionIDClaim(id uuid.UUID) string {
	if id == uuid.Nil {
		return ""
	}
	return id.String()
}

// Parse verifies an access token. ES256 tokens are checked by the registered asymmetric verifier; every other
// token is checked as HS256 with secret, exactly as before asymmetric keys existed.
func Parse(secret, tokenString string) (*Claims, error) {
	return ParseContext(context.Background(), secret, tokenString)
}

// ParseContext is Parse with a context that bounds the JWKS lookup of ES256 tokens.
func ParseContext(ctx context.Context, secret, tokenString string) (*Claims, error) {
	if tokenAlg(tokenString) == AlgES256 {
		v := asymmetric.Load()
		if v == nil {
			return nil, ErrInvalidToken
		}
		return v.Verify(ctx, tokenString)
	}

	claims := &Claims{}

	token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidToken
		}
		return []byte(secret), nil
	})
	if errors.Is(err, jwt.ErrTokenExpired) && !errors.Is(err, jwt.ErrTokenSignatureInvalid) {
		// Still an invalid token; the second error tells the middleware that a refresh can help.
		return nil, fmt.Errorf("%w: %w", ErrInvalidToken, ErrTokenExpired)
	}
	if err != nil || !token.Valid {
		return nil, ErrInvalidToken
	}

	return claims, nil
}
