package http

import (
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/user/application/port"
	"github.com/jhonsferg/corelog/modules/user/domain"
	"github.com/jhonsferg/corelog/platform/apperror"
	"github.com/jhonsferg/corelog/platform/authtoken"
	"github.com/jhonsferg/corelog/platform/httpresponse"
)

const (
	refreshCookieName = "corelog_refresh"
	// refreshCookiePath keeps the cookie away from every route but the authentication ones.
	refreshCookiePath = "/api/v1/auth"
)

// RefreshSettings configure renewable sessions.
type RefreshSettings struct {
	// Lifetime is how long a sign-in can be renewed.
	Lifetime time.Duration
	// SecureCookie sets the Secure flag; only off for local http development.
	SecureCookie bool
}

// WithRefresh makes sign-ins renewable: they set the refresh cookie and report when the access token expires.
func (h *Handler) WithRefresh(svc port.RefreshService, settings RefreshSettings) *Handler {
	h.refresh = svc
	h.refreshSettings = settings
	return h
}

// sessionTTL is how long a new session lasts: the access token alone, or the whole renewal period.
func (h *Handler) sessionTTL() time.Duration {
	if h.refresh == nil {
		return h.jwtExpiration
	}
	return max(h.refreshSettings.Lifetime, h.jwtExpiration)
}

// startRefresh sets the first refresh cookie of a new session.
func (h *Handler) startRefresh(w http.ResponseWriter, r *http.Request, sessionID uuid.UUID, expiresAt time.Time) error {
	if h.refresh == nil {
		return nil
	}
	raw, err := h.refresh.Issue(r.Context(), sessionID, expiresAt)
	if err != nil {
		return err
	}
	h.setRefreshCookie(w, raw, int(h.sessionTTL().Seconds()))
	return nil
}

// Refresh spends the refresh cookie and answers a new access token in the shape of a sign-in.
func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(refreshCookieName)
	if h.refresh == nil || err != nil || cookie.Value == "" {
		httpresponse.Error(w, domain.ErrRefreshInvalid)
		return
	}
	rotation, err := h.refresh.Rotate(r.Context(), cookie.Value)
	if err != nil {
		if errors.Is(err, domain.ErrRefreshInvalid) {
			h.setRefreshCookie(w, "", -1)
		}
		httpresponse.Error(w, err)
		return
	}
	user, err := h.service.GetByID(r.Context(), rotation.UserID)
	if err != nil {
		httpresponse.Error(w, err)
		return
	}
	token, err := authtoken.GenerateWithSession(h.jwtSecret, h.jwtExpiration, user.ID, string(user.Role), rotation.SessionID)
	if err != nil {
		httpresponse.Error(w, apperror.Wrap(apperror.KindInternal, "failed to issue token", err))
		return
	}
	h.setRefreshCookie(w, rotation.Token, int(h.sessionTTL().Seconds()))
	h.writeSession(w, r, token, user)
}

func (h *Handler) setRefreshCookie(w http.ResponseWriter, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name:     refreshCookieName,
		Value:    value,
		Path:     refreshCookiePath,
		MaxAge:   maxAge,
		Secure:   h.refreshSettings.SecureCookie,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	})
}
