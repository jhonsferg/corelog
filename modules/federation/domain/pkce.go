package domain

import (
	"crypto/sha256"
	"encoding/base64"
)

// NewCodeVerifier returns a PKCE code verifier (RFC 7636): 43 characters of random base64url.
func NewCodeVerifier() (string, error) { return NewToken() }

// CodeChallengeS256 returns the S256 code challenge of a verifier.
func CodeChallengeS256(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}
