package http_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	userhttp "github.com/jhonsferg/corelog/modules/user/adapter/in/http"
	"github.com/jhonsferg/corelog/modules/user/application/port"
	"github.com/jhonsferg/corelog/modules/user/application/usecase"
	"github.com/jhonsferg/corelog/modules/user/domain"
	"github.com/jhonsferg/corelog/platform/apperror"
	"github.com/jhonsferg/corelog/platform/authtoken"
	"github.com/jhonsferg/corelog/platform/clock"
	appmw "github.com/jhonsferg/corelog/platform/middleware"
)

const logoutSecret = "test-secret-key-that-is-long-enough-32-bytes"

// memoryRefreshRepo keeps refresh tokens by digest, reporting the owner and expiry of their session as the
// SQL repository does. failFind simulates an unavailable database.
type memoryRefreshRepo struct {
	tokens   map[string]*domain.RefreshToken
	sessions *memorySessionRepo
	failFind error
}

func (r *memoryRefreshRepo) Create(_ context.Context, t *domain.RefreshToken) error {
	copied := *t
	r.tokens[t.Hash] = &copied
	return nil
}

func (r *memoryRefreshRepo) FindByHash(_ context.Context, hash string) (*domain.RefreshToken, error) {
	if r.failFind != nil {
		return nil, r.failFind
	}
	t, ok := r.tokens[hash]
	if !ok {
		return nil, domain.ErrRefreshInvalid
	}
	copied := *t
	if s, ok := r.sessions.sessions[t.SessionID]; ok {
		copied.UserID = s.UserID
		copied.SessionExpiresAt = s.ExpiresAt
	}
	return &copied, nil
}

func (r *memoryRefreshRepo) MarkUsed(_ context.Context, id uuid.UUID, now time.Time) (bool, error) {
	for _, t := range r.tokens {
		if t.ID == id {
			if t.UsedAt != nil {
				return false, nil
			}
			t.UsedAt = &now
			return true, nil
		}
	}
	return false, nil
}

var _ port.RefreshTokenRepository = (*memoryRefreshRepo)(nil)

// inlineTx runs transactions in place: the tests have no database.
type inlineTx struct{}

func (inlineTx) InTx(ctx context.Context, fn func(ctx context.Context) error) error { return fn(ctx) }

// recordedRevocations keeps the sessions announced as revoked.
type recordedRevocations struct {
	revoked []uuid.UUID
}

func (r *recordedRevocations) NewLogin(context.Context, port.LoginInfo) {}

func (r *recordedRevocations) SessionRevoked(_ context.Context, _, sessionID uuid.UUID) {
	r.revoked = append(r.revoked, sessionID)
}

func (r *recordedRevocations) OthersRevoked(context.Context, uuid.UUID, uuid.UUID) {}

// logoutFixture is a router with sessions that can be renewed, and one registered user.
type logoutFixture struct {
	t        *testing.T
	router   *chi.Mux
	sessions *memorySessionRepo
	tokens   *memoryRefreshRepo
	events   *recordedRevocations
	email    string
	password string
}

func newLogoutFixture(t *testing.T) *logoutFixture {
	t.Helper()
	sessions := newMemorySessionRepo()
	tokens := &memoryRefreshRepo{tokens: make(map[string]*domain.RefreshToken), sessions: sessions}
	service := usecase.NewUserService(newMemoryUserRepo(), sessions)
	handler := userhttp.NewHandler(service, logoutSecret, time.Hour)
	refresh := usecase.NewRefreshService(tokens, sessions, inlineTx{}, clock.RealClock{}, time.Hour)
	events := &recordedRevocations{}
	handler.WithRefresh(refresh, userhttp.RefreshSettings{Lifetime: 24 * time.Hour}).WithSessionEvents(events)

	router := chi.NewRouter()
	handler.RegisterRoutes(router)
	appmw.SetSessionValidator(sessions.Validate)
	t.Cleanup(func() { appmw.SetSessionValidator(nil) })

	fx := &logoutFixture{t: t, router: router, sessions: sessions, tokens: tokens, events: events,
		email: "salida@example.com", password: "Tr1cky-Pass9x"}
	if rec := doJSON(t, router, http.MethodPost, "/auth/register",
		`{"name":"Salida","email":"`+fx.email+`","password":"`+fx.password+`","password_confirmation":"`+fx.password+`"}`, ""); rec.Code != http.StatusCreated {
		t.Fatalf("register: %d %s", rec.Code, rec.Body.String())
	}
	return fx
}

