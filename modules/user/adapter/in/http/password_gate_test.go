package http_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	userhttp "github.com/jhonsferg/corelog/modules/user/adapter/in/http"
	"github.com/jhonsferg/corelog/modules/user/application/usecase"
)

// gatedRouter returns the user routes with password sign-in switched on or off.
func gatedRouter(enabled bool) *chi.Mux {
	service := usecase.NewUserService(newMemoryUserRepo(), newMemorySessionRepo())
	handler := userhttp.NewHandler(service, "test-secret-key-that-is-long-enough-32-bytes", 24*time.Hour).WithPasswordEnabled(enabled)
	r := chi.NewRouter()
	handler.RegisterRoutes(r)
	return r
}

func postJSON(r http.Handler, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func TestPasswordFlowsAnswer403WhenPasswordSignInIsOff(t *testing.T) {
	r := gatedRouter(false)
	bodies := map[string]string{
		"/auth/register":        `{"name":"Alice","email":"alice@example.com","password":"Secure-Pass-123x","password_confirmation":"Secure-Pass-123x"}`,
		"/auth/login":           `{"email":"alice@example.com","password":"Secure-Pass-123x"}`,
		"/auth/password/forgot": `{"email":"alice@example.com"}`,
		"/auth/password/reset":  `{"token":"t","password":"Secure-Pass-123x","password_confirmation":"Secure-Pass-123x"}`,
	}
	for path, body := range bodies {
		rec := postJSON(r, path, body)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("%s: status %d, want 403; body %s", path, rec.Code, rec.Body.String())
		}
		var out struct {
			Error struct {
				Code string `json:"code"`
			} `json:"error"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		if out.Error.Code != "auth.password_disabled" {
			t.Fatalf("%s: code %q, want auth.password_disabled; body %s", path, out.Error.Code, rec.Body.String())
		}
	}
}

func TestPasswordFlowsWorkByDefault(t *testing.T) {
	r := gatedRouter(true)
	if rec := postJSON(r, "/auth/login", `{"email":"nobody@example.com","password":"Secure-Pass-123x"}`); rec.Code != http.StatusUnauthorized {
		t.Fatalf("login with password on: status %d, want 401 for an unknown account", rec.Code)
	}
}
