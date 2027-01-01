// Package http exposes the federated sign-in: the provider list, the authorization redirects and their callbacks,
// the sign-up and the second factor that follow a first sign-in, and the linked identities of a signed-in user.
package http

import (
	"net/http"
	"net/url"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/federation/application/port"
	"github.com/jhonsferg/corelog/modules/federation/application/usecase"
	"github.com/jhonsferg/corelog/modules/federation/domain"
	"github.com/jhonsferg/corelog/platform/apperror"
	"github.com/jhonsferg/corelog/platform/httpresponse"
	appmw "github.com/jhonsferg/corelog/platform/middleware"
	"github.com/jhonsferg/corelog/platform/ratelimit"
	"github.com/jhonsferg/corelog/platform/validation"
)

// SessionWriter is what the HTTP layer needs from the user module to answer a sign-in: the refresh cookie and the
// login body. It is implemented over the user handler in cmd/internal/app.
type SessionWriter interface {
	SetRefreshCookie(w http.ResponseWriter, t port.SessionTokens)
	WriteSession(w http.ResponseWriter, r *http.Request, t port.SessionTokens) error
}

// Limits holds one limiter per abuse sensitive endpoint. A nil limiter allows everything.
type Limits struct {
	Start     *ratelimit.Limiter
	Callback  *ratelimit.Limiter
	Signup    *ratelimit.Limiter
	TwoFactor *ratelimit.Limiter
}

// Options configure the handler.
type Options struct {
	// WebBase is the public address of the web application; the browser is sent back there.
	WebBase string
	// SecureCookie sets the Secure flag of the cookies, like the refresh cookie.
	SecureCookie bool
	// JWTSecret authenticates the endpoints of the signed-in user.
	JWTSecret string
	Limits    Limits
	// ClientIP resolves the address used for rate limits and the audit evidence.
	ClientIP func(*http.Request) string
}

// Handler serves the federated sign-in endpoints.
type Handler struct {
	svc      *usecase.Service
	sessions SessionWriter
	opts     Options
}

// NewHandler returns the handler.
func NewHandler(svc *usecase.Service, sessions SessionWriter, opts Options) *Handler {
	return &Handler{svc: svc, sessions: sessions, opts: opts}
}

// Cookie names and the path that carries them: the callbacks and the sign-up and challenge steps all live under it.
const (
	bindingCookie   = "corelog_oauth_state"
	signupCookie    = "corelog_oauth_signup"
	challengeCookie = "corelog_oauth_2fa"
	cookiePath      = "/api/v1/auth/oauth"
	// cookieMaxAge is the lifetime of the cookies: the same 10 minutes as the pending records.
	cookieMaxAge = int(domain.PendingTTL / time.Second)
)

// RegisterRoutes mounts the endpoints on the router of the API.
func (h *Handler) RegisterRoutes(r chi.Router) {
	auth := appmw.Authenticate(h.opts.JWTSecret)

	r.Get("/meta/auth-providers", h.Providers)
	r.Get("/auth/oauth/{provider}/start", h.Start)
	r.Get("/auth/oauth/{provider}/callback", h.Callback)
	r.Post("/auth/oauth/2fa", h.TwoFactor)
	r.Get("/auth/oauth/signup", h.SignupProfile)
	r.Post("/auth/oauth/signup", h.Signup)
	r.With(auth).Get("/users/me/identities", h.Identities)
	r.With(auth).Post("/users/me/identities/{provider}/link", h.LinkStart)
	r.With(auth).Delete("/users/me/identities/{provider}", h.Unlink)
}

func (h *Handler) ip(r *http.Request) string {
	if h.opts.ClientIP != nil {
		return h.opts.ClientIP(r)
	}
	return appmw.ClientIP(r)
}

func (h *Handler) setCookie(w http.ResponseWriter, name, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     cookiePath,
		MaxAge:   maxAge,
		Secure:   h.opts.SecureCookie,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}

func (h *Handler) clearCookie(w http.ResponseWriter, name string) { h.setCookie(w, name, "", -1) }

func cookieValue(r *http.Request, name string) string {
	c, err := r.Cookie(name)
	if err != nil {
		return ""
	}
	return c.Value
}

// redirect sends the browser to a page of the web application.
func (h *Handler) redirect(w http.ResponseWriter, r *http.Request, path string, query url.Values) {
	target := h.opts.WebBase + path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	http.Redirect(w, r, target, http.StatusFound)
}

// Providers lists the password flag and the enabled providers.
func (h *Handler) Providers(w http.ResponseWriter, _ *http.Request) {
	password, providers := h.svc.Meta()
	out := make([]providerResponse, 0, len(providers))
	for _, p := range providers {
		out = append(out, providerResponse{ID: string(p.ID), Name: p.Name})
	}
	httpresponse.JSON(w, http.StatusOK, providersResponse{Password: password, Providers: out})
}

