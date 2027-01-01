package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/platform/authtoken"
)

func TestOptionalAuthenticateIdentifiesOnlyValidActiveSessions(t *testing.T) {
	userID := uuid.New()
	activeSession := uuid.New()
	revokedSession := uuid.New()
	SetSessionValidator(func(_ context.Context, sessionID, uid uuid.UUID) error {
		if sessionID == activeSession && uid == userID {
			return nil
		}
		return errors.New("revoked")
	})
	t.Cleanup(func() { SetSessionValidator(nil) })

	var gotUser uuid.UUID
	var gotSession uuid.UUID
	var gotIdentity, gotSessionOK bool
	handler := OptionalAuthenticate(sessionTestSecret)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUser, gotIdentity = UserIDFromContext(r.Context())
		gotSession, gotSessionOK = SessionIDFromContext(r.Context())
		w.WriteHeader(http.StatusNoContent)
	}))

	sign := func(session uuid.UUID, ttl time.Duration) string {
		tok, err := authtoken.GenerateWithSession(sessionTestSecret, ttl, userID, "requester", session)
		if err != nil {
			t.Fatal(err)
		}
		return tok
	}

	cases := []struct {
		name         string
		authorize    string
		wantIdentity bool
	}{
		{"no header", "", false},
		{"not a bearer", "Basic abc", false},
		{"active session", "Bearer " + sign(activeSession, time.Hour), true},
		{"revoked session", "Bearer " + sign(revokedSession, time.Hour), false},
		{"expired token", "Bearer " + sign(activeSession, -time.Minute), false},
		{"forged token", "Bearer not-a-jwt", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gotIdentity, gotSessionOK = false, false
			req := httptest.NewRequest(http.MethodPost, "/", nil)
			if tc.authorize != "" {
				req.Header.Set("Authorization", tc.authorize)
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != http.StatusNoContent {
				t.Fatalf("status %d: the route must answer every caller", rec.Code)
			}
			if gotIdentity != tc.wantIdentity {
				t.Fatalf("identity = %v, want %v", gotIdentity, tc.wantIdentity)
			}
			if tc.wantIdentity && (gotUser != userID || !gotSessionOK || gotSession != activeSession) {
				t.Fatalf("user %v session %v (%v), want user %v session %v", gotUser, gotSession, gotSessionOK, userID, activeSession)
			}
		})
	}
}
