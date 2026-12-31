package domain

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// SlugLength is the number of characters of a room slug.
const SlugLength = 12

// slugAlphabet is the RFC 4648 base32 alphabet in lower case: 32 symbols, so a byte masked with 31 is uniform.
const slugAlphabet = "abcdefghijklmnopqrstuvwxyz234567"

var slugPattern = regexp.MustCompile(`^[a-z2-7]{12}$`)

// NewSlug draws a slug from r. Callers pass crypto/rand.Reader.
func NewSlug(r io.Reader) (string, error) {
	buf := make([]byte, SlugLength)
	if _, err := io.ReadFull(r, buf); err != nil {
		return "", fmt.Errorf("draw slug: %w", err)
	}
	out := make([]byte, SlugLength)
	for i, b := range buf {
		out[i] = slugAlphabet[b&31]
	}
	return string(out), nil
}

// ValidSlug reports whether s has the shape of a generated slug. Lookups are case-insensitive: callers lower-case s.
func ValidSlug(s string) bool { return slugPattern.MatchString(s) }

// MaxPasscodeFailures and PasscodeLockDuration bound the guessing of a room passcode.
const (
	MaxPasscodeFailures  = 5
	PasscodeLockDuration = 10 * time.Minute
)

// ValidPasscode checks the shape of a new passcode: 4 to 32 characters without surrounding spaces.
func ValidPasscode(p string) error {
	if p != strings.TrimSpace(p) || len(p) < 4 || len(p) > 32 {
		return InvalidInput("El código de acceso debe tener entre 4 y 32 caracteres")
	}
	return nil
}

// HashPasscode returns the bcrypt hash of a passcode.
func HashPasscode(passcode string) (string, error) {
	h, err := bcrypt.GenerateFromPassword([]byte(passcode), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("hash passcode: %w", err)
	}
	return string(h), nil
}

// MatchPasscode reports whether passcode matches hash.
func MatchPasscode(hash, passcode string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(passcode)) == nil
}

// NewTicket draws a one-time ticket of 32 random bytes, encoded as URL-safe base64 without padding.
func NewTicket(r io.Reader) (string, error) {
	buf := make([]byte, 32)
	if _, err := io.ReadFull(r, buf); err != nil {
		return "", fmt.Errorf("draw ticket: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// HashTicket returns the SHA-256 hash in hex that is stored in place of a ticket. Tickets are random, so a fast hash is
// enough: the stored value cannot be used to recover them.
func HashTicket(ticket string) string {
	sum := sha256.Sum256([]byte(ticket))
	return hex.EncodeToString(sum[:])
}
