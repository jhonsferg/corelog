// Package usecase runs the federated sign-in: the authorization request, the callback that verifies the provider
// answer, the first sign-up of a person, the second factor and the linking of identities to accounts.
package usecase

import (
	"context"
	"crypto/subtle"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/federation/application/port"
	"github.com/jhonsferg/corelog/modules/federation/domain"
	"github.com/jhonsferg/corelog/platform/clock"
	"github.com/jhonsferg/corelog/platform/database"
)

// SignupSource is the source stored with the consents given while signing up through a provider.
const SignupSource = "federated_signup"

// Deps are the collaborators of the service. Providers holds only the enabled providers.
type Deps struct {
	Providers       map[domain.Provider]port.ProviderClient
	PasswordEnabled bool
	Pending         port.PendingStore
	Identities      port.IdentityStore
	Accounts        port.Accounts
	// Consents and SecondFactor may be nil when the legal or the two-factor module is not wired.
	Consents     port.Consents
	SecondFactor port.SecondFactor
	Sessions     port.Sessions
	Tx           database.TxManager
	Clock        clock.Clock
}

// Service is the federated sign-in use case.
type Service struct{ d Deps }

// New returns the service.
func New(d Deps) *Service { return &Service{d: d} }

// ProviderInfo names an enabled provider.
type ProviderInfo struct {
	ID   domain.Provider
	Name string
}

// Meta reports whether password sign-in is on and which providers are enabled, in display order.
func (s *Service) Meta() (bool, []ProviderInfo) {
	var out []ProviderInfo
	for _, p := range domain.AllProviders {
		if _, ok := s.d.Providers[p]; ok {
			out = append(out, ProviderInfo{ID: p, Name: p.DisplayName()})
		}
	}
	return s.d.PasswordEnabled, out
}

func (s *Service) now() time.Time { return s.clock().Now().UTC() }

func (s *Service) clock() clock.Clock {
	if s.d.Clock == nil {
		return clock.RealClock{}
	}
	return s.d.Clock
}

func (s *Service) client(p domain.Provider) (port.ProviderClient, error) {
	c, ok := s.d.Providers[p]
	if !ok {
		return nil, domain.ErrProviderDisabled
	}
	return c, nil
}

// StartInput is an authorization request. LinkUserID is set when a signed-in user links the provider, with the
// session that asks in LinkSessionID.
type StartInput struct {
	Provider      domain.Provider
	RedirectTo    string
	LinkUserID    *uuid.UUID
	LinkSessionID uuid.UUID
}

// StartResult holds the URL of the provider and the binding token, which the browser keeps in a cookie.
type StartResult struct {
	URL     string
	Binding string
}

// Start records a single-use authorization request and returns the URL of the provider. The state is random and
// only its digest is stored; the binding token is random too and only its digest is stored, so a state alone is
// worth nothing without the cookie of the browser that started it.
func (s *Service) Start(ctx context.Context, in StartInput) (StartResult, error) {
	client, err := s.client(in.Provider)
	if err != nil {
		return StartResult{}, err
	}
	if in.LinkUserID != nil {
		recent, err := s.d.Sessions.OpenedSince(ctx, *in.LinkUserID, in.LinkSessionID, s.now().Add(-domain.ReauthWindow))
		if err != nil {
			return StartResult{}, err
		}
		if !recent {
			return StartResult{}, domain.ErrReauthRequired
		}
	}
	redirect, err := domain.SafeRedirect(in.RedirectTo)
	if err != nil {
		return StartResult{}, err
	}
	state, err := domain.NewToken()
	if err != nil {
		return StartResult{}, err
	}
	nonce, err := domain.NewToken()
	if err != nil {
		return StartResult{}, err
	}
	binding, err := domain.NewToken()
	if err != nil {
		return StartResult{}, err
	}
	verifier, err := domain.NewCodeVerifier()
	if err != nil {
		return StartResult{}, err
	}
	authURL, err := client.AuthURL(state, nonce, domain.CodeChallengeS256(verifier))
	if err != nil {
		return StartResult{}, domain.ErrSignInFailed
	}
	now := s.now()
	err = s.d.Pending.Put(ctx, port.PendingRecord{
		Kind:      domain.PendingState,
		TokenHash: domain.HashToken(state),
		Payload: port.PendingPayload{
			Provider:    in.Provider,
			Nonce:       nonce,
			Verifier:    verifier,
			RedirectTo:  redirect,
			BindingHash: domain.HashToken(binding),
			LinkUserID:  in.LinkUserID,
		},
		ExpiresAt: now.Add(domain.PendingTTL),
	})
	if err != nil {
		return StartResult{}, err
	}
	return StartResult{URL: authURL, Binding: binding}, nil
}

