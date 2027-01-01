// Package domain holds the git integration rules: connections to GitHub or GitLab, webhook signature checks, the
// issue key scanner and the reduction of provider payloads to the references that can link an issue.
package domain

import (
	"crypto/rand"
	"encoding/hex"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/platform/apperror"
)

// Provider is the repository host that sends the webhooks of a connection.
type Provider string

const (
	ProviderGitHub Provider = "github"
	ProviderGitLab Provider = "gitlab"
)

// Limits.
const (
	MaxNameLen     = 120
	MaxRefLen      = 200
	MaxTitleLen    = 200
	MaxURLLen      = 2000
	MaxDeliveryLen = 128
	secretBytes    = 32
)

// Connection links a project to the webhooks of one repository host. The signing secret never leaves the
// store except once, when the connection is created.
type Connection struct {
	ID        uuid.UUID
	ProjectID uuid.UUID
	Provider  Provider
	Name      string
	CreatedBy *uuid.UUID
	CreatedAt time.Time
}

// Errors. Connections the caller may not see, and webhooks with an unknown connection, are both reported as
// signature failures so the receiver does not reveal which ids exist.
var (
	ErrConnectionNotFound = apperror.WithCode(apperror.KindNotFound, "git.connection_not_found", "Conexion no encontrada")
	ErrIssueNotFound      = apperror.WithCode(apperror.KindNotFound, "git.issue_not_found", "Incidencia no encontrada")
	ErrInvalidProvider    = apperror.WithCode(apperror.KindValidation, "git.invalid_provider", "El proveedor debe ser github o gitlab")
	ErrInvalidName        = apperror.WithCode(apperror.KindValidation, "git.invalid_name", "El nombre de la conexion no es valido")
	ErrInvalidSignature   = apperror.WithCode(apperror.KindUnauthorized, "git.invalid_signature", "Firma del webhook no valida")
	ErrInvalidDelivery    = apperror.WithCode(apperror.KindValidation, "git.invalid_delivery", "Falta el identificador de la entrega")
	ErrInvalidPayload     = apperror.WithCode(apperror.KindValidation, "git.invalid_payload", "El cuerpo del webhook no es valido")
)

// ParseProvider validates a provider name.
func ParseProvider(raw string) (Provider, error) {
	switch Provider(raw) {
	case ProviderGitHub, ProviderGitLab:
		return Provider(raw), nil
	default:
		return "", ErrInvalidProvider
	}
}

// ValidateName trims the name and checks its length.
func ValidateName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	if name == "" || utf8.RuneCountInString(name) > MaxNameLen {
		return "", ErrInvalidName
	}
	return name, nil
}

// ValidateDelivery checks the delivery identifier sent by the provider.
func ValidateDelivery(raw string) (string, error) {
	id := strings.TrimSpace(raw)
	if id == "" || len(id) > MaxDeliveryLen {
		return "", ErrInvalidDelivery
	}
	return id, nil
}

// NewSecret returns a random signing secret (64 hex characters). It is shown once, when the connection is created.
func NewSecret() (string, error) {
	buf := make([]byte, secretBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

// Clip shortens text to max runes, without the surrounding blanks.
func Clip(text string, limit int) string {
	text = strings.TrimSpace(text)
	if utf8.RuneCountInString(text) <= limit {
		return text
	}
	runes := []rune(text)
	return string(runes[:limit])
}

// FirstLine returns the first line of a commit message, clipped for storage.
func FirstLine(message string) string {
	line, _, _ := strings.Cut(message, "\n")
	return Clip(line, MaxTitleLen)
}