// Start redirects the browser to the provider. The binding cookie ties the callback to this browser.
func (h *Handler) Start(w http.ResponseWriter, r *http.Request) {
	if !ratelimit.Check(h.opts.Limits.Start, w, "oauth-start:"+h.ip(r)) {
		return
	}
	provider, ok := domain.ParseProvider(chi.URLParam(r, "provider"))
	if !ok {
		httpresponse.Error(w, domain.ErrProviderDisabled)
		return
	}
	res, err := h.svc.Start(r.Context(), usecase.StartInput{
		Provider:   provider,
		RedirectTo: r.URL.Query().Get("redirect_to"),
	})
	if err != nil {
		httpresponse.Error(w, err)
		return
	}
	h.setCookie(w, bindingCookie, res.Binding, cookieMaxAge)
	http.Redirect(w, r, res.URL, http.StatusFound)
}

// Callback receives the provider. It always answers with a redirect into the web application: the outcome is in
// the path and the query, never a token.
func (h *Handler) Callback(w http.ResponseWriter, r *http.Request) {
	provider, ok := domain.ParseProvider(chi.URLParam(r, "provider"))
	if !ok {
		h.redirect(w, r, "/auth/login", url.Values{"error": {codeOf(domain.ErrSignInFailed)}})
		return
	}
	if !ratelimit.Check(h.opts.Limits.Callback, w, "oauth-callback:"+h.ip(r)) {
		return
	}
	binding := cookieValue(r, bindingCookie)
	h.clearCookie(w, bindingCookie) // spent whatever the outcome

	q := r.URL.Query()
	res, err := h.svc.Callback(r.Context(), usecase.CallbackInput{
		Provider:      provider,
		State:         q.Get("state"),
		Code:          q.Get("code"),
		ProviderError: q.Get("error"),
		Binding:       binding,
		Meta:          port.SessionMeta{UserAgent: r.UserAgent(), IP: h.ip(r)},
	})
	if err != nil {
		if res.Linking {
			h.redirect(w, r, "/profile", url.Values{"error": {"link_failed"}})
			return
		}
		h.redirect(w, r, "/auth/login", url.Values{"error": {codeOf(err)}})
		return
	}

	switch res.Outcome {
	case usecase.OutcomeLinked:
		h.redirect(w, r, "/profile", url.Values{"linked": {string(provider)}})
	case usecase.OutcomeSignedIn:
		h.sessions.SetRefreshCookie(w, res.Session)
		h.redirect(w, r, "/auth/callback", url.Values{"redirect_to": {res.RedirectTo}})
	case usecase.OutcomeSignupRequired:
		h.setCookie(w, signupCookie, res.Token, cookieMaxAge)
		h.redirect(w, r, "/auth/complete-profile", nil)
	case usecase.OutcomeTwoFactorRequired:
		h.setCookie(w, challengeCookie, res.Token, cookieMaxAge)
		h.redirect(w, r, "/auth/login", url.Values{"step": {"two_factor"}})
	default:
		h.redirect(w, r, "/auth/login", url.Values{"error": {codeOf(domain.ErrSignInFailed)}})
	}
}

// codeOf maps a failure of the callback to the code the login page shows.
func codeOf(err error) string {
	switch apperror.CodeOf(err) {
	case domain.ErrProviderDenied.Code:
		return "provider_denied"
	case domain.ErrEmailUnverified.Code:
		return "email_unverified"
	case domain.ErrAccountDisabled.Code:
		return "account_disabled"
	case domain.ErrAccountExists.Code:
		return "account_exists"
	default:
		return "sign_in_failed"
	}
}

// TwoFactor completes a sign-in that waits for its second factor, with the challenge cookie.
func (h *Handler) TwoFactor(w http.ResponseWriter, r *http.Request) {
	if !ratelimit.Check(h.opts.Limits.TwoFactor, w, "oauth-2fa:"+h.ip(r)) {
		return
	}
	var req twoFactorRequest
	if err := validation.DecodeStrict(r.Body, &req); err != nil {
		httpresponse.Error(w, apperror.New(apperror.KindValidation, "invalid request body"))
		return
	}
	if err := validation.Struct(req); err != nil {
		httpresponse.Error(w, validation.Failed(req, err))
		return
	}
	tokens, err := h.svc.CompleteTwoFactor(r.Context(), usecase.TwoFactorInput{
		Token:        cookieValue(r, challengeCookie),
		Code:         req.Code,
		RecoveryCode: req.RecoveryCode,
		Meta:         port.SessionMeta{UserAgent: r.UserAgent(), IP: h.ip(r)},
	})
	if err != nil {
		httpresponse.Error(w, err)
		return
	}
	h.clearCookie(w, challengeCookie)
	h.sessions.SetRefreshCookie(w, tokens)
	if err := h.sessions.WriteSession(w, r, tokens); err != nil {
		httpresponse.Error(w, err)
	}
}

