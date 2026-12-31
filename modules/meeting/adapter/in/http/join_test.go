package http_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/meeting"
	"github.com/jhonsferg/corelog/modules/meeting/domain"
)

func TestJoinAnswersJoinedOrPendingByLobbyPolicy(t *testing.T) {
	a := newAPI(t, withMedia())
	org := a.organization()
	host := a.person(org, "owner")
	member := a.person(org, "member")
	open := a.newRoom(host, org, `"lobby_policy":"open"`)
	waiting := a.newRoom(host, org, `"lobby_policy":"everyone_waits"`)

	// A host never waits; with the open policy a member goes straight in with a token for their role.
	var hostJoin joinBody
	a.expect(host, org, "POST", "/"+waiting.Slug+"/join", "", http.StatusOK, &hostJoin)
	if hostJoin.Status != "joined" || hostJoin.Token == "" || hostJoin.WSURL != "wss://media.test.invalid" {
		t.Fatalf("host join = %+v", hostJoin)
	}
	grant, ok := a.media.GrantOf(waiting.ID.String(), hostJoin.ParticipantID.String())
	if !ok || !grant.CanPublishData || len(grant.Sources) != 4 {
		t.Fatalf("host grant = %+v (found %v)", grant, ok)
	}

	var memberJoin joinBody
	a.expect(member, org, "POST", "/"+open.Slug+"/join", "", http.StatusOK, &memberJoin)
	if memberJoin.Status != "joined" || memberJoin.ParticipantID == uuid.Nil {
		t.Fatalf("open-room member join = %+v", memberJoin)
	}

	// Under everyone-waits a member gets a lobby ticket and no token.
	var pending joinBody
	a.expect(member, org, "POST", "/"+waiting.Slug+"/join", "", http.StatusAccepted, &pending)
	if pending.Status != "pending" || pending.LobbyTicket == "" || pending.RequestID == uuid.Nil || pending.Token != "" {
		t.Fatalf("pending join = %+v", pending)
	}
}

func TestOrgSkipsLobbyForMembersButNotGuests(t *testing.T) {
	a := newAPI(t, withMedia())
	org := a.organization()
	host := a.person(org, "owner")
	member := a.person(org, "member")
	room := a.newRoom(host, org, `"lobby_policy":"org_skips"`)

	var joined joinBody
	a.expect(member, org, "POST", "/"+room.Slug+"/join", "", http.StatusOK, &joined)
	if joined.Status != "joined" {
		t.Fatalf("member join = %+v", joined)
	}
	// A visitor still waits under org_skips.
	var knock knockAnswer
	a.expect(uuid.Nil, uuid.Nil, "POST", "/"+room.Slug+"/knock", `{"name":"Visita"}`, http.StatusAccepted, &knock)
	if knock.Status != "pending" {
		t.Fatalf("visitor knock = %+v", knock)
	}
}

func TestJoinIsRefusedWhenLockedEndedOrFull(t *testing.T) {
	a := newAPI(t, withMedia())
	org := a.organization()
	host := a.person(org, "owner")
	member := a.person(org, "member")
	late := a.person(org, "member")

	locked := a.newRoom(host, org, `"lobby_policy":"open","locked":true`)
	code, raw := a.send(member, org, "POST", "/"+locked.Slug+"/join", "", nil)
	if code != http.StatusConflict || a.errorCode(raw) != "meeting.locked" {
		t.Fatalf("locked join = %d %s", code, raw)
	}
	// The host is a moderator and gets in anyway.
	a.expect(host, org, "POST", "/"+locked.Slug+"/join", "", http.StatusOK, nil)

	// Two seats: the host and one member fill the room, so the next person is refused.
	full := a.newRoom(host, org, `"lobby_policy":"open","max_participants":2`)
	a.expect(host, org, "POST", "/"+full.Slug+"/join", "", http.StatusOK, nil)
	a.expect(member, org, "POST", "/"+full.Slug+"/join", "", http.StatusOK, nil)
	code, raw = a.send(late, org, "POST", "/"+full.Slug+"/join", "", nil)
	if code != http.StatusConflict || a.errorCode(raw) != "meeting.full" {
		t.Fatalf("full join = %d %s", code, raw)
	}

	ended := a.newRoom(host, org, `"lobby_policy":"open"`)
	a.expect(host, org, "POST", "/"+ended.Slug+"/end", "", http.StatusNoContent, nil)
	code, raw = a.send(late, org, "POST", "/"+ended.Slug+"/join", "", nil)
	if code != http.StatusConflict || a.errorCode(raw) != "meeting.ended" {
		t.Fatalf("ended join = %d %s", code, raw)
	}
}