// Outcome says what the callback decided.
type Outcome int

const (
	// OutcomeSignedIn: the identity belongs to an active account without a second factor; the session is open.
	OutcomeSignedIn Outcome = iota + 1
	// OutcomeTwoFactorRequired: the account needs its second factor; Token is the challenge cookie value.
	OutcomeTwoFactorRequired
	// OutcomeSignupRequired: the person is new; Token is the sign-up cookie value.
	OutcomeSignupRequired
	// OutcomeLinked: the provider account now belongs to the signed-in user.
	OutcomeLinked
)

// CallbackInput is what the provider sent back, with the binding cookie of the browser.
type CallbackInput struct {
	Provider      domain.Provider
	State         string
	Code          string
	ProviderError string
	Binding       string
	Meta          port.SessionMeta
}

// CallbackResult is the decision of the callback. Linking tells the caller whether the flow was a link, so that it
// can send the browser to the profile instead of the sign-in page.
type CallbackResult struct {
	Outcome    Outcome
	Linking    bool
	RedirectTo string
	Session    port.SessionTokens
	Token      string
}

// Callback spends the state and verifies the answer of the provider. The state is spent even when the rest fails,
// so a replayed callback never works twice. The binding cookie must match, and the profile must pass the provider
// rules (verified email where required).
func (s *Service) Callback(ctx context.Context, in CallbackInput) (CallbackResult, error) {
	client, err := s.client(in.Provider)
	if err != nil {
		return CallbackResult{}, err
	}
	if in.State == "" {
		return CallbackResult{}, domain.ErrStateInvalid
	}
	now := s.now()
	rec, found, err := s.d.Pending.Take(ctx, domain.PendingState, domain.HashToken(in.State), now)
	if err != nil {
		return CallbackResult{}, err
	}
	if !found || rec.Payload.Provider != in.Provider {
		return CallbackResult{}, domain.ErrStateInvalid
	}
	res := CallbackResult{Linking: rec.Payload.LinkUserID != nil, RedirectTo: rec.Payload.RedirectTo}
	if in.Binding == "" || subtle.ConstantTimeCompare([]byte(domain.HashToken(in.Binding)), []byte(rec.Payload.BindingHash)) != 1 {
		return res, domain.ErrStateInvalid
	}
	if in.ProviderError != "" {
		return res, domain.ErrProviderDenied
	}
	if in.Code == "" {
		return res, domain.ErrSignInFailed
	}
	profile, err := client.Exchange(ctx, in.Code, rec.Payload.Verifier, rec.Payload.Nonce)
	if err != nil {
		return res, domain.ErrSignInFailed
	}
	if err := profile.Check(in.Provider); err != nil {
		return res, err
	}

	if res.Linking {
		if err := s.link(ctx, *rec.Payload.LinkUserID, in.Provider, profile); err != nil {
			return res, err
		}
		res.Outcome = OutcomeLinked
		return res, nil
	}

	identity, linked, err := s.d.Identities.Find(ctx, in.Provider, profile.Subject)
	if err != nil {
		return res, err
	}
	if linked {
		return s.signIn(ctx, identity.UserID, res, in.Meta, now)
	}

	// A person with no link is new. An account that already has the email is never linked automatically.
	if _, exists, err := s.d.Accounts.FindByEmail(ctx, profile.Email); err != nil {
		return res, err
	} else if exists {
		return res, domain.ErrAccountExists
	}
	token, err := domain.NewToken()
	if err != nil {
		return res, err
	}
	err = s.d.Pending.Put(ctx, port.PendingRecord{
		Kind:      domain.PendingSignup,
		TokenHash: domain.HashToken(token),
		Payload: port.PendingPayload{
			Provider:      in.Provider,
			Subject:       profile.Subject,
			Email:         domain.NormalizeEmail(profile.Email),
			EmailVerified: profile.EmailVerified,
			FirstName:     profile.FirstName,
			LastName:      profile.LastName,
		},
		ExpiresAt: now.Add(domain.PendingTTL),
	})
	if err != nil {
		return res, err
	}
	res.Outcome = OutcomeSignupRequired
	res.Token = token
	return res, nil
}