// SignupProfile returns what the sign-up form starts with, from the sign-up cookie. It does not spend it.
func (h *Handler) SignupProfile(w http.ResponseWriter, r *http.Request) {
	view, err := h.svc.SignupProfile(r.Context(), cookieValue(r, signupCookie))
	if err != nil {
		httpresponse.Error(w, err)
		return
	}
	httpresponse.JSON(w, http.StatusOK, signupProfileResponse{
		Provider:  string(view.Provider),
		Email:     view.Email,
		FirstName: view.FirstName,
		LastName:  view.LastName,
	})
}

// Signup completes the profile of a first sign-in and opens the session, like a sign-in does.
func (h *Handler) Signup(w http.ResponseWriter, r *http.Request) {
	if !ratelimit.Check(h.opts.Limits.Signup, w, "oauth-signup:"+h.ip(r)) {
		return
	}
	var req signupRequest
	if err := validation.DecodeStrict(r.Body, &req); err != nil {
		httpresponse.Error(w, apperror.New(apperror.KindValidation, "invalid request body"))
		return
	}
	if err := validation.Struct(req); err != nil {
		httpresponse.Error(w, validation.Failed(req, err))
		return
	}
	res, err := h.svc.CompleteSignup(r.Context(), usecase.SignupInput{
		Token:     cookieValue(r, signupCookie),
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Phone:     req.Phone.toPort(),
		Locale:    req.Locale,
		Consents:  req.consentRefs(),
		IP:        h.ip(r),
		UserAgent: r.UserAgent(),
	})
	if err != nil {
		httpresponse.Error(w, err)
		return
	}
	h.clearCookie(w, signupCookie)
	h.sessions.SetRefreshCookie(w, res.Session)
	if err := h.sessions.WriteSession(w, r, res.Session); err != nil {
		httpresponse.Error(w, err)
	}
}

// currentUser returns the signed-in user or writes the 401 answer.
func currentUser(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, ok := appmw.UserIDFromContext(r.Context())
	if !ok {
		httpresponse.Error(w, apperror.New(apperror.KindUnauthorized, "not authenticated"))
	}
	return id, ok
}

// Identities lists the providers linked to the signed-in user and whether a password is set.
func (h *Handler) Identities(w http.ResponseWriter, r *http.Request) {
	userID, ok := currentUser(w, r)
	if !ok {
		return
	}
	view, err := h.svc.Identities(r.Context(), userID)
	if err != nil {
		httpresponse.Error(w, err)
		return
	}
	items := make([]identityResponse, 0, len(view.Identities))
	for _, id := range view.Identities {
		items = append(items, identityResponse{Provider: string(id.Provider), Email: id.Email, LinkedAt: id.LinkedAt.Format(time.RFC3339)})
	}
	httpresponse.JSON(w, http.StatusOK, identitiesResponse{PasswordSet: view.PasswordSet, Identities: items})
}

// LinkStart answers the URL the browser follows to link a provider. The state is bound to the signed-in user.
func (h *Handler) LinkStart(w http.ResponseWriter, r *http.Request) {
	userID, ok := currentUser(w, r)
	if !ok || !ratelimit.Check(h.opts.Limits.Start, w, "oauth-start:"+h.ip(r)) {
		return
	}
	provider, ok := domain.ParseProvider(chi.URLParam(r, "provider"))
	if !ok {
		httpresponse.Error(w, domain.ErrProviderDisabled)
		return
	}
	sessionID, _ := appmw.SessionIDFromContext(r.Context())
	res, err := h.svc.Start(r.Context(), usecase.StartInput{Provider: provider, LinkUserID: &userID, LinkSessionID: sessionID})
	if err != nil {
		httpresponse.Error(w, err)
		return
	}
	h.setCookie(w, bindingCookie, res.Binding, cookieMaxAge)
	httpresponse.JSON(w, http.StatusOK, linkResponse{URL: res.URL})
}

// Unlink removes the link to a provider.
func (h *Handler) Unlink(w http.ResponseWriter, r *http.Request) {
	userID, ok := currentUser(w, r)
	if !ok {
		return
	}
	provider, ok := domain.ParseProvider(chi.URLParam(r, "provider"))
	if !ok {
		httpresponse.Error(w, domain.ErrIdentityNotFound)
		return
	}
	if err := h.svc.Unlink(r.Context(), userID, provider); err != nil {
		httpresponse.Error(w, err)
		return
	}
	httpresponse.JSON(w, http.StatusNoContent, nil)
}