func TestJoinNeedsAnAccountAndAMemberOfTheRoomsOrganization(t *testing.T) {
	a := newAPI(t, withMedia())
	org := a.organization()
	other := a.organization()
	host := a.person(org, "owner")
	outsider := a.person(other, "owner")
	room := a.newRoom(host, org, `"lobby_policy":"open"`)

	code, _ := a.send(uuid.Nil, uuid.Nil, "POST", "/"+room.Slug+"/join", "", nil)
	if code != http.StatusUnauthorized {
		t.Fatalf("anonymous join = %d, want 401", code)
	}
	// Another organization sees nothing: not found, whether or not it names its own active organization.
	code, raw := a.send(outsider, uuid.Nil, "POST", "/"+room.Slug+"/join", "", nil)
	if code != http.StatusNotFound || a.errorCode(raw) != "meeting.not_found" {
		t.Fatalf("outsider join = %d %s", code, raw)
	}
	code, raw = a.send(outsider, other, "POST", "/"+room.Slug+"/join", "", nil)
	if code != http.StatusNotFound || a.errorCode(raw) != "meeting.not_found" {
		t.Fatalf("outsider join with own org = %d %s", code, raw)
	}
}

func TestJoinAnswersServerErrorWhenTheTokenCannotBeIssued(t *testing.T) {
	a := newAPI(t, withMedia())
	org := a.organization()
	host := a.person(org, "owner")
	room := a.newRoom(host, org, `"lobby_policy":"open"`)

	a.media.FailToken = true
	code, raw := a.send(host, org, "POST", "/"+room.Slug+"/join", "", nil)
	if code != http.StatusInternalServerError {
		t.Fatalf("join with failing token = %d, want 500: %s", code, raw)
	}
	if strings.Contains(string(raw), "fake: token signing failed") {
		t.Fatalf("internal detail leaked: %s", raw)
	}
	a.media.FailToken = false

	// The attendance row was closed, so the host can join again.
	a.expect(host, org, "POST", "/"+room.Slug+"/join", "", http.StatusOK, nil)
}

func TestJoinWithoutMediaAnswers503(t *testing.T) {
	a := newAPI(t, meeting.Options{PublicURL: publicURL})
	org := a.organization()
	host := a.person(org, "owner")
	room := a.newRoom(host, org, `"lobby_policy":"open"`)

	code, raw := a.send(host, org, "POST", "/"+room.Slug+"/join", "", nil)
	if code != http.StatusServiceUnavailable || a.errorCode(raw) != "meeting.media_unavailable" {
		t.Fatalf("join without media = %d %s", code, raw)
	}
}

func TestScheduledRoomIsNotOpenBeforeItsStart(t *testing.T) {
	a := newAPI(t, withMedia())
	org := a.organization()
	host := a.person(org, "owner")
	body := `{"organization_id":"` + org.String() + `","kind":"scheduled","title":"Futura",` +
		`"starts_at":"2099-01-02T10:00:00Z","lobby_policy":"open"}`
	var room roomBody
	a.expect(host, org, "POST", "/", body, http.StatusCreated, &room)

	code, raw := a.send(host, org, "POST", "/"+room.Slug+"/join", "", nil)
	if code != http.StatusConflict || a.errorCode(raw) != "meeting.not_started" {
		t.Fatalf("early join = %d %s", code, raw)
	}
}

// knockAnswer is the body of a knock.
type knockAnswer struct {
	RequestID   uuid.UUID `json:"request_id"`
	LobbyTicket string    `json:"lobby_ticket"`
	Status      string    `json:"status"`
}