// signIn logs in and returns the access token, the refresh cookie and the id of the session it opened.
func (fx *logoutFixture) signIn() (string, *http.Cookie, uuid.UUID) {
	fx.t.Helper()
	before := make(map[uuid.UUID]bool, len(fx.sessions.sessions))
	for id := range fx.sessions.sessions {
		before[id] = true
	}
	rec := doJSON(fx.t, fx.router, http.MethodPost, "/auth/login", `{"email":"`+fx.email+`","password":"`+fx.password+`"}`, "")
	if rec.Code != http.StatusOK {
		fx.t.Fatalf("login: %d %s", rec.Code, rec.Body.String())
	}
	var cookie *http.Cookie
	for _, c := range rec.Result().Cookies() {
		if c.Name == "corelog_refresh" {
			cookie = c
		}
	}
	if cookie == nil {
		fx.t.Fatal("login must set the refresh cookie")
	}
	var session uuid.UUID
	for id := range fx.sessions.sessions {
		if !before[id] {
			session = id
		}
	}
	var body struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		fx.t.Fatal(err)
	}
	return body.Data.Token, cookie, session
}

func (fx *logoutFixture) logout(bearer string, cookie *http.Cookie) *httptest.ResponseRecorder {
	fx.t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/auth/logout", bytes.NewBuffer(nil))
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	fx.router.ServeHTTP(rec, req)
	return rec
}

func (fx *logoutFixture) refresh(cookie *http.Cookie) *httptest.ResponseRecorder {
	fx.t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/auth/refresh", bytes.NewBuffer(nil))
	req.AddCookie(cookie)
	rec := httptest.NewRecorder()
	fx.router.ServeHTTP(rec, req)
	return rec
}

func (fx *logoutFixture) requireClosed(session uuid.UUID) {
	fx.t.Helper()
	if s := fx.sessions.sessions[session]; s == nil || s.RevokedAt == nil {
		fx.t.Fatal("the session must be revoked")
	}
}

func (fx *logoutFixture) requireRevocations(want ...uuid.UUID) {
	fx.t.Helper()
	if len(fx.events.revoked) != len(want) {
		fx.t.Fatalf("announced revocations = %v, want %v", fx.events.revoked, want)
	}
	for i := range want {
		if fx.events.revoked[i] != want[i] {
			fx.t.Fatalf("announced revocations = %v, want %v", fx.events.revoked, want)
		}
	}
}

// requireRefused checks that the cookie can no longer renew a session.
func (fx *logoutFixture) requireRefused(cookie *http.Cookie) {
	fx.t.Helper()
	if rec := fx.refresh(cookie); rec.Code != http.StatusUnauthorized {
		fx.t.Fatalf("refresh after sign-out: %d %s", rec.Code, rec.Body.String())
	}
}

func requireCleared(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	for _, c := range rec.Result().Cookies() {
		if c.Name == "corelog_refresh" && c.Value == "" && c.MaxAge < 0 {
			return
		}
	}
	t.Fatalf("the refresh cookie must be cleared: %v", rec.Result().Cookies())
}

func requireNoContent(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status %d, want 204: %s", rec.Code, rec.Body.String())
	}
}

