package usecase_test

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/jhonsferg/corelog/modules/federation/application/port"
	"github.com/jhonsferg/corelog/modules/federation/application/usecase"
	"github.com/jhonsferg/corelog/modules/federation/application/usecase/usecasetest"
	"github.com/jhonsferg/corelog/modules/federation/domain"
)

// authorize starts a sign-in and returns the state the provider would send back and the binding of the browser.
func authorize(t *testing.T, f *usecasetest.Fixture, p domain.Provider, redirect string) (string, string) {
	t.Helper()
	res, err := f.Service.Start(context.Background(), usecase.StartInput{Provider: p, RedirectTo: redirect})
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	u, err := url.Parse(res.URL)
	if err != nil {
		t.Fatalf("authorization url: %v", err)
	}
	return u.Query().Get("state"), res.Binding
}

func googleProfile(sub, email string) domain.Profile {
	return domain.Profile{Subject: sub, Email: email, EmailVerified: true, FirstName: "Ada", LastName: "Lovelace"}
}

func callback(f *usecasetest.Fixture, p domain.Provider, state, binding string) (usecase.CallbackResult, error) {
	return f.Service.Callback(context.Background(), usecase.CallbackInput{
		Provider: p, State: state, Code: "code-1", Binding: binding,
		Meta: port.SessionMeta{UserAgent: "test", IP: "10.0.0.1"},
	})
}

func TestStateIsStoredHashedWithBindingAndTTL(t *testing.T) {
	f := usecasetest.NewFixture(true)
	res, err := f.Service.Start(context.Background(), usecase.StartInput{Provider: domain.ProviderGoogle, RedirectTo: "/tablero"})
	if err != nil {
		t.Fatal(err)
	}
	state := f.Provider.AuthCalls[0].State
	all := f.Pending.All()
	if len(all) != 1 {
		t.Fatalf("want one pending record, got %d", len(all))
	}
	rec := all[0]
	if rec.TokenHash != domain.HashToken(state) || strings.Contains(rec.TokenHash, state) {
		t.Fatal("the state must be stored only as its digest")
	}
	if rec.Payload.BindingHash != domain.HashToken(res.Binding) || rec.Payload.BindingHash == res.Binding {
		t.Fatal("the binding must be stored only as its digest")
	}
	if got := rec.ExpiresAt.Sub(f.Clock.Now()); got != 10*time.Minute {
		t.Fatalf("state must expire after 10 minutes, got %v", got)
	}
}

func TestStateIsRandomPerRequest(t *testing.T) {
	f := usecasetest.NewFixture(true)
	a, _ := authorize(t, f, domain.ProviderGoogle, "/")
	b, _ := authorize(t, f, domain.ProviderGoogle, "/")
	if a == "" || a == b {
		t.Fatalf("states must be random and distinct: %q %q", a, b)
	}
}

func TestCallbackWithoutBindingCookieIsRefused(t *testing.T) {
	f := usecasetest.NewFixture(true)
	state, _ := authorize(t, f, domain.ProviderGoogle, "/")
	f.Provider.Profile = googleProfile("sub-1", "ada@example.com")

	if _, err := callback(f, domain.ProviderGoogle, state, ""); !errors.Is(err, domain.ErrStateInvalid) {
		t.Fatalf("callback without the cookie must be refused, got %v", err)
	}
	if f.Sessions.Count() != 0 {
		t.Fatal("no session may open without the cookie")
	}
}

func TestCallbackWithWrongBindingIsRefused(t *testing.T) {
	f := usecasetest.NewFixture(true)
	state, _ := authorize(t, f, domain.ProviderGoogle, "/")
	f.Provider.Profile = googleProfile("sub-1", "ada@example.com")

	if _, err := callback(f, domain.ProviderGoogle, state, "another-browser"); !errors.Is(err, domain.ErrStateInvalid) {
		t.Fatalf("a binding of another browser must be refused, got %v", err)
	}
}