// link attaches the provider account to the signed-in user. Any refusal is the same link failure, so the reply does
// not say whether the provider account belongs to someone else.
func (s *Service) link(ctx context.Context, userID uuid.UUID, provider domain.Provider, profile domain.Profile) error {
	acct, ok, err := s.d.Accounts.Get(ctx, userID)
	if err != nil {
		return err
	}
	if !ok || !acct.Active {
		return domain.ErrLinkFailed
	}
	owned, err := s.d.Identities.ListByUser(ctx, userID)
	if err != nil {
		return err
	}
	for _, id := range owned {
		if id.Provider == provider {
			return domain.ErrLinkFailed
		}
	}
	if _, taken, err := s.d.Identities.Find(ctx, provider, profile.Subject); err != nil {
		return err
	} else if taken {
		return domain.ErrLinkFailed
	}
	err = s.d.Identities.Insert(ctx, domain.Identity{
		UserID:   userID,
		Provider: provider,
		Subject:  profile.Subject,
		Email:    domain.NormalizeEmail(profile.Email),
	})
	if errors.Is(err, domain.ErrIdentityTaken) {
		return domain.ErrLinkFailed
	}
	return err
}

// signIn decides for a linked identity: a deactivated account is refused; an account with a second factor gets a
// challenge; any other account gets a session.
func (s *Service) signIn(ctx context.Context, userID uuid.UUID, res CallbackResult, meta port.SessionMeta, now time.Time) (CallbackResult, error) {
	acct, ok, err := s.d.Accounts.Get(ctx, userID)
	if err != nil {
		return res, err
	}
	if !ok {
		return res, domain.ErrSignInFailed
	}
	if !acct.Active {
		return res, domain.ErrAccountDisabled
	}
	if s.d.SecondFactor != nil {
		enabled, err := s.d.SecondFactor.IsEnabled(ctx, userID)
		if err != nil {
			return res, err
		}
		if enabled {
			challengeID, expiresAt, err := s.d.SecondFactor.StartChallenge(ctx, userID)
			if err != nil {
				return res, err
			}
			token, err := domain.NewToken()
			if err != nil {
				return res, err
			}
			if limit := now.Add(domain.PendingTTL); expiresAt.After(limit) {
				expiresAt = limit
			}
			err = s.d.Pending.Put(ctx, port.PendingRecord{
				Kind:      domain.PendingChallenge,
				TokenHash: domain.HashToken(token),
				Payload:   port.PendingPayload{UserID: &userID, ChallengeID: &challengeID},
				ExpiresAt: expiresAt,
			})
			if err != nil {
				return res, err
			}
			res.Outcome = OutcomeTwoFactorRequired
			res.Token = token
			return res, nil
		}
	}
	if err := s.d.Accounts.RecordLogin(ctx, userID, now); err != nil {
		return res, err
	}
	sess, err := s.d.Sessions.Open(ctx, userID, meta)
	if err != nil {
		return res, err
	}
	res.Outcome = OutcomeSignedIn
	res.Session = sess
	return res, nil
}

