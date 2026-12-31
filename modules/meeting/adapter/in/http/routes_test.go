package http_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/meeting"
	"github.com/jhonsferg/corelog/platform/authtoken"
)

// protectedCall is one request of the authenticated group of routes.
type protectedCall struct {
	method, path, body string
}

// protectedCalls lists every route behind the access token, with well-formed but unknown identifiers.
func protectedCalls(slug string) []protectedCall {
	pid := uuid.New().String()
	rid := uuid.New().String()
	return []protectedCall{
		{"POST", "/", `{}`},
		{"POST", "/" + slug + "/join", ""},
		{"GET", "/" + slug + "/participants", ""},
		{"PUT", "/" + slug + "/participants/" + pid + "/role", `{"role":"cohost"}`},
		{"POST", "/" + slug + "/participants/" + pid + "/mute", `{"source":"camera"}`},
		{"DELETE", "/" + slug + "/participants/" + pid, ""},
		{"POST", "/" + slug + "/lobby/" + rid + "/admit", ""},
		{"POST", "/" + slug + "/lobby/" + rid + "/deny", ""},
		{"POST", "/" + slug + "/lock", ""},
		{"POST", "/" + slug + "/unlock", ""},
		{"POST", "/" + slug + "/end", ""},
	}
}

func TestAuthenticatedRoutesRefuseAnonymousForgedAndExpiredTokens(t *testing.T) {
	a := newAPI(t, withMedia())
	org := a.organization()
	host := a.person(org, "owner")
	room := a.newRoom(host, org, `"lobby_policy":"open"`)

	expired, err := authtoken.Generate(testSecret, -time.Minute, host, "user")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range protectedCalls(room.Slug) {
		if code, raw := a.send(uuid.Nil, uuid.Nil, c.method, c.path, c.body, nil); code != http.StatusUnauthorized {
			t.Errorf("anonymous %s %s = %d: %s", c.method, c.path, code, raw)
		}
		for name, auth := range map[string]string{"forged": "Bearer forged", "expired": "Bearer " + expired} {
			code, raw := a.send(uuid.Nil, uuid.Nil, c.method, c.path, c.body, map[string]string{"Authorization": auth})
			if code != http.StatusUnauthorized {
				t.Errorf("%s %s %s = %d: %s", name, c.method, c.path, code, raw)
			}
		}
	}
}

func TestRoutesThatNeedMediaAnswer503WithoutIt(t *testing.T) {
	a := newAPI(t, meeting.Options{PublicURL: publicURL})
	org := a.organization()
	host := a.person(org, "owner")
	room := a.newRoom(host, org, `"lobby_policy":"open"`)

	pid := uuid.New().String()
	needMedia := []protectedCall{
		{"POST", "/" + room.Slug + "/join", ""},
		{"GET", "/" + room.Slug + "/participants", ""},
		{"PUT", "/" + room.Slug + "/participants/" + pid + "/role", `{"role":"cohost"}`},
		{"POST", "/" + room.Slug + "/participants/" + pid + "/mute", `{"source":"camera"}`},
		{"DELETE", "/" + room.Slug + "/participants/" + pid, ""},
		{"POST", "/" + room.Slug + "/end", ""},
	}
	for _, c := range needMedia {
		code, raw := a.send(host, org, c.method, c.path, c.body, nil)
		if code != http.StatusServiceUnavailable || a.errorCode(raw) != "meeting.media_unavailable" {
			t.Errorf("%s %s without media = %d %s", c.method, c.path, code, raw)
		}
	}

	// Room controls do not need media: they keep working.
	a.expect(host, org, "POST", "/"+room.Slug+"/lock", "", http.StatusNoContent, nil)
	a.expect(host, org, "POST", "/"+room.Slug+"/unlock", "", http.StatusNoContent, nil)
}

func TestRoutesAnswerMethodAndPathMismatches(t *testing.T) {
	a := newAPI(t, withMedia())
	org := a.organization()
	host := a.person(org, "owner")
	room := a.newRoom(host, org, `"lobby_policy":"open"`)

	// The room path accepts only GET (preflight); other methods on it are not allowed.
	code, _ := a.send(host, org, "DELETE", "/"+room.Slug, "", nil)
	if code != http.StatusMethodNotAllowed {
		t.Fatalf("DELETE /meetings/{slug} = %d, want 405", code)
	}
	code, _ = a.send(host, org, "GET", "/"+room.Slug+"/end", "", nil)
	if code != http.StatusMethodNotAllowed {
		t.Fatalf("GET /meetings/{slug}/end = %d, want 405", code)
	}
	code, _ = a.send(host, org, "GET", "/no/such/route/here", "", nil)
	if code != http.StatusNotFound {
		t.Fatalf("unknown route = %d, want 404", code)
	}
}