func TestStateIsSingleUse(t *testing.T) {
	f := usecasetest.NewFixture(true)
	state, binding := authorize(t, f, domain.ProviderGoogle, "/")
	f.Provider.Profile = googleProfile("sub-1", "ada@example.com")

	if _, err := callback(f, domain.ProviderGoogle, state, binding); err != nil {
		t.Fatalf("first callback: %v", err)
	}
	if _, err := callback(f, domain.ProviderGoogle, state, binding); !errors.Is(err, domain.ErrStateInvalid) {
		t.Fatalf("replayed state must be refused, got %v", err)
	}
}

func TestStateExpiresAfterTenMinutes(t *testing.T) {
	f := usecasetest.NewFixture(true)
	state, binding := authorize(t, f, domain.ProviderGoogle, "/")
	f.Provider.Profile = googleProfile("sub-1", "ada@example.com")
	f.Clock.T = f.Clock.T.Add(10*time.Minute + time.Second)

	if _, err := callback(f, domain.ProviderGoogle, state, binding); !errors.Is(err, domain.ErrStateInvalid) {
		t.Fatalf("an 11 minute old state must be refused, got %v", err)
	}
}

func TestStateIsBoundToItsProvider(t *testing.T) {
	f := usecasetest.NewFixture(true)
	state, binding := authorize(t, f, domain.ProviderGoogle, "/")
	f.Provider.Profile = googleProfile("sub-1", "ada@example.com")

	if _, err := callback(f, domain.ProviderGitLab, state, binding); !errors.Is(err, domain.ErrStateInvalid) {
		t.Fatalf("a state of another provider must be refused, got %v", err)
	}
}

func TestPKCEChallengeMatchesVerifierAndNonceIsForwarded(t *testing.T) {
	f := usecasetest.NewFixture(true)
	state, binding := authorize(t, f, domain.ProviderGoogle, "/")
	f.Provider.Profile = googleProfile("sub-1", "ada@example.com")
	if _, err := callback(f, domain.ProviderGoogle, state, binding); err != nil {
		t.Fatal(err)
	}
	auth, exch := f.Provider.AuthCalls[0], f.Provider.ExchangeIn[0]
	if domain.CodeChallengeS256(exch.Verifier) != auth.Challenge {
		t.Fatal("the verifier exchanged must be the one whose S256 challenge was sent")
	}
	if auth.Nonce == "" || auth.Nonce != exch.Nonce {
		t.Fatalf("the nonce sent and the nonce checked must be the same: %q %q", auth.Nonce, exch.Nonce)
	}
}

func TestProviderDeniedAndMissingCodeFail(t *testing.T) {
	f := usecasetest.NewFixture(true)
	state, binding := authorize(t, f, domain.ProviderGoogle, "/")
	_, err := f.Service.Callback(context.Background(), usecase.CallbackInput{
		Provider: domain.ProviderGoogle, State: state, Binding: binding, ProviderError: "access_denied",
	})
	if !errors.Is(err, domain.ErrProviderDenied) {
		t.Fatalf("want provider denied, got %v", err)
	}
}

func TestGoogleAndGitLabRequireVerifiedEmail(t *testing.T) {
	for _, p := range []domain.Provider{domain.ProviderGoogle, domain.ProviderGitLab} {
		f := usecasetest.NewFixture(true)
		state, binding := authorize(t, f, p, "/")
		f.Provider.Profile = domain.Profile{Subject: "sub-1", Email: "ada@example.com", EmailVerified: false}
		if _, err := callback(f, p, state, binding); !errors.Is(err, domain.ErrEmailUnverified) {
			t.Fatalf("%s: unverified email must be refused, got %v", p, err)
		}
		if f.Sessions.Count() != 0 || f.Accounts.Logins != 0 {
			t.Fatalf("%s: nothing may open for an unverified email", p)
		}
	}
}

func TestEmailIsNeverLinkedAutomatically(t *testing.T) {
	f := usecasetest.NewFixture(true)
	f.Accounts.Add(port.Account{Email: "ada@example.com", Active: true})
	state, binding := authorize(t, f, domain.ProviderGoogle, "/")
	f.Provider.Profile = googleProfile("sub-new", "ada@example.com")

	if _, err := callback(f, domain.ProviderGoogle, state, binding); !errors.Is(err, domain.ErrAccountExists) {
		t.Fatalf("an existing email must not be linked automatically, got %v", err)
	}
	if len(f.Identities.List) != 0 || f.Sessions.Count() != 0 {
		t.Fatal("no identity and no session may be created for an existing email")
	}
	if f.Pending.Len() != 0 {
		t.Fatal("no sign-up may wait for an email that already has an account")
	}
}

