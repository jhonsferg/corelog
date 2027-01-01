package app

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	userpostgres "github.com/jhonsferg/corelog/modules/user/adapter/out/postgres"
	"github.com/jhonsferg/corelog/platform/authtoken"
	appmw "github.com/jhonsferg/corelog/platform/middleware"
)

func TestSessionRefresh(t *testing.T) {
	f := newAuthzFixture(t)
	appmw.SetSessionValidator(userpostgres.NewSessionRepository(f.db).Validate)
	t.Cleanup(func() { appmw.SetSessionValidator(nil) })
	const email, password = "renew.person@authz.test", "Sup3r-Secret-Pass!"
	status, raw := f.call(http.MethodPost, "/auth/register", "", map[string]any{
		"first_name": "Renew", "last_name": "Person", "email": email, "password": password, "password_confirmation": password,
		"phone": map[string]any{"country": "CO", "number": "3001234568"},
	})
	if status != http.StatusCreated {
		t.Fatalf("register: %d %s", status, truncate(raw, 200))
	}

	send := func(path, body, token string, cookie *http.Cookie) (*httptest.ResponseRecorder, *http.Cookie) {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/"+path, bytes.NewReader([]byte(body)))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		if cookie != nil {
			req.AddCookie(cookie)
		}
		rec := httptest.NewRecorder()
		f.router.ServeHTTP(rec, req)
		for _, c := range rec.Result().Cookies() {
			if c.Name == "corelog_refresh" {
				return rec, c
			}
		}
		return rec, nil
	}
	login := func() (string, *http.Cookie) {
		t.Helper()
		rec, cookie := send("login", `{"email":"`+email+`","password":"`+password+`"}`, "", nil)
		if rec.Code != http.StatusOK || cookie == nil {
			t.Fatalf("login: %d %s", rec.Code, rec.Body)
		}
		var out struct {
			Data struct {
				Token     string `json:"token"`
				ExpiresIn int    `json:"expires_in"`
			} `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || out.Data.ExpiresIn != 3600 {
			t.Fatalf("expires_in = %d (%v)", out.Data.ExpiresIn, err)
		}
		return out.Data.Token, cookie
	}
	refused := func(name string, cookie *http.Cookie, status int, code string) {
		t.Helper()
		rec, _ := send("refresh", "", "", cookie)
		if rec.Code != status || !strings.Contains(rec.Body.String(), code) {
			t.Fatalf("%s: %d %s", name, rec.Code, rec.Body)
		}
	}

	_, first := login()
	if !first.HttpOnly || !first.Secure || first.SameSite != http.SameSiteStrictMode || first.Path != "/api/v1/auth" {
		t.Fatalf("cookie attributes: %+v", first)
	}
	refused("without cookie", nil, http.StatusUnauthorized, "auth.refresh_invalid")

	rec, second := send("refresh", "", "", first)
	if rec.Code != http.StatusOK || second == nil || second.Value == first.Value {
		t.Fatalf("refresh: %d %s", rec.Code, rec.Body)
	}
	// A token spent a moment ago is another tab renewing: the session stays open.
	refused("just spent", first, http.StatusConflict, "auth.refresh_in_progress")
	rec, third := send("refresh", "", "", second)
	if rec.Code != http.StatusOK || third == nil {
		t.Fatalf("second refresh: %d %s", rec.Code, rec.Body)
	}

	// Spent long ago: the token was copied, so the whole session closes.
	if _, err := f.db.Exec(`UPDATE auth_refresh_tokens SET used_at = used_at - interval '1 minute' WHERE used_at IS NOT NULL`); err != nil {
		t.Fatal(err)
	}
	refused("reused", first, http.StatusUnauthorized, "auth.refresh_invalid")
	refused("after reuse", third, http.StatusUnauthorized, "auth.refresh_invalid")

	// Sign-out needs no valid access token: an expired one still closes the session of the refresh cookie.
	_, cookie := login()
	expired, err := authtoken.GenerateWithSession(authzSecret, -time.Minute, uuid.New(), "user", uuid.New())
	if err != nil {
		t.Fatal(err)
	}
	if rec, cleared := send("logout", "", expired, cookie); rec.Code != http.StatusNoContent || cleared == nil || cleared.Value != "" {
		t.Fatalf("logout with expired token: %d %s", rec.Code, rec.Body)
	}
	refused("after expired logout", cookie, http.StatusUnauthorized, "auth.refresh_invalid")

	access, cookie := login()
	if rec, _ := send("logout", "", access, nil); rec.Code != http.StatusNoContent {
		t.Fatalf("logout with bearer only: %d %s", rec.Code, rec.Body)
	}
	refused("after bearer logout", cookie, http.StatusUnauthorized, "auth.refresh_invalid")

	if rec, _ := send("logout", "", "", nil); rec.Code != http.StatusNoContent {
		t.Fatalf("logout with nothing to close: %d %s", rec.Code, rec.Body)
	}
}