// SignupView is what the sign-up form shows: the provider, the verified email and the names it suggests.
type SignupView struct {
	Provider  domain.Provider
	Email     string
	FirstName string
	LastName  string
}

// SignupProfile reads a pending sign-up without spending it.
func (s *Service) SignupProfile(ctx context.Context, token string) (SignupView, error) {
	rec, found, err := s.peekSignup(ctx, token)
	if err != nil {
		return SignupView{}, err
	}
	if !found {
		return SignupView{}, domain.ErrSignupExpired
	}
	return SignupView{
		Provider:  rec.Payload.Provider,
		Email:     rec.Payload.Email,
		FirstName: rec.Payload.FirstName,
		LastName:  rec.Payload.LastName,
	}, nil
}

// SignupInput is the profile the person completes after the first sign-in through a provider.
type SignupInput struct {
	Token     string
	FirstName string
	LastName  string
	Phone     *port.Phone
	Locale    string
	Consents  []port.ConsentRef
	// IP and UserAgent are the evidence of the consents; Meta the client of the session.
	IP        string
	UserAgent string
}

// SignupResult is the account created and the session opened for it.
type SignupResult struct {
	UserID  uuid.UUID
	Session port.SessionTokens
}

// CompleteSignup creates the account, its identity, its consents and its session in one transaction. The sign-up
// record is spent inside the same transaction, so a failure leaves it usable. A duplicate email (including two
// sign-ups racing for it) rolls everything back and answers ErrAccountExists.
func (s *Service) CompleteSignup(ctx context.Context, in SignupInput) (SignupResult, error) {
	rec, found, err := s.peekSignup(ctx, in.Token)
	if err != nil {
		return SignupResult{}, err
	}
	if !found {
		return SignupResult{}, domain.ErrSignupExpired
	}
	if s.d.Consents != nil {
		if err := s.d.Consents.Validate(ctx, in.Consents); err != nil {
			return SignupResult{}, err
		}
	}
	hash := domain.HashToken(in.Token)
	var result SignupResult
	err = s.d.Tx.InTx(ctx, func(ctx context.Context) error {
		now := s.now()
		if _, ok, err := s.d.Pending.Take(ctx, domain.PendingSignup, hash, now); err != nil {
			return err
		} else if !ok {
			return domain.ErrSignupExpired
		}
		userID, err := s.d.Accounts.Create(ctx, port.NewAccount{
			FirstName:     in.FirstName,
			LastName:      in.LastName,
			Email:         rec.Payload.Email,
			Phone:         in.Phone,
			Locale:        in.Locale,
			EmailVerified: rec.Payload.EmailVerified,
		})
		if err != nil {
			return err
		}
		if err := s.d.Identities.Insert(ctx, domain.Identity{
			UserID:   userID,
			Provider: rec.Payload.Provider,
			Subject:  rec.Payload.Subject,
			Email:    rec.Payload.Email,
		}); err != nil {
			return err
		}
		if s.d.Consents != nil && len(in.Consents) > 0 {
			meta := port.ConsentMeta{Source: SignupSource, IP: in.IP, UserAgent: in.UserAgent}
			if err := s.d.Consents.Record(ctx, userID, in.Consents, meta); err != nil {
				return err
			}
		}
		if err := s.d.Accounts.RecordLogin(ctx, userID, now); err != nil {
			return err
		}
		sess, err := s.d.Sessions.Open(ctx, userID, port.SessionMeta{UserAgent: in.UserAgent, IP: in.IP})
		if err != nil {
			return err
		}
		result = SignupResult{UserID: userID, Session: sess}
		return nil
	})
	if err != nil {
		return SignupResult{}, err
	}
	return result, nil
}

func (s *Service) peekSignup(ctx context.Context, token string) (port.PendingRecord, bool, error) {
	if token == "" {
		return port.PendingRecord{}, false, nil
	}
	return s.d.Pending.Peek(ctx, domain.PendingSignup, domain.HashToken(token), s.now())
}