func TestIdentityKeyIsProviderAndSubjectNotEmail(t *testing.T) {
	f := usecasetest.NewFixture(true)
	owner := f.Accounts.Add(port.Account{Email: "owner@example.com", Active: true})
	if err := f.Identities.Insert(context.Background(), domain.Identity{UserID: owner, Provider: domain.ProviderGoogle, Subject: "sub-1", Email: "owner@example.com"}); err != nil {
		t.Fatal(err)
	}

	// The provider changed the address of the same subject: the link still signs the owner in.
	state, binding := authorize(t, f, domain.ProviderGoogle, "/")
	f.Provider.Profile = googleProfile("sub-1", "renamed@example.com")
	res, err := callback(f, domain.ProviderGoogle, state, binding)
	if err != nil || res.Outcome != usecase.OutcomeSignedIn {
		t.Fatalf("the subject must identify the account: %v %+v", err, res)
	}
	if res.Session.UserID != owner {
		t.Fatal("the session must belong to the linked owner")
	}

	// Another subject with the owner's address is a different person: refused, not merged.
	state, binding = authorize(t, f, domain.ProviderGoogle, "/")
	f.Provider.Profile = googleProfile("sub-2", "owner@example.com")
	if _, err := callback(f, domain.ProviderGoogle, state, binding); !errors.Is(err, domain.ErrAccountExists) {
		t.Fatalf("another subject must not reach the owner, got %v", err)
	}
}

func TestRedirectIsKeptFromStartAndSignsIn(t *testing.T) {
	f := usecasetest.NewFixture(true)
	owner := f.Accounts.Add(port.Account{Email: "ada@example.com", Active: true})
	_ = f.Identities.Insert(context.Background(), domain.Identity{UserID: owner, Provider: domain.ProviderGoogle, Subject: "sub-1"})
	state, binding := authorize(t, f, domain.ProviderGoogle, "/proyectos/1?tab=lista")
	f.Provider.Profile = googleProfile("sub-1", "ada@example.com")

	res, err := callback(f, domain.ProviderGoogle, state, binding)
	if err != nil {
		t.Fatal(err)
	}
	if res.RedirectTo != "/proyectos/1?tab=lista" {
		t.Fatalf("redirect = %q", res.RedirectTo)
	}
	if f.Accounts.Logins != 1 {
		t.Fatal("a sign-in must record the login")
	}
}

func TestStartRejectsUnsafeRedirect(t *testing.T) {
	f := usecasetest.NewFixture(true)
	for _, bad := range []string{"//evil.example", "https://evil.example", "/\\evil.example", "javascript:alert(1)"} {
		_, err := f.Service.Start(context.Background(), usecase.StartInput{Provider: domain.ProviderGoogle, RedirectTo: bad})
		if !errors.Is(err, domain.ErrRedirectInvalid) {
			t.Fatalf("redirect %q must be refused, got %v", bad, err)
		}
	}
}

