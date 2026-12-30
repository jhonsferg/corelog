package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jhonsferg/corelog/internal/platform/orgscope"
)

// TestActiveOrganizationNarrowsTheLists checks that the organization named by the client limits what the
// cross-project lists return, even for a caller who may see both organizations.
func TestActiveOrganizationNarrowsTheLists(t *testing.T) {
	f := newAuthzFixture(t)
	// The owner of the first organization also administers the second one.
	f.exec(`INSERT INTO organization_members (organization_id, user_id, role) VALUES ($1, $2, 'admin')`, f.orgB, f.users[actOrgOwner])
	// The legacy issue list covers the projects the caller is a member of.
	f.exec(`INSERT INTO project_members (project_id, user_id, role) VALUES ($1, $2, 'contributor')`, f.other["project"], f.users[actOrgOwner])

	get := func(target, organization string) string {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/api/v1"+target, nil)
		req.Header.Set("Authorization", "Bearer "+f.tokens[actOrgOwner])
		if organization != "" {
			req.Header.Set(orgscope.Header, organization)
		}
		rec := httptest.NewRecorder()
		f.router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s: %d %s", target, rec.Code, rec.Body.String())
		}
		return rec.Body.String()
	}

	// QMB is the project of the second organization.
	for _, target := range []string{"/issues?page_size=100", "/issues/search?q=", "/search?q=QMB", "/search?q=Quimera"} {
		if body := get(target, ""); !strings.Contains(body, "Quimera") {
			t.Errorf("%s unscoped does not list the second organization, so it proves nothing: %.300s", target, body)
		}
		if body := get(target, f.orgA); strings.Contains(body, "Quimera ") {
			t.Errorf("%s scoped to the first organization shows the second: %.600s", target, body)
		}
		if body := get(target, f.orgB); !strings.Contains(body, "Quimera") {
			t.Errorf("%s scoped to the second organization hides it: %.300s", target, body)
		}
	}
}
