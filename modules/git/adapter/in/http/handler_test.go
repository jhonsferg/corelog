package http

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/git/application/port"
)

// The cases below stop before the use case: a malformed connection id and an oversized body never reach the
// service, so the handler runs with a nil service.
func newTestRouter(publicURL string) (*Handler, chi.Router) {
	h := NewHandler(nil, "test-jwt-secret", publicURL)
	r := chi.NewRouter()
	h.RegisterRoutes(r)
	return h, r
}

func TestReceiveRejectsMalformedConnectionID(t *testing.T) {
	_, r := newTestRouter("")
	req := httptest.NewRequest(http.MethodPost, "/git/connections/not-a-uuid/webhook", strings.NewReader("{}"))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

func TestReceiveRefusesOversizedBody(t *testing.T) {
	_, r := newTestRouter("")
	path := "/git/connections/" + uuid.New().String() + "/webhook"
	body := bytes.Repeat([]byte("a"), MaxBodyBytes+1)
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(body))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want 413", rec.Code)
	}
}

func TestWebhookURLJoinsPublicBase(t *testing.T) {
	id := uuid.MustParse("0b6a1f36-5d2e-4a1e-9b7c-1f2e3d4c5b6a")
	h := NewHandler(nil, "s", "https://app.example.test/")
	want := "https://app.example.test/api/v1/git/connections/0b6a1f36-5d2e-4a1e-9b7c-1f2e3d4c5b6a/webhook"
	if got := h.webhookURL(id); got != want {
		t.Fatalf("webhookURL() = %q, want %q", got, want)
	}
	relative := NewHandler(nil, "s", "")
	if got := relative.webhookURL(id); !strings.HasPrefix(got, "/api/v1/git/connections/") {
		t.Fatalf("without a public URL the path alone is returned, got %q", got)
	}
}

func TestToLinkDTOOmitsEmptyURL(t *testing.T) {
	if dto := toLinkDTO(port.Link{URL: ""}); dto.URL != nil {
		t.Fatalf("an empty URL must be null, got %q", *dto.URL)
	}
	if dto := toLinkDTO(port.Link{URL: "https://x.test/1"}); dto.URL == nil || *dto.URL != "https://x.test/1" {
		t.Fatal("a stored URL must be returned")
	}
}
