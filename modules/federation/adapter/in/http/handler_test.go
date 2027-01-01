package http_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	fedhttp "github.com/jhonsferg/corelog/modules/federation/adapter/in/http"
	"github.com/jhonsferg/corelog/modules/federation/application/port"
	"github.com/jhonsferg/corelog/modules/federation/application/usecase/usecasetest"
	"github.com/jhonsferg/corelog/modules/federation/domain"
	"github.com/jhonsferg/corelog/platform/clock"
	"github.com/jhonsferg/corelog/platform/ratelimit"
)

// writer records what the user module would have done for a sign-in.
type writer struct {
	cookies []port.SessionTokens
	bodies  []port.SessionTokens
}

func (w *writer) SetRefreshCookie(_ http.ResponseWriter, t port.SessionTokens) {
	w.cookies = append(w.cookies, t)
}

func (w *writer) WriteSession(rw http.ResponseWriter, _ *http.Request, t port.SessionTokens) error {
	w.bodies = append(w.bodies, t)
	rw.Header().Set("Content-Type", "application/json")
	return json.NewEncoder(rw).Encode(map[string]any{"data": map[string]any{"token": t.AccessToken}})
}

type rig struct {
	f      *usecasetest.Fixture
	w      *writer
	router chi.Router
}

func newRig(t *testing.T, limits fedhttp.Limits) *rig {
	t.Helper()
	f := usecasetest.NewFixture(true)
	wr := &writer{}
	h := fedhttp.NewHandler(f.Service, wr, fedhttp.Options{
		WebBase: "https://app.example", SecureCookie: true, JWTSecret: "secret", Limits: limits,
	})
	r := chi.NewRouter()
	r.Route("/api/v1", func(r chi.Router) { h.RegisterRoutes(r) })
	return &rig{f: f, w: wr, router: r}
}

func (g *rig) do(method, path, body string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = "192.0.2.10:1234"
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	g.router.ServeHTTP(rec, req)
	return rec
}

func cookieNamed(rec *httptest.ResponseRecorder, name string) *http.Cookie {
	for _, c := range rec.Result().Cookies() {
		if c.Name == name {
			return c
		}
	}
	return nil
}

// start runs the authorization request and returns the state of the provider and the binding cookie.
func (g *rig) start(t *testing.T, provider, redirect string) (string, *http.Cookie) {
	t.Helper()
	q := url.Values{"redirect_to": {redirect}}
	rec := g.do(http.MethodGet, "/api/v1/auth/oauth/"+provider+"/start?"+q.Encode(), "")
	if rec.Code != http.StatusFound {
		t.Fatalf("start status %d: %s", rec.Code, rec.Body.String())
	}
	loc, _ := url.Parse(rec.Header().Get("Location"))
	return loc.Query().Get("state"), cookieNamed(rec, "corelog_oauth_state")
}

func location(t *testing.T, rec *httptest.ResponseRecorder) *url.URL {
	t.Helper()
	u, err := url.Parse(rec.Header().Get("Location"))
	if err != nil {
		t.Fatalf("location: %v", err)
	}
	return u
}

func TestStartRedirectsWithSecureHttpOnlyLaxCookieScopedToOAuthPath(t *testing.T) {
	g := newRig(t, fedhttp.Limits{})
	rec := g.do(http.MethodGet, "/api/v1/auth/oauth/google/start?redirect_to=/tablero", "")
	if rec.Code != http.StatusFound {
		t.Fatalf("status %d", rec.Code)
	}
	c := cookieNamed(rec, "corelog_oauth_state")
	if c == nil || !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteLaxMode || c.Path != "/api/v1/auth/oauth" || c.Value == "" {
		t.Fatalf("binding cookie attributes wrong: %+v", c)
	}
	if !strings.HasPrefix(rec.Header().Get("Location"), "https://idp.example/authorize") {
		t.Fatalf("location %q", rec.Header().Get("Location"))
	}
}

func TestStartRefusesUnsafeRedirectAndUnknownProvider(t *testing.T) {
	g := newRig(t, fedhttp.Limits{})
	if rec := g.do(http.MethodGet, "/api/v1/auth/oauth/google/start?redirect_to=//evil.example", ""); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("unsafe redirect status %d", rec.Code)
	}
	if rec := g.do(http.MethodGet, "/api/v1/auth/oauth/bitbucket/start", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("unknown provider status %d", rec.Code)
	}
}