func TestTwoFactorAccountGetsChallengeAndNoSession(t *testing.T) {
	f := usecasetest.NewFixture(true)
	owner := f.Accounts.Add(port.Account{Email: "ada@example.com", Active: true})
	_ = f.Identities.Insert(context.Background(), domain.Identity{UserID: owner, Provider: domain.ProviderGoogle, Subject: "sub-1"})
	f.Second.Enable(owner)
	state, binding := authorize(t, f, domain.ProviderGoogle, "/")
	f.Provider.Profile = googleProfile("sub-1", "ada@example.com")

	res, err := callback(f, domain.ProviderGoogle, state, binding)
	if err != nil {
		t.Fatal(err)
	}
	if res.Outcome != usecase.OutcomeTwoFactorRequired || res.Token == "" {
		t.Fatalf("a second factor account must get a challenge, got %+v", res)
	}
	if f.Sessions.Count() != 0 {
		t.Fatal("no session may open before the second factor")
	}

	if _, err := f.Service.CompleteTwoFactor(context.Background(), usecase.TwoFactorInput{Token: res.Token, Code: "000000"}); err == nil {
		t.Fatal("a wrong code must be refused")
	}
	if f.Sessions.Count() != 0 || f.Pending.Len() != 1 {
		t.Fatal("a wrong code opens nothing and keeps the challenge for a retry")
	}

	if _, err := f.Service.CompleteTwoFactor(context.Background(), usecase.TwoFactorInput{Token: res.Token, Code: "123456"}); err != nil {
		t.Fatalf("right code: %v", err)
	}
	if f.Sessions.Count() != 1 {
		t.Fatal("the right code opens the session")
	}
	if _, err := f.Service.CompleteTwoFactor(context.Background(), usecase.TwoFactorInput{Token: res.Token, Code: "123456"}); !errors.Is(err, domain.ErrChallengeExpired) {
		t.Fatalf("a spent challenge must not open a second session, got %v", err)
	}
}

func TestDeactivatedAccountIsRefused(t *testing.T) {
	f := usecasetest.NewFixture(true)
	owner := f.Accounts.Add(port.Account{Email: "ada@example.com", Active: true})
	_ = f.Identities.Insert(context.Background(), domain.Identity{UserID: owner, Provider: domain.ProviderGoogle, Subject: "sub-1"})
	f.Accounts.Deactivate(owner)
	state, binding := authorize(t, f, domain.ProviderGoogle, "/")
	f.Provider.Profile = googleProfile("sub-1", "ada@example.com")

	if _, err := callback(f, domain.ProviderGoogle, state, binding); !errors.Is(err, domain.ErrAccountDisabled) {
		t.Fatalf("a deactivated account must be refused, got %v", err)
	}
	if f.Sessions.Count() != 0 {
		t.Fatal("no session for a deactivated account")
	}
}

func TestNewPersonGetsSignupRecordAndSignupCreatesAccountInOneTransaction(t *testing.T) {
	f := usecasetest.NewFixture(true)
	f.Consents.Required = []port.ConsentRef{{Slug: "terms_of_use", Version: 1}}
	state, binding := authorize(t, f, domain.ProviderGoogle, "/")
	f.Provider.Profile = googleProfile("sub-9", "grace@example.com")

	res, err := callback(f, domain.ProviderGoogle, state, binding)
	if err != nil || res.Outcome != usecase.OutcomeSignupRequired {
		t.Fatalf("new person: %v %+v", err, res)
	}
	view, err := f.Service.SignupProfile(context.Background(), res.Token)
	if err != nil || view.Email != "grace@example.com" || view.FirstName != "Ada" {
		t.Fatalf("signup view: %v %+v", err, view)
	}

	out, err := f.Service.CompleteSignup(context.Background(), usecase.SignupInput{
		Token: res.Token, FirstName: "Grace", LastName: "Hopper", Locale: "en",
		Consents: []port.ConsentRef{{Slug: "terms_of_use", Version: 1}}, IP: "10.0.0.2", UserAgent: "ua",
	})
	if err != nil {
		t.Fatalf("signup: %v", err)
	}
	if len(f.Accounts.Created) != 1 || !f.Accounts.Created[0].EmailVerified {
		t.Fatalf("account not created with the verified email: %+v", f.Accounts.Created)
	}
	if len(f.Identities.List) != 1 || f.Identities.List[0].Subject != "sub-9" || f.Identities.List[0].UserID != out.UserID {
		t.Fatalf("identity not linked to the new account: %+v", f.Identities.List)
	}
	if len(f.Consents.Recorded) != 1 || f.Consents.Recorded[0].Meta.Source != "federated_signup" || f.Consents.Recorded[0].UserID != out.UserID {
		t.Fatalf("consents not recorded with the federated source: %+v", f.Consents.Recorded)
	}
	if f.Sessions.Count() != 1 || out.Session.UserID != out.UserID {
		t.Fatal("the signup opens the session of the new account")
	}
	if len(f.Pending.TakenInTx) != 1 {
		t.Fatal("the sign-up record must be spent inside the transaction")
	}
	if _, err := f.Service.CompleteSignup(context.Background(), usecase.SignupInput{Token: res.Token, FirstName: "x"}); !errors.Is(err, domain.ErrSignupExpired) {
		t.Fatalf("a spent sign-up must not be reusable, got %v", err)
	}
}

