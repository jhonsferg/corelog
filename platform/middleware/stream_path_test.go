package middleware

import "testing"

func TestIsOrgStreamPath(t *testing.T) {
	yes := []string{
		"/api/v1/organizations/5d1c0a9e-0000-4000-8000-000000000001/stream",
	}
	no := []string{
		"/api/v1/notifications/stream",
		"/api/v1/chat/stream",
		"/api/v1/organizations/5d1c0a9e-0000-4000-8000-000000000001",
		"/api/v1/organizations/5d1c0a9e-0000-4000-8000-000000000001/members",
		"/api/v1/streams",
	}
	for _, p := range yes {
		if !IsOrgStreamPath(p) {
			t.Errorf("%s must be an organization stream", p)
		}
	}
	for _, p := range no {
		if IsOrgStreamPath(p) {
			t.Errorf("%s must not be an organization stream", p)
		}
	}
}