func TestCallbackWithoutCookieRedirectsToLoginWithoutTokens(t *testing.T) {
	g := newRig(t, fedhttp.Limits{})
	state, _ := g.start(t, "google", "/")
	g.f.Provider.Profile = domain.Profile{Subject: "s", Email: "a@x.io", EmailVerified: true}

	rec := g.do(http.MethodGet, "/api/v1/auth/oauth/google/callback?state="+state+"&code=secret-code", "")
	loc := location(t, rec)
	if rec.Code != http.StatusFound || loc.Path != "/auth/login" || loc.Query().Get("error") != "sign_in_failed" {
		t.Fatalf("redirect = %s", rec.Header().Get("Location"))
	}
	if strings.Contains(rec.Header().Get("Location"), "secret-code") || strings.Contains(rec.Header().Get("Location"), state) {
		t.Fatal("the code or the state must not appear in a redirect")
	}
	if len(g.w.cookies) != 0 {
		t.Fatal("no refresh cookie without the binding")
	}
}

func TestSignedInCallbackSetsRefreshCookieAndRedirectsToWebCallback(t *testing.T) {
	g := newRig(t, fedhttp.Limits{})
	owner := g.f.Accounts.Add(port.Account{Email: "ada@example.com", Active: true})
	_ = g.f.Identities.Insert(t.Context(), domain.Identity{UserID: owner, Provider: domain.ProviderGoogle, Subject: "sub-1"})
	g.f.Provider.Profile = domain.Profile{Subject: "sub-1", Email: "ada@example.com", EmailVerified: true}
	state, binding := g.start(t, "google", "/proyectos?x=1")

	rec := g.do(http.MethodGet, "/api/v1/auth/oauth/google/callback?state="+url.QueryEscape(state)+"&code=c", "", binding)
	loc := location(t, rec)
	if loc.Scheme+"://"+loc.Host+loc.Path != "https://app.example/auth/callback" || loc.Query().Get("redirect_to") != "/proyectos?x=1" {
		t.Fatalf("redirect = %s", rec.Header().Get("Location"))
	}
	if len(g.w.cookies) != 1 {
		t.Fatal("the refresh cookie must be set through the session writer")
	}
	for _, leak := range []string{"access-", "refresh-"} {
		if strings.Contains(rec.Header().Get("Location"), leak) {
			t.Fatal("no token may appear in a redirect")
		}
	}
	if cleared := cookieNamed(rec, "corelog_oauth_state"); cleared == nil || cleared.MaxAge >= 0 {
		t.Fatal("the binding cookie is cleared once spent")
	}
}

func TestCallbackMapsFailuresToLoginCodes(t *testing.T) {
	cases := []struct {
		name    string
		profile domain.Profile
		setup   func(g *rig)
		want    string
	}{
		{"unverified", domain.Profile{Subject: "s", Email: "a@x.io"}, nil, "email_unverified"},
		{"account exists", domain.Profile{Subject: "new", Email: "ada@example.com", EmailVerified: true}, func(g *rig) {
			g.f.Accounts.Add(port.Account{Email: "ada@example.com", Active: true})
		}, "account_exists"},
		{"disabled", domain.Profile{Subject: "s", Email: "a@x.io", EmailVerified: true}, func(g *rig) {
			id := g.f.Accounts.Add(port.Account{Email: "a@x.io", Active: true})
			_ = g.f.Identities.Insert(t.Context(), domain.Identity{UserID: id, Provider: domain.ProviderGoogle, Subject: "s"})
			g.f.Accounts.Deactivate(id)
		}, "account_disabled"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := newRig(t, fedhttp.Limits{})
			if c.setup != nil {
				c.setup(g)
			}
			g.f.Provider.Profile = c.profile
			state, binding := g.start(t, "google", "/")
			rec := g.do(http.MethodGet, "/api/v1/auth/oauth/google/callback?state="+state+"&code=c", "", binding)
			if got := location(t, rec).Query().Get("error"); got != c.want {
				t.Fatalf("error = %q, want %q", got, c.want)
			}
		})
	}
}

