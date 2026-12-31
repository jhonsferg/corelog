package http_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/meeting"
)

// The public and join limits are per minute. With RateLimited on, the calls past the limit answer 429 and the ones
// before it still reach the handler.

func TestPreflightIsLimitedPerClientAddress(t *testing.T) {
	a := newAPI(t, limitedOptions())

	// Thirty preflights of a missing room reach the handler (404); the thirty-first is limited.
	for i := 0; i < 30; i++ {
		if code, raw := a.send(uuid.Nil, uuid.Nil, "GET", "/no-such-room", "", nil); code != http.StatusNotFound {
			t.Fatalf("preflight %d = %d, want 404: %s", i+1, code, raw)
		}
	}
	code, raw := a.send(uuid.Nil, uuid.Nil, "GET", "/no-such-room", "", nil)
	if code != http.StatusTooManyRequests {
		t.Fatalf("preflight 31 = %d, want 429: %s", code, raw)
	}
}

func TestKnocksAreLimitedPerRoom(t *testing.T) {
	a := newAPI(t, limitedOptions())
	org := a.organization()
	host := a.person(org, "owner")
	room := a.newRoom(host, org, `"guest_policy":"link","lobby_policy":"everyone_waits"`)

	// Ten knocks on the room are answered; the eleventh is limited, whatever the address.
	for i := 0; i < 10; i++ {
		a.expect(uuid.Nil, uuid.Nil, "POST", "/"+room.Slug+"/knock", `{"name":"Visita"}`, http.StatusAccepted, nil)
	}
	code, raw := a.send(uuid.Nil, uuid.Nil, "POST", "/"+room.Slug+"/knock", `{"name":"Visita"}`, nil)
	if code != http.StatusTooManyRequests {
		t.Fatalf("knock 11 = %d, want 429: %s", code, raw)
	}
}

func TestJoinsAreLimitedPerAccount(t *testing.T) {
	a := newAPI(t, limitedOptions())
	org := a.organization()
	host := a.person(org, "owner")
	member := a.person(org, "member")
	room := a.newRoom(host, org, `"lobby_policy":"open","max_participants":500`)

	// Sixty joins by one account are answered; the next is limited.
	for i := 0; i < 60; i++ {
		a.expect(member, org, "POST", "/"+room.Slug+"/join", "", http.StatusOK, nil)
	}
	code, raw := a.send(member, org, "POST", "/"+room.Slug+"/join", "", nil)
	if code != http.StatusTooManyRequests {
		t.Fatalf("join 61 = %d, want 429: %s", code, raw)
	}
	// Another account has its own budget.
	other := a.person(org, "member")
	a.expect(other, org, "POST", "/"+room.Slug+"/join", "", http.StatusOK, nil)
}

// limitedOptions runs the module with media and with its in-process rate limits on.
func limitedOptions() meeting.Options {
	opts := withMedia()
	opts.RateLimited = true
	return opts
}
