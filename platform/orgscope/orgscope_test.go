package orgscope

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
)

func TestMiddlewareScopesOnlyValidHeaders(t *testing.T) {
	id := uuid.New()
	for header, want := range map[string]string{
		id.String():         " AND p.organization_id = '" + id.String() + "'",
		"":                  "",
		"' OR 1=1 --":       "",
		"not-a-uuid-at-all": "",
	} {
		var got string
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set(Header, header)
		Middleware(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			got = And(r.Context(), "p.organization_id")
		})).ServeHTTP(httptest.NewRecorder(), req)
		if got != want {
			t.Errorf("header %q: clause = %q, want %q", header, got, want)
		}
	}
	if got := And(context.Background(), "p.organization_id"); got != "" {
		t.Errorf("unscoped clause = %q", got)
	}
}