func TestSecondFactorCallbackSetsChallengeCookie(t *testing.T) {
	g := newRig(t, fedhttp.Limits{})
	owner := g.f.Accounts.Add(port.Account{Email: "ada@example.com", Active: true})
	_ = g.f.Identities.Insert(t.Context(), domain.Identity{UserID: owner, Provider: domain.ProviderGoogle, Subject: "sub-1"})
	g.f.Second.Enable(owner)
	g.f.Provider.Profile = domain.Profile{Subject: "sub-1", Email: "ada@example.com", EmailVerified: true}
	state, binding := g.start(t, "google", "/")

	rec := g.do(http.MethodGet, "/api/v1/auth/oauth/google/callback?state="+state+"&code=c", "", binding)
	if loc := location(t, rec); loc.Path != "/auth/login" || loc.Query().Get("step") != "two_factor" {
		t.Fatalf("redirect = %s", rec.Header().Get("Location"))
	}
	c := cookieNamed(rec, "corelog_oauth_2fa")
	if c == nil || !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteLaxMode || c.Value == "" {
		t.Fatalf("challenge cookie attributes wrong: %+v", c)
	}
	if len(g.w.cookies) != 0 {
		t.Fatal("no refresh cookie before the second factor")
	}

	two := g.do(http.MethodPost, "/api/v1/auth/oauth/2fa", `{"code":"123456"}`, c)
	if two.Code != http.StatusOK || len(g.w.cookies) != 1 || len(g.w.bodies) != 1 {
		t.Fatalf("second factor: %d %s", two.Code, two.Body.String())
	}
}

func TestSignupProfileAndCompletion(t *testing.T) {
	g := newRig(t, fedhttp.Limits{})
	g.f.Provider.Profile = domain.Profile{Subject: "sub-9", Email: "grace@example.com", EmailVerified: true, FirstName: "Grace", LastName: "Hopper"}
	state, binding := g.start(t, "google", "/")
	rec := g.do(http.MethodGet, "/api/v1/auth/oauth/google/callback?state="+state+"&code=c", "", binding)
	signup := cookieNamed(rec, "corelog_oauth_signup")
	if signup == nil {
		t.Fatal("signup cookie missing")
	}

	view := g.do(http.MethodGet, "/api/v1/auth/oauth/signup", "", signup)
	if view.Code != http.StatusOK || !strings.Contains(view.Body.String(), "grace@example.com") {
		t.Fatalf("profile: %d %s", view.Code, view.Body.String())
	}

	done := g.do(http.MethodPost, "/api/v1/auth/oauth/signup", `{"first_name":"Grace","last_name":"Hopper","locale":"en"}`, signup)
	if done.Code != http.StatusOK || len(g.w.cookies) != 1 {
		t.Fatalf("signup: %d %s", done.Code, done.Body.String())
	}
	if cleared := cookieNamed(done, "corelog_oauth_signup"); cleared == nil || cleared.MaxAge >= 0 {
		t.Fatal("the sign-up cookie is cleared once spent")
	}
}

func TestBodiesAreDecodedStrictly(t *testing.T) {
	g := newRig(t, fedhttp.Limits{})
	if rec := g.do(http.MethodPost, "/api/v1/auth/oauth/2fa", `{"code":"1","extra":true}`); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("unknown field on 2fa: %d", rec.Code)
	}
	if rec := g.do(http.MethodPost, "/api/v1/auth/oauth/signup", `{"first_name":"A","admin":true}`); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("unknown field on signup: %d", rec.Code)
	}
}

func TestCallbacksAndSignupAreRateLimited(t *testing.T) {
	clk := clock.RealClock{}
	g := newRig(t, fedhttp.Limits{
		Callback: ratelimit.New(ratelimit.PerMinute(1), clk),
		Signup:   ratelimit.New(ratelimit.PerMinute(1), clk),
	})
	g.do(http.MethodGet, "/api/v1/auth/oauth/google/callback?state=x", "")
	if rec := g.do(http.MethodGet, "/api/v1/auth/oauth/google/callback?state=x", ""); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("second callback must be limited, got %d", rec.Code)
	}
	g.do(http.MethodPost, "/api/v1/auth/oauth/signup", `{}`)
	if rec := g.do(http.MethodPost, "/api/v1/auth/oauth/signup", `{}`); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("second signup must be limited, got %d", rec.Code)
	}
}

func TestProvidersListsPasswordFlagAndEnabledProviders(t *testing.T) {
	g := newRig(t, fedhttp.Limits{})
	rec := g.do(http.MethodGet, "/api/v1/meta/auth-providers", "")
	var body struct {
		Data struct {
			Password  bool `json:"password"`
			Providers []struct {
				ID string `json:"id"`
			} `json:"providers"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v %s", err, rec.Body.String())
	}
	if !body.Data.Password || len(body.Data.Providers) != 2 {
		t.Fatalf("providers = %+v", body.Data)
	}
}

func TestIdentitiesRequireSignIn(t *testing.T) {
	g := newRig(t, fedhttp.Limits{})
	if rec := g.do(http.MethodGet, "/api/v1/users/me/identities", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("identities without token: %d", rec.Code)
	}
	if rec := g.do(http.MethodDelete, "/api/v1/users/me/identities/google", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("unlink without token: %d", rec.Code)
	}
}
