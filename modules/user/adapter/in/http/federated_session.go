package http

import (
	"context"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/user/application/port"
	"github.com/jhonsferg/corelog/platform/authtoken"
)

// FederatedTokens are the credentials of a session opened for a federated sign-in.
type FederatedTokens struct {
	// AccessToken is the bearer token; ExpiresIn its lifetime in seconds.
	AccessToken string
	ExpiresIn   int64
	// RefreshToken is the renewal token of the refresh cookie; RefreshMaxAge is the cookie lifetime in seconds.
	RefreshToken  string
	RefreshMaxAge int
}

// OpenFederatedSession opens a session for an account that a federated provider verified. It does the same
// bookkeeping as a password sign-in: the session row, the first refresh token, the login guard and the new login
// alert. The caller checks the account state and the second factor before it calls this.
func (h *Handler) OpenFederatedSession(ctx context.Context, userID uuid.UUID, userAgent, ip string) (FederatedTokens, error) {
	user, err := h.service.GetByID(ctx, userID)
	if err != nil {
		return FederatedTokens{}, err
	}
	expiresAt := time.Now().Add(h.sessionTTL())
	sessionID, err := h.service.OpenSession(ctx, user.ID, userAgent, expiresAt)
	if err != nil {
		return FederatedTokens{}, err
	}
	token, err := authtoken.GenerateWithSession(h.jwtSecret, h.jwtExpiration, user.ID, string(user.Role), sessionID)
	if err != nil {
		return FederatedTokens{}, err
	}
	out := FederatedTokens{AccessToken: token, ExpiresIn: int64(h.jwtExpiration.Seconds())}
	if h.refresh != nil {
		raw, err := h.refresh.Issue(ctx, sessionID, expiresAt)
		if err != nil {
			return FederatedTokens{}, err
		}
		out.RefreshToken = raw
		out.RefreshMaxAge = int(h.sessionTTL().Seconds())
	}
	if h.sec.Guard != nil {
		_ = h.sec.Guard.RecordSuccess(ctx, user) // a failure here never blocks the sign-in
	}
	if h.events != nil {
		h.events.NewLogin(ctx, port.LoginInfo{UserID: user.ID, SessionID: sessionID, UserAgent: userAgent, IP: ip})
	}
	return out, nil
}

// SetFederatedRefreshCookie sets the refresh cookie of a federated session, with the same attributes as a
// password sign-in. Nothing is set when the sessions are not renewable.
func (h *Handler) SetFederatedRefreshCookie(w http.ResponseWriter, t FederatedTokens) {
	if h.refresh == nil || t.RefreshToken == "" {
		return
	}
	h.setRefreshCookie(w, t.RefreshToken, t.RefreshMaxAge)
}

// WriteFederatedSession writes the sign-in body of a federated session: the same shape as a password sign-in.
func (h *Handler) WriteFederatedSession(w http.ResponseWriter, r *http.Request, userID uuid.UUID, t FederatedTokens) error {
	user, err := h.service.GetByID(r.Context(), userID)
	if err != nil {
		return err
	}
	h.writeSession(w, r, t.AccessToken, user)
	return nil
}
