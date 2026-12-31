package http

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/document/adapter/out/pdf"
	"github.com/jhonsferg/corelog/modules/document/adapter/out/xlsx"
	"github.com/jhonsferg/corelog/modules/document/application/usecase"
	"github.com/jhonsferg/corelog/modules/document/domain"
	"github.com/jhonsferg/corelog/platform/authtoken"
)

const secret = "test-secret-with-enough-length-for-hs256-signing"

func newRouter(t *testing.T, limits domain.Limits) http.Handler {
	t.Helper()
	service := usecase.NewService(limits, pdf.NewReport(), xlsx.NewWorkbook())
	r := chi.NewRouter()
	NewHandler(service, secret).RegisterRoutes(r)
	return r
}

func bearer(t *testing.T) string {
	t.Helper()
	token, err := authtoken.Generate(secret, time.Hour, uuid.New(), "user")
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	return "Bearer " + token
}

func do(t *testing.T, h http.Handler, method, path, body, auth string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

const reportBody = `{"template_id":"table-report","title":"Ventas: nov/2026","columns":["Código","Monto"],"rows":[["A-1","120.50"]]}`

func TestGenerateRequiresToken(t *testing.T) {
	h := newRouter(t, domain.DefaultLimits())
	if rec := do(t, h, http.MethodPost, "/documents", reportBody, ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("no token: status %d, want 401", rec.Code)
	}
	if rec := do(t, h, http.MethodGet, "/documents/templates", "", "Bearer not-a-token"); rec.Code != http.StatusUnauthorized {
		t.Fatalf("bad token: status %d, want 401", rec.Code)
	}
}

func TestGenerateStreamsPDF(t *testing.T) {
	h := newRouter(t, domain.DefaultLimits())
	rec := do(t, h, http.MethodPost, "/documents", reportBody, bearer(t))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/pdf" {
		t.Errorf("Content-Type = %q", ct)
	}
	if cd := rec.Header().Get("Content-Disposition"); !strings.HasPrefix(cd, "attachment;") || strings.ContainsAny(cd, "/\\:") {
		t.Errorf("Content-Disposition = %q", cd)
	}
	if !strings.HasPrefix(rec.Body.String(), "%PDF-") {
		t.Errorf("body is not a PDF")
	}
	if rec.Header().Get("Content-Length") == "" {
		t.Errorf("Content-Length missing")
	}
}

func TestGenerateStreamsWorkbook(t *testing.T) {
	h := newRouter(t, domain.DefaultLimits())
	body := `{"template_id":"table-workbook","columns":["a"],"rows":[["=1+1"]]}`
	rec := do(t, h, http.MethodPost, "/documents", body, bearer(t))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "spreadsheetml") {
		t.Errorf("Content-Type = %q", ct)
	}
	if !strings.HasPrefix(rec.Body.String(), "PK") {
		t.Errorf("body is not a ZIP-based workbook")
	}
	if cd := rec.Header().Get("Content-Disposition"); !strings.Contains(cd, "documento.xlsx") {
		t.Errorf("Content-Disposition = %q, want the default name", cd)
	}
}

func TestGenerateValidation(t *testing.T) {
	limits := domain.DefaultLimits()
	limits.MaxBodyBytes = 200
	h := newRouter(t, limits)
	auth := bearer(t)
	tests := []struct {
		name string
		body string
		code int
	}{
		{"unknown template", `{"template_id":"sales-listing","columns":["a"]}`, http.StatusUnprocessableEntity},
		{"missing template", `{"columns":["a"]}`, http.StatusUnprocessableEntity},
		{"unknown field", `{"template_id":"table-report","columns":["a"],"formula":"x"}`, http.StatusUnprocessableEntity},
		{"not json", `{"template_id":`, http.StatusUnprocessableEntity},
		{"ragged row", `{"template_id":"table-report","columns":["a","b"],"rows":[["1"]]}`, http.StatusUnprocessableEntity},
		{"body too large", `{"template_id":"table-report","columns":["a"],"rows":[["` + strings.Repeat("x", 300) + `"]]}`,
			http.StatusUnprocessableEntity},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := do(t, h, http.MethodPost, "/documents", tt.body, auth)
			if rec.Code != tt.code {
				t.Fatalf("status %d, want %d: %s", rec.Code, tt.code, rec.Body.String())
			}
			var env struct {
				Error struct {
					Message string `json:"message"`
				} `json:"error"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil || env.Error.Message == "" {
				t.Fatalf("no error envelope: %s", rec.Body.String())
			}
		})
	}
}

func TestTemplatesCatalogue(t *testing.T) {
	h := newRouter(t, domain.DefaultLimits())
	rec := do(t, h, http.MethodGet, "/documents/templates", "", bearer(t))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	var env struct {
		Data []templateResponse `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode: %v", err)
	}
	out := env.Data
	if len(out) != 2 || out[0].ID != "table-report" || out[0].Format != "pdf" || out[1].Format != "xlsx" {
		t.Fatalf("catalogue = %+v", out)
	}
}

func TestRowLimitIsEnforced(t *testing.T) {
	limits := domain.DefaultLimits()
	limits.MaxRows = 1
	h := newRouter(t, limits)
	var buf bytes.Buffer
	buf.WriteString(`{"template_id":"table-report","columns":["a"],"rows":[["1"],["2"]]}`)
	if rec := do(t, h, http.MethodPost, "/documents", buf.String(), bearer(t)); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status %d, want 422", rec.Code)
	}
}
