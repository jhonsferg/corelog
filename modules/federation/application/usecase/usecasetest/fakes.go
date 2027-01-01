// Package usecasetest holds in-memory implementations of the federation ports for the tests of the use case and of
// the HTTP adapter.
package usecasetest

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/federation/application/port"
	"github.com/jhonsferg/corelog/modules/federation/application/usecase"
	"github.com/jhonsferg/corelog/modules/federation/domain"
	"github.com/jhonsferg/corelog/platform/clock"
	"github.com/jhonsferg/corelog/platform/database"
)

// Fixture bundles the fakes and a service wired over them.
type Fixture struct {
	Clock      *clock.FakeClock
	Pending    *Pending
	Identities *Identities
	Accounts   *Accounts
	Consents   *Consents
	Second     *SecondFactor
	Sessions   *Sessions
	Tx         *Tx
	Provider   *Provider
	Service    *usecase.Service
}

// NewFixture returns a service with password sign-in on and the Google and GitLab providers enabled.
func NewFixture(passwordEnabled bool) *Fixture {
	f := &Fixture{
		Clock:      &clock.FakeClock{T: time.Date(2027, 1, 1, 10, 0, 0, 0, time.UTC)},
		Pending:    &Pending{recs: map[string]port.PendingRecord{}},
		Identities: &Identities{},
		Accounts:   &Accounts{byID: map[uuid.UUID]port.Account{}, byEmail: map[string]uuid.UUID{}},
		Consents:   &Consents{},
		Second:     &SecondFactor{enabled: map[uuid.UUID]bool{}},
		Sessions:   &Sessions{},
		Tx:         &Tx{},
		Provider:   &Provider{},
	}
	f.Pending.tx = f.Tx
	f.Service = usecase.New(usecase.Deps{
		Providers:       map[domain.Provider]port.ProviderClient{domain.ProviderGoogle: f.Provider, domain.ProviderGitLab: f.Provider},
		PasswordEnabled: passwordEnabled,
		Pending:         f.Pending,
		Identities:      f.Identities,
		Accounts:        f.Accounts,
		Consents:        f.Consents,
		SecondFactor:    f.Second,
		Sessions:        f.Sessions,
		Tx:              f.Tx,
		Clock:           f.Clock,
	})
	return f
}

// Tx runs the function in place and tracks whether a transaction is open.
type Tx struct {
	mu    sync.Mutex
	depth int
}

var _ database.TxManager = (*Tx)(nil)

// InTx implements database.TxManager without a database.
func (t *Tx) InTx(ctx context.Context, fn func(ctx context.Context) error) error {
	t.mu.Lock()
	t.depth++
	t.mu.Unlock()
	defer func() {
		t.mu.Lock()
		t.depth--
		t.mu.Unlock()
	}()
	return fn(ctx)
}

// InTransaction reports whether a transaction is open.
func (t *Tx) InTransaction() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.depth > 0
}

// Pending is an in-memory pending store with the expiry and single-use semantics of the database.
type Pending struct {
	mu        sync.Mutex
	recs      map[string]port.PendingRecord
	tx        *Tx
	TakenInTx []domain.PendingKind
}

func key(kind domain.PendingKind, hash string) string { return string(kind) + ":" + hash }

func (p *Pending) Put(_ context.Context, rec port.PendingRecord) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.recs[key(rec.Kind, rec.TokenHash)] = rec
	return nil
}

func (p *Pending) Peek(_ context.Context, kind domain.PendingKind, hash string, now time.Time) (port.PendingRecord, bool, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	rec, ok := p.recs[key(kind, hash)]
	if !ok || !rec.ExpiresAt.After(now) {
		return port.PendingRecord{}, false, nil
	}
	return rec, true, nil
}

func (p *Pending) Take(ctx context.Context, kind domain.PendingKind, hash string, now time.Time) (port.PendingRecord, bool, error) {
	rec, ok, err := p.Peek(ctx, kind, hash, now)
	if err != nil || !ok {
		return rec, ok, err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.recs, key(kind, hash))
	if p.tx != nil && p.tx.InTransaction() {
		p.TakenInTx = append(p.TakenInTx, kind)
	}
	return rec, true, nil
}

