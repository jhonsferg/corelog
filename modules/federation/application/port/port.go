// Package port declares what the federated sign-in needs from the outside. The user, legal and platform modules
// are reached only through these ports; cmd/internal/app supplies the adapters.
package port

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/federation/domain"
)

// ProviderClient is one configured identity provider (an OAuth 2.0 client with PKCE, and OpenID Connect where the
// provider issues ID tokens).
type ProviderClient interface {
	// AuthURL returns the URL the browser is sent to, carrying the state, the nonce and the PKCE challenge.
	AuthURL(state, nonce, challenge string) (string, error)
	// Exchange trades the authorization code for tokens, verifies them (signature, issuer, audience, expiry and
	// the nonce where the provider issues an ID token) and returns the profile the provider vouches for.
	Exchange(ctx context.Context, code, verifier, nonce string) (domain.Profile, error)
}

// PendingPayload is the data kept with a single-use record. Fields are used by the kind that needs them.
type PendingPayload struct {
	Provider domain.Provider `json:"provider,omitempty"`
	// state: nonce, PKCE verifier, the validated redirect, the digest of the browser binding cookie and, for a
	// link, the signed-in user.
	Nonce       string     `json:"nonce,omitempty"`
	Verifier    string     `json:"verifier,omitempty"`
	RedirectTo  string     `json:"redirect_to,omitempty"`
	BindingHash string     `json:"binding_hash,omitempty"`
	LinkUserID  *uuid.UUID `json:"link_user_id,omitempty"`
	// signup: the verified profile that the new account will take.
	Subject       string `json:"subject,omitempty"`
	Email         string `json:"email,omitempty"`
	EmailVerified bool   `json:"email_verified,omitempty"`
	FirstName     string `json:"first_name,omitempty"`
	LastName      string `json:"last_name,omitempty"`
	// challenge: the user who must pass the second factor and the challenge of the second factor port.
	UserID      *uuid.UUID `json:"user_id,omitempty"`
	ChallengeID *uuid.UUID `json:"challenge_id,omitempty"`
}

// PendingRecord is a single-use record. Only the digest of its token is stored.
type PendingRecord struct {
	Kind      domain.PendingKind
	TokenHash string
	Payload   PendingPayload
	ExpiresAt time.Time
}

// PendingStore persists the single-use records. Take deletes the record and reports it only when it existed and had
// not expired, so a record can be spent once even when two requests race.
type PendingStore interface {
	Put(ctx context.Context, rec PendingRecord) error
	Peek(ctx context.Context, kind domain.PendingKind, tokenHash string, now time.Time) (PendingRecord, bool, error)
	Take(ctx context.Context, kind domain.PendingKind, tokenHash string, now time.Time) (PendingRecord, bool, error)
	// PurgeExpired deletes the records that expired before now and returns how many it removed.
	PurgeExpired(ctx context.Context, now time.Time) (int64, error)
}

// IdentityStore persists the links between provider accounts and users.
type IdentityStore interface {
	Find(ctx context.Context, provider domain.Provider, subject string) (domain.Identity, bool, error)
	ListByUser(ctx context.Context, userID uuid.UUID) ([]domain.Identity, error)
	// Insert stores a link. It returns domain.ErrIdentityTaken when the provider account or the provider of the user
	// is already linked.
	Insert(ctx context.Context, identity domain.Identity) error
	// Delete removes the link of the user with the provider and reports whether one existed.
	Delete(ctx context.Context, userID uuid.UUID, provider domain.Provider) (bool, error)
}

// Account is the part of a user account the federated sign-in reads.
type Account struct {
	ID          uuid.UUID
	Email       string
	Active      bool
	HasPassword bool
}

// Phone is an optional phone number given at sign-up: a country code and the national number.
type Phone struct {
	Country string
	Number  string
}

// NewAccount is the account created by a first sign-in through a provider. Names, phone and locale are validated
// by the adapter with the rules of the user module.
type NewAccount struct {
	FirstName     string
	LastName      string
	Email         string
	Phone         *Phone
	Locale        string
	EmailVerified bool
}

// Accounts is the narrow port to the user module.
type Accounts interface {
	FindByEmail(ctx context.Context, email string) (Account, bool, error)
	Get(ctx context.Context, id uuid.UUID) (Account, bool, error)
	// Create stores a new account without a password. It returns domain.ErrAccountExists when the email is taken,
	// also when two sign-ups race for it.
	Create(ctx context.Context, in NewAccount) (uuid.UUID, error)
	RecordLogin(ctx context.Context, id uuid.UUID, at time.Time) error
}

// ConsentRef names an accepted legal document version.
type ConsentRef struct {
	Slug    string
	Version int
}

// ConsentMeta is the evidence stored with consents.
type ConsentMeta struct {
	Source    string
	IP        string
	UserAgent string
}

// Consents is the narrow port to the legal module.
type Consents interface {
	Validate(ctx context.Context, refs []ConsentRef) error
	Record(ctx context.Context, userID uuid.UUID, refs []ConsentRef, meta ConsentMeta) error
}

// SecondFactor is the narrow port to the TOTP second factor of the user module.
type SecondFactor interface {
	IsEnabled(ctx context.Context, userID uuid.UUID) (bool, error)
	// StartChallenge opens a login challenge and returns its id and expiry.
	StartChallenge(ctx context.Context, userID uuid.UUID) (uuid.UUID, time.Time, error)
	// CompleteChallenge checks a TOTP code or a recovery code; it returns an error when the challenge is not usable.
	CompleteChallenge(ctx context.Context, challengeID, userID uuid.UUID, code, recoveryCode string) error
}

// SessionMeta describes the client of a session.
type SessionMeta struct {
	UserAgent string
	IP        string
}

// SessionTokens are the credentials of a session: the bearer token and the refresh cookie value.
type SessionTokens struct {
	UserID        uuid.UUID
	AccessToken   string
	ExpiresIn     int64
	RefreshToken  string
	RefreshMaxAge int
}

// Sessions opens the session of a user who has been verified by a provider (and the second factor when it applies).
type Sessions interface {
	// OpenedSince reports whether the active session of the user was opened at or after since.
	OpenedSince(ctx context.Context, userID, sessionID uuid.UUID, since time.Time) (bool, error)
	Open(ctx context.Context, userID uuid.UUID, meta SessionMeta) (SessionTokens, error)
}
