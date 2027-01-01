package app

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jmoiron/sqlx"

	"github.com/jhonsferg/corelog/modules/federation"
	fedhttp "github.com/jhonsferg/corelog/modules/federation/adapter/in/http"
	fedpostgres "github.com/jhonsferg/corelog/modules/federation/adapter/out/postgres"
	fedproviders "github.com/jhonsferg/corelog/modules/federation/adapter/out/providers"
	fedport "github.com/jhonsferg/corelog/modules/federation/application/port"
	fedusecase "github.com/jhonsferg/corelog/modules/federation/application/usecase"
	feddomain "github.com/jhonsferg/corelog/modules/federation/domain"
	"github.com/jhonsferg/corelog/modules/legal"
	legalport "github.com/jhonsferg/corelog/modules/legal/application/port"
	legaldomain "github.com/jhonsferg/corelog/modules/legal/domain"
	"github.com/jhonsferg/corelog/modules/user"
	userhttp "github.com/jhonsferg/corelog/modules/user/adapter/in/http"
	userpostgres "github.com/jhonsferg/corelog/modules/user/adapter/out/postgres"
	userport "github.com/jhonsferg/corelog/modules/user/application/port"
	userdomain "github.com/jhonsferg/corelog/modules/user/domain"
	"github.com/jhonsferg/corelog/platform/clock"
	"github.com/jhonsferg/corelog/platform/config"
	"github.com/jhonsferg/corelog/platform/database"
	"github.com/jhonsferg/corelog/platform/ratelimit"
)

// newFederationModule wires the optional sign-in with providers. Its ports are served by the user, legal and
// two-factor collaborators of the process; the pending records and identities live in its own tables.
func newFederationModule(cfg *config.Config, db *sqlx.DB, log *slog.Logger, users *user.Module, legalModule *legal.Module,
	twoFactor userport.TwoFactorService) *federation.Module {
	store := fedpostgres.NewStore(db)
	clk := clock.RealClock{}
	tp := trustedProxies(cfg, log)
	clientIP := func(r *http.Request) string { return tp.ClientIP(r) }

	accounts := federationAccounts{repo: userpostgres.NewUserRepository(db)}
	deps := fedusecase.Deps{
		Providers:       fedproviders.Build(cfg.Federation),
		PasswordEnabled: cfg.Federation.PasswordOn(),
		Pending:         store,
		Identities:      store,
		Accounts:        accounts,
		Consents:        federationConsents{legal: legalModule.Service},
		SecondFactor:    federationSecondFactor{svc: twoFactor},
		Sessions:        federationSessions{h: users.Handler, repo: userpostgres.NewSessionRepository(db)},
		Tx:              database.NewTxManager(db),
		Clock:           clk,
	}
	opts := fedhttp.Options{
		WebBase:      strings.TrimRight(cfg.Security.AppPublicURL, "/"),
		SecureCookie: cfg.Server.Env != "development",
		JWTSecret:    cfg.Auth.JWTSecret,
		ClientIP:     clientIP,
	}
	if cfg.LimitsEnabled() {
		s := cfg.Security
		opts.Limits = fedhttp.Limits{
			Start:     ratelimit.New(ratelimit.PerMinute(s.RateLimitLoginPerMin), clk),
			Callback:  ratelimit.New(ratelimit.PerMinute(s.RateLimitLoginPerMin), clk),
			Signup:    ratelimit.New(ratelimit.PerHour(s.RateLimitRegisterPerHour), clk),
			TwoFactor: ratelimit.New(ratelimit.PerMinute(s.RateLimitLoginPerMin), clk),
		}
	}
	return federation.NewModule(deps, federationSessionWriter{h: users.Handler}, opts)
}

// federationSessionWriter answers a federated sign-in with the cookies and the body of a password sign-in.
type federationSessionWriter struct{ h *userhttp.Handler }

var _ fedhttp.SessionWriter = federationSessionWriter{}

func (w federationSessionWriter) SetRefreshCookie(rw http.ResponseWriter, t fedport.SessionTokens) {
	w.h.SetFederatedRefreshCookie(rw, toUserTokens(t))
}

func (w federationSessionWriter) WriteSession(rw http.ResponseWriter, r *http.Request, t fedport.SessionTokens) error {
	return w.h.WriteFederatedSession(rw, r, t.UserID, toUserTokens(t))
}

func toUserTokens(t fedport.SessionTokens) userhttp.FederatedTokens {
	return userhttp.FederatedTokens{
		AccessToken:   t.AccessToken,
		ExpiresIn:     t.ExpiresIn,
		RefreshToken:  t.RefreshToken,
		RefreshMaxAge: t.RefreshMaxAge,
	}
}

// federationSessions opens the sessions of federated sign-ins with the user module, inside the caller's transaction.
type federationSessions struct {
	h    *userhttp.Handler
	repo *userpostgres.SessionRepository
}

func (s federationSessions) OpenedSince(ctx context.Context, userID, sessionID uuid.UUID, since time.Time) (bool, error) {
	active, err := s.repo.ListActive(ctx, userID, time.Now().UTC())
	if err != nil {
		return false, err
	}
	for _, session := range active {
		if session.ID == sessionID {
			return !session.CreatedAt.Before(since), nil
		}
	}
	return false, nil
}