func (p *Pending) PurgeExpired(_ context.Context, now time.Time) (int64, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	var n int64
	for k, rec := range p.recs {
		if !rec.ExpiresAt.After(now) {
			delete(p.recs, k)
			n++
		}
	}
	return n, nil
}

// Len returns how many records are stored, expired or not.
func (p *Pending) Len() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.recs)
}

// All returns a copy of every stored record (for assertions on what is kept).
func (p *Pending) All() []port.PendingRecord {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make([]port.PendingRecord, 0, len(p.recs))
	for _, r := range p.recs {
		out = append(out, r)
	}
	return out
}

// Identities is an in-memory identity store.
type Identities struct {
	mu   sync.Mutex
	List []domain.Identity
}

func (s *Identities) Find(_ context.Context, provider domain.Provider, subject string) (domain.Identity, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, id := range s.List {
		if id.Provider == provider && id.Subject == subject {
			return id, true, nil
		}
	}
	return domain.Identity{}, false, nil
}

func (s *Identities) ListByUser(_ context.Context, userID uuid.UUID) ([]domain.Identity, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []domain.Identity
	for _, id := range s.List {
		if id.UserID == userID {
			out = append(out, id)
		}
	}
	return out, nil
}

func (s *Identities) Insert(_ context.Context, id domain.Identity) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, x := range s.List {
		if (x.Provider == id.Provider && x.Subject == id.Subject) || (x.UserID == id.UserID && x.Provider == id.Provider) {
			return domain.ErrIdentityTaken
		}
	}
	id.LinkedAt = time.Now().UTC()
	s.List = append(s.List, id)
	return nil
}

func (s *Identities) Delete(_ context.Context, userID uuid.UUID, provider domain.Provider) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, x := range s.List {
		if x.UserID == userID && x.Provider == provider {
			s.List = append(s.List[:i], s.List[i+1:]...)
			return true, nil
		}
	}
	return false, nil
}

// Accounts is an in-memory account port. Create enforces the unique email like the users table.
type Accounts struct {
	mu        sync.Mutex
	byID      map[uuid.UUID]port.Account
	byEmail   map[string]uuid.UUID
	Created   []port.NewAccount
	Logins    int
	CreateErr error
}

// Add stores an existing account.
func (a *Accounts) Add(acct port.Account) uuid.UUID {
	a.mu.Lock()
	defer a.mu.Unlock()
	if acct.ID == uuid.Nil {
		acct.ID = uuid.New()
	}
	a.byID[acct.ID] = acct
	a.byEmail[strings.ToLower(acct.Email)] = acct.ID
	return acct.ID
}

// Get returns the account with the id, if any.
func (a *Accounts) Get(_ context.Context, id uuid.UUID) (port.Account, bool, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	acct, ok := a.byID[id]
	return acct, ok, nil
}

func (a *Accounts) FindByEmail(_ context.Context, email string) (port.Account, bool, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	id, ok := a.byEmail[strings.ToLower(email)]
	if !ok {
		return port.Account{}, false, nil
	}
	return a.byID[id], true, nil
}

func (a *Accounts) Create(_ context.Context, in port.NewAccount) (uuid.UUID, error) {
	if a.CreateErr != nil {
		return uuid.Nil, a.CreateErr
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, taken := a.byEmail[strings.ToLower(in.Email)]; taken {
		return uuid.Nil, domain.ErrAccountExists
	}
	id := uuid.New()
	a.byID[id] = port.Account{ID: id, Email: in.Email, Active: true}
	a.byEmail[strings.ToLower(in.Email)] = id
	a.Created = append(a.Created, in)
	return id, nil
}

func (a *Accounts) RecordLogin(_ context.Context, _ uuid.UUID, _ time.Time) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.Logins++
	return nil
}

// Deactivate marks an account as closed.
func (a *Accounts) Deactivate(id uuid.UUID) {
	a.mu.Lock()
	defer a.mu.Unlock()
	acct := a.byID[id]
	acct.Active = false
	a.byID[id] = acct
}