// TwoFactorInput completes a sign-in that waits for its second factor.
type TwoFactorInput struct {
	Token        string
	Code         string
	RecoveryCode string
	Meta         port.SessionMeta
}

// CompleteTwoFactor checks the second factor of the challenge cookie and opens the session. The challenge cookie
// is spent only after the factor is accepted, so a mistyped code can be retried until the challenge expires.
func (s *Service) CompleteTwoFactor(ctx context.Context, in TwoFactorInput) (port.SessionTokens, error) {
	if in.Token == "" || s.d.SecondFactor == nil {
		return port.SessionTokens{}, domain.ErrChallengeExpired
	}
	hash := domain.HashToken(in.Token)
	now := s.now()
	rec, found, err := s.d.Pending.Peek(ctx, domain.PendingChallenge, hash, now)
	if err != nil {
		return port.SessionTokens{}, err
	}
	if !found || rec.Payload.UserID == nil || rec.Payload.ChallengeID == nil {
		return port.SessionTokens{}, domain.ErrChallengeExpired
	}
	userID := *rec.Payload.UserID
	if err := s.d.SecondFactor.CompleteChallenge(ctx, *rec.Payload.ChallengeID, userID, in.Code, in.RecoveryCode); err != nil {
		return port.SessionTokens{}, err
	}
	if _, ok, err := s.d.Pending.Take(ctx, domain.PendingChallenge, hash, now); err != nil {
		return port.SessionTokens{}, err
	} else if !ok {
		return port.SessionTokens{}, domain.ErrChallengeExpired
	}
	acct, ok, err := s.d.Accounts.Get(ctx, userID)
	if err != nil {
		return port.SessionTokens{}, err
	}
	if !ok {
		return port.SessionTokens{}, domain.ErrSignInFailed
	}
	if !acct.Active {
		return port.SessionTokens{}, domain.ErrAccountDisabled
	}
	if err := s.d.Accounts.RecordLogin(ctx, userID, now); err != nil {
		return port.SessionTokens{}, err
	}
	return s.d.Sessions.Open(ctx, userID, in.Meta)
}

// IdentitiesView is the federated part of the security settings of a user.
type IdentitiesView struct {
	PasswordSet bool
	Identities  []domain.Identity
}

// Identities lists the providers linked to the user.
func (s *Service) Identities(ctx context.Context, userID uuid.UUID) (IdentitiesView, error) {
	acct, ok, err := s.d.Accounts.Get(ctx, userID)
	if err != nil {
		return IdentitiesView{}, err
	}
	if !ok {
		return IdentitiesView{}, domain.ErrAccountNotFound
	}
	list, err := s.d.Identities.ListByUser(ctx, userID)
	if err != nil {
		return IdentitiesView{}, err
	}
	return IdentitiesView{PasswordSet: acct.HasPassword, Identities: list}, nil
}

// Unlink removes the link to a provider. It refuses when that would leave the account with no way to sign in:
// a password counts only while password sign-in is enabled.
func (s *Service) Unlink(ctx context.Context, userID uuid.UUID, provider domain.Provider) error {
	acct, ok, err := s.d.Accounts.Get(ctx, userID)
	if err != nil {
		return err
	}
	if !ok {
		return domain.ErrAccountNotFound
	}
	list, err := s.d.Identities.ListByUser(ctx, userID)
	if err != nil {
		return err
	}
	linked, others := false, 0
	for _, id := range list {
		if id.Provider == provider {
			linked = true
		} else {
			others++
		}
	}
	if !linked {
		return domain.ErrIdentityNotFound
	}
	methods := others
	if acct.HasPassword && s.d.PasswordEnabled {
		methods++
	}
	if methods == 0 {
		return domain.ErrLastSignInMethod
	}
	_, err = s.d.Identities.Delete(ctx, userID, provider)
	return err
}

// PurgeExpired deletes the pending records that expired and returns how many it removed.
func (s *Service) PurgeExpired(ctx context.Context) (int64, error) {
	return s.d.Pending.PurgeExpired(ctx, s.now())
}
