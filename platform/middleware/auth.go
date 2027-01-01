package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync/atomic"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/platform/apperror"
	"github.com/jhonsferg/corelog/platform/authtoken"
	"github.com/jhonsferg/corelog/platform/httpresponse"
)

// SessionValidator confirms that the session is still active for the user: not revoked, not expired
// and with the account not deactivated. It returns an error otherwise.
type SessionValidator func(ctx context.Context, sessionID, userID uuid.UUID) error

var sessionValidator atomic.Pointer[SessionValidator]

// SetSessionValidator registers the session validator for the whole process. It is called once at
// startup (composition root). Without a validator, the middleware accepts any signed JWT (stateless mode).
func SetSessionValidator(v SessionValidator) {
	if v == nil {
		sessionValidator.Store(nil)
		return
	}
	sessionValidator.Store(&v)
}

func Authenticate(secret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			token, ok := strings.CutPrefix(header, "Bearer ")
			if !ok || token == "" {
				httpresponse.Error(w, apperror.New(apperror.KindUnauthorized, "not authenticated"))
				return
			}

			if isAPIToken(token) {
				authenticateToken(w, r, token, next)
				return
			}

			claims, err := authtoken.ParseContext(r.Context(), secret, token)
			if err != nil {
				httpresponse.Error(w, unauthenticatedError(err))
				return
			}

			ctx := context.WithValue(r.Context(), userIDContextKey, claims.UserID)
			ctx = context.WithValue(ctx, roleContextKey, claims.Role)

			if v := sessionValidator.Load(); v != nil {
				sid := claims.SessionID()
				if sid == uuid.Nil || (*v)(ctx, sid, claims.UserID) != nil {
					httpresponse.Error(w, apperror.New(apperror.KindUnauthorized, "not authenticated"))
					return
				}
				ctx = context.WithValue(ctx, sessionIDContextKey, sid)
			}
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// OptionalAuthenticate identifies the caller when the request carries a valid session token, and lets every
// other request through without an identity. It is for routes that must answer whoever asks, such as sign-out:
// an expired, forged, API or revoked token identifies nobody there instead of being refused. A session token
// is checked against the session validator exactly as Authenticate checks it.
func OptionalAuthenticate(secret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
			if !ok || token == "" || isAPIToken(token) {
				next.ServeHTTP(w, r)
				return
			}
			claims, err := authtoken.ParseContext(r.Context(), secret, token)
			if err != nil {
				next.ServeHTTP(w, r)
				return
			}

			ctx := context.WithValue(r.Context(), userIDContextKey, claims.UserID)
			ctx = context.WithValue(ctx, roleContextKey, claims.Role)

			if v := sessionValidator.Load(); v != nil {
				sid := claims.SessionID()
				if sid == uuid.Nil || (*v)(ctx, sid, claims.UserID) != nil {
					next.ServeHTTP(w, r)
					return
				}
				ctx = context.WithValue(ctx, sessionIDContextKey, sid)
			}
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// unauthenticatedError answers a token that did not verify. An expired token carries the code
// auth.token_expired so that the client can refresh it; every other failure keeps the plain message.
func unauthenticatedError(err error) error {
	if errors.Is(err, authtoken.ErrTokenExpired) {
		return apperror.WithCode(apperror.KindUnauthorized, "auth.token_expired", "not authenticated")
	}
	return apperror.New(apperror.KindUnauthorized, "not authenticated")
}

func RequireRole(allowed ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			role, ok := RoleFromContext(r.Context())
			if !ok {
				httpresponse.Error(w, apperror.New(apperror.KindForbidden, "forbidden"))
				return
			}
			for _, a := range allowed {
				if role == a {
					next.ServeHTTP(w, r)
					return
				}
			}
			httpresponse.Error(w, apperror.New(apperror.KindForbidden, "forbidden"))
		})
	}
}