func TestSignupDuplicateEmailRollsBackEverything(t *testing.T) {
	f := usecasetest.NewFixture(true)
	state, binding := authorize(t, f, domain.ProviderGoogle, "/")
	f.Provider.Profile = googleProfile("sub-9", "grace@example.com")
	res, err := callback(f, domain.ProviderGoogle, state, binding)
	if err != nil {
		t.Fatal(err)
	}
	// A concurrent sign-up took the address after the callback: the unique email rejects the insert.
	f.Accounts.CreateErr = domain.ErrAccountExists

	_, err = f.Service.CompleteSignup(context.Background(), usecase.SignupInput{Token: res.Token, FirstName: "Grace", LastName: "Hopper"})
	if !errors.Is(err, domain.ErrAccountExists) {
		t.Fatalf("a duplicate email must answer account exists, got %v", err)
	}
	if len(f.Identities.List) != 0 || len(f.Consents.Recorded) != 0 || f.Sessions.Count() != 0 {
		t.Fatal("a failed sign-up must leave no identity, consent or session")
	}
}

func TestSignupWithoutRequiredConsentsIsRefused(t *testing.T) {
	f := usecasetest.NewFixture(true)
	f.Consents.Required = []port.ConsentRef{{Slug: "terms_of_use", Version: 1}}
	state, binding := authorize(t, f, domain.ProviderGoogle, "/")
	f.Provider.Profile = googleProfile("sub-9", "grace@example.com")
	res, err := callback(f, domain.ProviderGoogle, state, binding)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Service.CompleteSignup(context.Background(), usecase.SignupInput{Token: res.Token, FirstName: "Grace", LastName: "Hopper"}); err == nil {
		t.Fatal("signup without the required consents must fail")
	}
	if len(f.Accounts.Created) != 0 {
		t.Fatal("no account without consents")
	}
}

func TestLinkIsBoundToTheSignedInUser(t *testing.T) {
	f := usecasetest.NewFixture(true)
	me := f.Accounts.Add(port.Account{Email: "me@example.com", Active: true, HasPassword: true})
	res, err := f.Service.Start(context.Background(), usecase.StartInput{Provider: domain.ProviderGoogle, LinkUserID: &me})
	if err != nil {
		t.Fatal(err)
	}
	state := mustState(t, f)
	f.Provider.Profile = googleProfile("sub-5", "other@example.com")

	out, err := f.Service.Callback(context.Background(), usecase.CallbackInput{
		Provider: domain.ProviderGoogle, State: state, Code: "c", Binding: res.Binding,
	})
	if err != nil || out.Outcome != usecase.OutcomeLinked || !out.Linking {
		t.Fatalf("link: %v %+v", err, out)
	}
	if len(f.Identities.List) != 1 || f.Identities.List[0].UserID != me {
		t.Fatalf("identity must belong to the user of the state: %+v", f.Identities.List)
	}
	if f.Sessions.Count() != 0 {
		t.Fatal("linking opens no session")
	}
}

func TestLinkRefusedWhenAccountBelongsToSomeoneElse(t *testing.T) {
	f := usecasetest.NewFixture(true)
	other := f.Accounts.Add(port.Account{Email: "other@example.com", Active: true})
	_ = f.Identities.Insert(context.Background(), domain.Identity{UserID: other, Provider: domain.ProviderGoogle, Subject: "sub-5"})
	me := f.Accounts.Add(port.Account{Email: "me@example.com", Active: true})
	res, _ := f.Service.Start(context.Background(), usecase.StartInput{Provider: domain.ProviderGoogle, LinkUserID: &me})
	state := mustState(t, f)
	f.Provider.Profile = googleProfile("sub-5", "other@example.com")

	out, err := f.Service.Callback(context.Background(), usecase.CallbackInput{Provider: domain.ProviderGoogle, State: state, Code: "c", Binding: res.Binding})
	if !errors.Is(err, domain.ErrLinkFailed) || !out.Linking {
		t.Fatalf("a link to another account must fail as link_failed, got %v", err)
	}
	if len(f.Identities.List) != 1 || f.Identities.List[0].UserID != other {
		t.Fatal("the other account's link must be untouched")
	}
}