func TestKnockRequiresTheGuestPolicyAndAValidName(t *testing.T) {
	a := newAPI(t, withMedia())
	org := a.organization()
	host := a.person(org, "owner")
	none := a.newRoom(host, org, `"guest_policy":"none"`)
	invited := a.newRoom(host, org, `"guest_policy":"invited_only"`)
	link := a.newRoom(host, org, `"guest_policy":"link"`)

	code, raw := a.send(uuid.Nil, uuid.Nil, "POST", "/"+none.Slug+"/knock", `{"name":"Visita"}`, nil)
	if code != http.StatusForbidden || a.errorCode(raw) != "meeting.login_required" {
		t.Fatalf("knock on members-only room = %d %s", code, raw)
	}
	code, raw = a.send(uuid.Nil, uuid.Nil, "POST", "/"+invited.Slug+"/knock", `{"name":"Visita"}`, nil)
	if code != http.StatusForbidden || a.errorCode(raw) != "meeting.invitation_required" {
		t.Fatalf("knock on invited-only room = %d %s", code, raw)
	}

	for name, body := range map[string]string{
		"empty name":     `{"name":"   "}`,
		"name too long":  `{"name":"` + strings.Repeat("n", 81) + `"}`,
		"unknown member": `{"name":"Visita","email":"x@example.test"}`,
		"not json":       `{"name":`,
	} {
		code, raw := a.send(uuid.Nil, uuid.Nil, "POST", "/"+link.Slug+"/knock", body, nil)
		if code != http.StatusUnprocessableEntity {
			t.Errorf("%s: knock = %d, want 422: %s", name, code, raw)
		}
	}
}

func TestKnockChecksThePasscodeAndLocksAfterFailures(t *testing.T) {
	a := newAPI(t, withMedia())
	org := a.organization()
	host := a.person(org, "owner")
	room := a.newRoom(host, org, `"guest_policy":"link","passcode":"sesamo"`)
	knock := func(passcode string) (int, []byte) {
		body := `{"name":"Visita","passcode":"` + passcode + `"}`
		return a.send(uuid.Nil, uuid.Nil, "POST", "/"+room.Slug+"/knock", body, nil)
	}

	// Each wrong guess is refused; the fifth locks the room for guesses.
	for i := 0; i < domain.MaxPasscodeFailures-1; i++ {
		code, raw := knock("nope")
		if code != http.StatusForbidden || a.errorCode(raw) != "meeting.passcode_invalid" {
			t.Fatalf("wrong passcode %d = %d %s", i+1, code, raw)
		}
	}
	code, raw := knock("nope")
	if code != http.StatusTooManyRequests || a.errorCode(raw) != "meeting.passcode_locked" {
		t.Fatalf("passcode lock = %d %s", code, raw)
	}
	// Even the right passcode is refused while the lock lasts.
	code, raw = knock("sesamo")
	if code != http.StatusTooManyRequests || a.errorCode(raw) != "meeting.passcode_locked" {
		t.Fatalf("right passcode while locked = %d %s", code, raw)
	}
}

func TestKnockWithThePasscodeWaitsInTheLobby(t *testing.T) {
	a := newAPI(t, withMedia())
	org := a.organization()
	host := a.person(org, "owner")
	room := a.newRoom(host, org, `"guest_policy":"link","passcode":"sesamo","lobby_policy":"everyone_waits"`)

	code, raw := a.send(uuid.Nil, uuid.Nil, "POST", "/"+room.Slug+"/knock", `{"name":"Visita"}`, nil)
	if code != http.StatusForbidden || a.errorCode(raw) != "meeting.passcode_invalid" {
		t.Fatalf("knock without passcode = %d %s", code, raw)
	}

	var knock knockAnswer
	a.expect(uuid.Nil, uuid.Nil, "POST", "/"+room.Slug+"/knock", `{"name":"Visita","passcode":"sesamo"}`,
		http.StatusAccepted, &knock)
	if knock.Status != "pending" || knock.LobbyTicket == "" || knock.RequestID == uuid.Nil {
		t.Fatalf("knock with passcode = %+v", knock)
	}
}

func TestKnockOnEndedRoomIsRefused(t *testing.T) {
	a := newAPI(t, withMedia())
	org := a.organization()
	host := a.person(org, "owner")
	room := a.newRoom(host, org, `"guest_policy":"link"`)
	a.expect(host, org, "POST", "/"+room.Slug+"/end", "", http.StatusNoContent, nil)

	code, raw := a.send(uuid.Nil, uuid.Nil, "POST", "/"+room.Slug+"/knock", `{"name":"Visita"}`, nil)
	if code != http.StatusConflict || a.errorCode(raw) != "meeting.ended" {
		t.Fatalf("knock on ended room = %d %s", code, raw)
	}
}
