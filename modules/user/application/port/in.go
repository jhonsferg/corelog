package port

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/user/domain"
)

// RegisterInput carries the identity of a new account. FirstName and LastName are the current fields;
// Name is the legacy single field, used only when FirstName is empty.
type RegisterInput struct {
	FirstName string
	LastName  string
	Name      string
	Email     string
	Password  string
	// PasswordConfirmation must equal Password exactly.
	PasswordConfirmation string
	Role                 domain.Role
	Phone                *PhoneChange
	Locale               string
	// Consents are the legal document versions accepted at registration; ConsentMeta is their evidence.
	Consents    []ConsentRef
	ConsentMeta ConsentMeta
}

type AuthenticateInput struct {
	Email    string
	Password string
}

// UpdateProfileInput is a partial update: nil fields are left unchanged.
type UpdateProfileInput struct {
	Name        *string
	FirstName   *string
	LastName    *string
	Phone       *PhoneChange
	Locale      *string
	Email       *string
	DisplayName *string
	JobTitle    *string
	Department  *string
	Timezone    *string
}

type ChangePasswordInput struct {
	CurrentPassword string
	NewPassword     string
	// NewPasswordConfirmation must equal NewPassword exactly.
	NewPasswordConfirmation string
}

type SearchFilter struct {
	Query  string
	TeamID *uuid.UUID
}

type SessionView struct {
	ID         string
	UserAgent  string
	CreatedAt  string
	LastSeenAt string
	Current    bool
}

type Service interface {
	// OpenSession records a new session on sign-in and returns its id.
	OpenSession(ctx context.Context, userID uuid.UUID, userAgent string, expiresAt time.Time) (uuid.UUID, error)
	ListSessions(ctx context.Context, userID, currentSessionID uuid.UUID) ([]SessionView, error)
	RevokeSession(ctx context.Context, userID, sessionID uuid.UUID) error
	RevokeOtherSessions(ctx context.Context, userID, currentSessionID uuid.UUID) error
	DeactivateAccount(ctx context.Context, userID uuid.UUID, password string) error
	// DeactivateRecentSession closes an account without a local password, from a session opened recently.
	DeactivateRecentSession(ctx context.Context, userID, sessionID uuid.UUID) error
	Register(ctx context.Context, in RegisterInput) (*domain.User, error)
	// Authenticate validates the credentials and records last_login_at on a successful sign-in.
	Authenticate(ctx context.Context, in AuthenticateInput) (*domain.User, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error)
	UpdateProfile(ctx context.Context, userID uuid.UUID, in UpdateProfileInput) (*domain.User, error)
	ChangePassword(ctx context.Context, userID uuid.UUID, in ChangePasswordInput) error
	SetTeam(ctx context.Context, userID uuid.UUID, teamID *uuid.UUID) (*domain.User, error)
	SearchTeammates(ctx context.Context, actorID uuid.UUID, query string) ([]*domain.User, error)
	// SearchInOrganization returns the organization members visible to the actor.
	// If the actor is not a member it returns domain.ErrNotOrganizationMember.
	SearchInOrganization(ctx context.Context, actorID, orgID uuid.UUID, query string) ([]*domain.User, error)
	Search(ctx context.Context, filter SearchFilter) ([]*domain.User, error)
	// CanViewMemberPhones reports whether the actor is an owner or admin of the organization, who may see
	// the phone numbers of its members.
	CanViewMemberPhones(ctx context.Context, actorID, orgID uuid.UUID) (bool, error)
	// RequestPhoneVerification sends a 6-digit code by SMS to the phone of the user.
	RequestPhoneVerification(ctx context.Context, userID uuid.UUID) (PhoneVerificationReceipt, error)
	// VerifyPhone checks the code and marks the phone as verified.
	VerifyPhone(ctx context.Context, userID uuid.UUID, code string) (*domain.User, error)
}