// Consents records the consents given.
type Consents struct {
	mu       sync.Mutex
	Recorded []ConsentRecord
	Required []port.ConsentRef
	Err      error
}

// ConsentRecord is one Record call.
type ConsentRecord struct {
	UserID uuid.UUID
	Refs   []port.ConsentRef
	Meta   port.ConsentMeta
}

func (c *Consents) Validate(_ context.Context, refs []port.ConsentRef) error {
	if c.Err != nil {
		return c.Err
	}
	for _, want := range c.Required {
		found := false
		for _, got := range refs {
			if got == want {
				found = true
			}
		}
		if !found {
			return domain.ErrSignInFailed
		}
	}
	return nil
}

func (c *Consents) Record(_ context.Context, userID uuid.UUID, refs []port.ConsentRef, meta port.ConsentMeta) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Recorded = append(c.Recorded, ConsentRecord{UserID: userID, Refs: refs, Meta: meta})
	return nil
}

// SecondFactor is an in-memory second factor. The code "123456" is the only valid TOTP code.
type SecondFactor struct {
	mu        sync.Mutex
	enabled   map[uuid.UUID]bool
	Challenge uuid.UUID
	Completed int
}

// Enable turns the second factor on for the user.
func (s *SecondFactor) Enable(userID uuid.UUID) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.enabled[userID] = true
}

func (s *SecondFactor) IsEnabled(_ context.Context, userID uuid.UUID) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.enabled[userID], nil
}

func (s *SecondFactor) StartChallenge(_ context.Context, _ uuid.UUID) (uuid.UUID, time.Time, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Challenge = uuid.New()
	return s.Challenge, time.Date(2027, 1, 1, 10, 5, 0, 0, time.UTC), nil
}

func (s *SecondFactor) CompleteChallenge(_ context.Context, _, _ uuid.UUID, code, _ string) error {
	if code != "123456" {
		return domain.ErrSignInFailed
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Completed++
	return nil
}

// Sessions opens in-memory sessions and counts them.
type Sessions struct {
	// Stale makes every session look too old to link a provider.
	Stale  bool
	mu     sync.Mutex
	Opened []port.SessionTokens
	Metas  []port.SessionMeta
}

func (s *Sessions) Open(_ context.Context, userID uuid.UUID, meta port.SessionMeta) (port.SessionTokens, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t := port.SessionTokens{
		UserID:        userID,
		AccessToken:   "access-" + uuid.NewString(),
		ExpiresIn:     3600,
		RefreshToken:  "refresh-" + uuid.NewString(),
		RefreshMaxAge: 3600,
	}
	s.Opened = append(s.Opened, t)
	s.Metas = append(s.Metas, meta)
	return t, nil
}

// Count returns how many sessions were opened.
func (s *Sessions) Count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.Opened)
}

// Provider is a fake identity provider: it returns the profile it is given, and records what it was asked.
type Provider struct {
	mu          sync.Mutex
	Profile     domain.Profile
	ExchangeErr error
	AuthCalls   []AuthCall
	ExchangeIn  []ExchangeCall
}

// AuthCall is one AuthURL call.
type AuthCall struct{ State, Nonce, Challenge string }

// ExchangeCall is one Exchange call.
type ExchangeCall struct{ Code, Verifier, Nonce string }

func (p *Provider) AuthURL(state, nonce, challenge string) (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.AuthCalls = append(p.AuthCalls, AuthCall{State: state, Nonce: nonce, Challenge: challenge})
	return "https://idp.example/authorize?state=" + state, nil
}

func (p *Provider) Exchange(_ context.Context, code, verifier, nonce string) (domain.Profile, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.ExchangeIn = append(p.ExchangeIn, ExchangeCall{Code: code, Verifier: verifier, Nonce: nonce})
	if p.ExchangeErr != nil {
		return domain.Profile{}, p.ExchangeErr
	}
	return p.Profile, nil
}

// OpenedSince reports every session as recent unless Stale is set.
func (s *Sessions) OpenedSince(context.Context, uuid.UUID, uuid.UUID, time.Time) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return !s.Stale, nil
}
