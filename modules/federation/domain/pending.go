package domain

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"time"
)

// PendingKind is the purpose of a single-use pending record.
type PendingKind string

const (
	// PendingState is an authorization request waiting for the provider to call back.
	PendingState PendingKind = "state"
	// PendingSignup is a first sign-in through a provider waiting for the profile to be completed.
	PendingSignup PendingKind = "signup"
	// PendingChallenge is a sign-in that waits for the second factor.
	PendingChallenge PendingKind = "challenge"
)

// PendingTTL bounds how long any pending record, and therefore any authorization, may stay open.
const PendingTTL = 10 * time.Minute

// ReauthWindow is how recently a session must have been opened to link a provider, so a stolen long-lived
// session cannot add a way in that outlives it.
const ReauthWindow = 10 * time.Minute

// NewToken returns a random token of 256 bits, base64url encoded. It is what the browser or the provider sees;
// the store keeps only its digest.
func NewToken() (string, error) {
	var buf [32]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf[:]), nil
}

// HashToken returns the digest stored for a token.
func HashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