func TestLogout_ExpiredBearerWithCookieClosesTheCookieSession(t *testing.T) {
	fx := newLogoutFixture(t)
	_, cookie, session := fx.signIn()
	userID := fx.sessions.sessions[session].UserID
	expired, err := authtoken.GenerateWithSession(logoutSecret, -time.Minute, userID, "user", session)
	if err != nil {
		t.Fatal(err)
	}

	rec := fx.logout(expired, cookie)
	requireNoContent(t, rec)
	requireCleared(t, rec)
	fx.requireClosed(session)
	fx.requireRevocations(session)
	fx.requireRefused(cookie)
}

func TestLogout_CookieOnlyClosesItsSession(t *testing.T) {
	fx := newLogoutFixture(t)
	_, cookie, session := fx.signIn()

	rec := fx.logout("", cookie)
	requireNoContent(t, rec)
	requireCleared(t, rec)
	fx.requireClosed(session)
	fx.requireRevocations(session)
	fx.requireRefused(cookie)
}

func TestLogout_BearerOnlyClosesItsSession(t *testing.T) {
	fx := newLogoutFixture(t)
	token, cookie, session := fx.signIn()

	rec := fx.logout(token, nil)
	requireNoContent(t, rec)
	requireCleared(t, rec)
	fx.requireClosed(session)
	fx.requireRevocations(session)
	fx.requireRefused(cookie)
}

func TestLogout_NeitherAnswersNoContentAndClosesNothing(t *testing.T) {
	fx := newLogoutFixture(t)
	_, cookie, session := fx.signIn()

	rec := fx.logout("", nil)
	requireNoContent(t, rec)
	requireCleared(t, rec)
	fx.requireRevocations()
	if s := fx.sessions.sessions[session]; s.RevokedAt != nil {
		t.Fatal("a sign-out without credentials must not close another session")
	}
	if rec := fx.refresh(cookie); rec.Code != http.StatusOK {
		t.Fatalf("the cookie must still renew: %d %s", rec.Code, rec.Body.String())
	}
}

func TestLogout_ReusedCookieStillClosesItsSession(t *testing.T) {
	fx := newLogoutFixture(t)
	_, first, session := fx.signIn()
	rotated := fx.refresh(first)
	if rotated.Code != http.StatusOK {
		t.Fatalf("refresh: %d %s", rotated.Code, rotated.Body.String())
	}
	var successor *http.Cookie
	for _, c := range rotated.Result().Cookies() {
		if c.Name == "corelog_refresh" {
			successor = c
		}
	}
	if successor == nil {
		t.Fatal("refresh must set the successor cookie")
	}

	rec := fx.logout("", first)
	requireNoContent(t, rec)
	requireCleared(t, rec)
	fx.requireClosed(session)
	fx.requireRevocations(session)
	fx.requireRefused(successor)
}

func TestLogout_BearerAndCookieOfTheSameSessionAnnounceItOnce(t *testing.T) {
	fx := newLogoutFixture(t)
	token, cookie, session := fx.signIn()

	requireNoContent(t, fx.logout(token, cookie))
	fx.requireRevocations(session)
}

func TestLogout_RevokedBearerIdentifiesNobody(t *testing.T) {
	fx := newLogoutFixture(t)
	token, _, session := fx.signIn()
	if err := fx.sessions.Revoke(context.Background(), fx.sessions.sessions[session].UserID, session, time.Now()); err != nil {
		t.Fatal(err)
	}

	requireNoContent(t, fx.logout(token, nil))
	fx.requireRevocations()
}

func TestLogout_InfrastructureErrorIsServerErrorAndClearsCookie(t *testing.T) {
	fx := newLogoutFixture(t)
	_, cookie, session := fx.signIn()
	fx.tokens.failFind = apperror.New(apperror.KindInternal, "database unavailable")

	rec := fx.logout("", cookie)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status %d, want 500: %s", rec.Code, rec.Body.String())
	}
	requireCleared(t, rec)
	if fx.sessions.sessions[session].RevokedAt != nil {
		t.Fatal("a failed lookup must not close the session")
	}
}