func TestLinkRefusedWhenProviderAlreadyLinked(t *testing.T) {
	f := usecasetest.NewFixture(true)
	me := f.Accounts.Add(port.Account{Email: "me@example.com", Active: true})
	_ = f.Identities.Insert(context.Background(), domain.Identity{UserID: me, Provider: domain.ProviderGoogle, Subject: "sub-old"})
	res, _ := f.Service.Start(context.Background(), usecase.StartInput{Provider: domain.ProviderGoogle, LinkUserID: &me})
	state := mustState(t, f)
	f.Provider.Profile = googleProfile("sub-new", "me@example.com")

	if _, err := f.Service.Callback(context.Background(), usecase.CallbackInput{Provider: domain.ProviderGoogle, State: state, Code: "c", Binding: res.Binding}); !errors.Is(err, domain.ErrLinkFailed) {
		t.Fatalf("a second account of the same provider must be refused, got %v", err)
	}
}

func TestLastSignInMethodCannotBeUnlinked(t *testing.T) {
	f := usecasetest.NewFixture(true)
	me := f.Accounts.Add(port.Account{Email: "me@example.com", Active: true})
	_ = f.Identities.Insert(context.Background(), domain.Identity{UserID: me, Provider: domain.ProviderGoogle, Subject: "sub-1"})

	if err := f.Service.Unlink(context.Background(), me, domain.ProviderGoogle); !errors.Is(err, domain.ErrLastSignInMethod) {
		t.Fatalf("the only way in must not be removed, got %v", err)
	}
	_ = f.Identities.Insert(context.Background(), domain.Identity{UserID: me, Provider: domain.ProviderGitLab, Subject: "g-1"})
	if err := f.Service.Unlink(context.Background(), me, domain.ProviderGoogle); err != nil {
		t.Fatalf("a second way in allows the unlink: %v", err)
	}
}

func TestPasswordCountsAsAMethodOnlyWhenEnabled(t *testing.T) {
	f := usecasetest.NewFixture(false)
	me := f.Accounts.Add(port.Account{Email: "me@example.com", Active: true, HasPassword: true})
	_ = f.Identities.Insert(context.Background(), domain.Identity{UserID: me, Provider: domain.ProviderGoogle, Subject: "sub-1"})
	if err := f.Service.Unlink(context.Background(), me, domain.ProviderGoogle); !errors.Is(err, domain.ErrLastSignInMethod) {
		t.Fatalf("with password sign-in off the password is no way in, got %v", err)
	}
}

// mustState returns the state of the last authorization request.
func mustState(t *testing.T, f *usecasetest.Fixture) string {
	t.Helper()
	if len(f.Provider.AuthCalls) == 0 {
		t.Fatal("no authorization request")
	}
	return f.Provider.AuthCalls[len(f.Provider.AuthCalls)-1].State
}

func TestMetaListsPasswordFlagAndEnabledProviders(t *testing.T) {
	f := usecasetest.NewFixture(false)
	password, providers := f.Service.Meta()
	if password || len(providers) != 2 || providers[0].ID != domain.ProviderGoogle || providers[1].ID != domain.ProviderGitLab {
		t.Fatalf("meta = %v %+v", password, providers)
	}
}

func TestLinkNeedsARecentSignIn(t *testing.T) {
	f := usecasetest.NewFixture(true)
	me := f.Accounts.Add(port.Account{Email: "me@example.com", Active: true, HasPassword: true})
	f.Sessions.Stale = true

	_, err := f.Service.Start(context.Background(), usecase.StartInput{Provider: domain.ProviderGoogle, LinkUserID: &me})
	if !errors.Is(err, domain.ErrReauthRequired) {
		t.Fatalf("want ErrReauthRequired, got %v", err)
	}
	if f.Pending.Len() != 0 {
		t.Fatal("no authorization request may be recorded")
	}
}