func (s federationSessions) Open(ctx context.Context, userID uuid.UUID, meta fedport.SessionMeta) (fedport.SessionTokens, error) {
	t, err := s.h.OpenFederatedSession(ctx, userID, meta.UserAgent, meta.IP)
	if err != nil {
		return fedport.SessionTokens{}, err
	}
	return fedport.SessionTokens{
		UserID:        userID,
		AccessToken:   t.AccessToken,
		ExpiresIn:     t.ExpiresIn,
		RefreshToken:  t.RefreshToken,
		RefreshMaxAge: t.RefreshMaxAge,
	}, nil
}

// federationAccounts reads and creates user accounts for the federated sign-in, with the rules of the user module.
type federationAccounts struct{ repo *userpostgres.UserRepository }

var _ fedport.Accounts = federationAccounts{}

func toFedAccount(u *userdomain.User) fedport.Account {
	return fedport.Account{ID: u.ID, Email: u.Email, Active: u.IsActive(), HasPassword: u.HasPassword()}
}

func (a federationAccounts) FindByEmail(ctx context.Context, email string) (fedport.Account, bool, error) {
	u, err := a.repo.FindByEmail(ctx, email)
	if errors.Is(err, userdomain.ErrUserNotFound) {
		return fedport.Account{}, false, nil
	}
	if err != nil {
		return fedport.Account{}, false, err
	}
	return toFedAccount(u), true, nil
}

func (a federationAccounts) Get(ctx context.Context, id uuid.UUID) (fedport.Account, bool, error) {
	u, err := a.repo.FindByID(ctx, id)
	if errors.Is(err, userdomain.ErrUserNotFound) {
		return fedport.Account{}, false, nil
	}
	if err != nil {
		return fedport.Account{}, false, err
	}
	return toFedAccount(u), true, nil
}

// Create stores the account inside the transaction of the context. The first account ever becomes an admin, as in
// the registration. A duplicate email, also one that a racing sign-up stored first, answers ErrAccountExists.
func (a federationAccounts) Create(ctx context.Context, in fedport.NewAccount) (uuid.UUID, error) {
	first, last, err := userdomain.ParseNames(in.FirstName, in.LastName)
	if err != nil {
		return uuid.Nil, err
	}
	var phone *userdomain.Phone
	if in.Phone != nil {
		if phone, err = userdomain.NewPhone(in.Phone.Country, in.Phone.Number); err != nil {
			return uuid.Nil, err
		}
	}
	locale := in.Locale
	if locale == "" {
		locale = userdomain.DefaultLocale
	}
	if err := userdomain.ValidateLocale(locale); err != nil {
		return uuid.Nil, err
	}
	count, err := a.repo.Count(ctx)
	if err != nil {
		return uuid.Nil, err
	}
	u, err := userdomain.NewFederatedUser(userdomain.JoinNames(first, last), in.Email, newAccountRole(count))
	if err != nil {
		return uuid.Nil, err
	}
	u.FirstName, u.LastName = first, last
	u.Phone = phone
	u.Locale = locale
	now := time.Now().UTC()
	u.CreatedAt, u.UpdatedAt = now, now
	if in.EmailVerified {
		u.EmailVerifiedAt = &now
	}
	if err := a.repo.Save(ctx, u); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "users_email_key" {
			return uuid.Nil, feddomain.ErrAccountExists
		}
		return uuid.Nil, err
	}
	return u.ID, nil
}

// newAccountRole is the role of an account created by a sign-up: the first account of the installation is an admin.
func newAccountRole(existing int) userdomain.Role {
	if existing == 0 {
		return userdomain.RoleAdmin
	}
	return userdomain.RoleUser
}

func (a federationAccounts) RecordLogin(ctx context.Context, id uuid.UUID, at time.Time) error {
	return a.repo.RecordLogin(ctx, id, at)
}

// federationConsents records the legal consents of a federated sign-up through the legal module.
type federationConsents struct{ legal legalport.Service }

var _ fedport.Consents = federationConsents{}

func federationRefs(in []fedport.ConsentRef) []legaldomain.Ref {
	out := make([]legaldomain.Ref, 0, len(in))
	for _, r := range in {
		out = append(out, legaldomain.Ref{Slug: legaldomain.Slug(r.Slug), Version: r.Version})
	}
	return out
}

func (c federationConsents) Validate(ctx context.Context, refs []fedport.ConsentRef) error {
	return c.legal.ValidateRequired(ctx, federationRefs(refs))
}

func (c federationConsents) Record(ctx context.Context, userID uuid.UUID, refs []fedport.ConsentRef, meta fedport.ConsentMeta) error {
	_, err := c.legal.Record(ctx, userID, legalport.RecordInput{
		Accepted: federationRefs(refs), Source: legaldomain.Source(meta.Source), IP: meta.IP, UserAgent: meta.UserAgent,
	})
	return err
}

// federationSecondFactor adapts the two-factor service of the user module.
type federationSecondFactor struct{ svc userport.TwoFactorService }

var _ fedport.SecondFactor = federationSecondFactor{}

func (s federationSecondFactor) IsEnabled(ctx context.Context, userID uuid.UUID) (bool, error) {
	return s.svc.IsEnabled(ctx, userID)
}

func (s federationSecondFactor) StartChallenge(ctx context.Context, userID uuid.UUID) (uuid.UUID, time.Time, error) {
	return s.svc.StartChallenge(ctx, userID)
}

func (s federationSecondFactor) CompleteChallenge(ctx context.Context, challengeID, userID uuid.UUID, code, recoveryCode string) error {
	_, err := s.svc.CompleteChallenge(ctx, challengeID, userID, userport.CompleteLoginInput{Code: code, RecoveryCode: recoveryCode})
	return err
}
