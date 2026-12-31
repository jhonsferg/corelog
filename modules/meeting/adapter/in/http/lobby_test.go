package http_test

import (
	"bytes"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/meeting"
	"github.com/jhonsferg/corelog/modules/meeting/domain"
)

// waitingGuest knocks on a link room whose lobby is on and returns the knock answer.
func (a *api) waitingGuest(slug string) knockAnswer {
	a.t.Helper()
	var knock knockAnswer
	a.expect(uuid.Nil, uuid.Nil, "POST", "/"+slug+"/knock", `{"name":"Visita"}`, http.StatusAccepted, &knock)
	return knock
}

// ticketHeader is the header a waiting guest sends with the lobby ticket.
func ticketHeader(ticket string) map[string]string {
	return map[string]string{"X-Lobby-Ticket": ticket}
}

func TestLobbyStatusAnswersOnlyTheTicketHolder(t *testing.T) {
	a := newAPI(t, withMedia())
	org := a.organization()
	host := a.person(org, "owner")
	room := a.newRoom(host, org, `"guest_policy":"link","lobby_policy":"everyone_waits"`)
	other := a.newRoom(host, org, `"guest_policy":"link","lobby_policy":"everyone_waits"`)
	knock := a.waitingGuest(room.Slug)

	code, raw := a.send(uuid.Nil, uuid.Nil, "GET", "/"+room.Slug+"/lobby", "", ticketHeader(knock.LobbyTicket))
	if code != http.StatusOK || !jsonHas(raw, `"status":"pending"`) {
		t.Fatalf("lobby status = %d %s", code, raw)
	}

	// No ticket, a made-up ticket, or a real ticket sent to another room: all are invalid tickets.
	for name, c := range map[string]struct {
		slug    string
		headers map[string]string
	}{
		"no ticket":      {room.Slug, nil},
		"made-up ticket": {room.Slug, ticketHeader("not-a-ticket")},
		"other room":     {other.Slug, ticketHeader(knock.LobbyTicket)},
	} {
		code, raw := a.send(uuid.Nil, uuid.Nil, "GET", "/"+c.slug+"/lobby", "", c.headers)
		if code != http.StatusForbidden || a.errorCode(raw) != "meeting.ticket_invalid" {
			t.Errorf("%s: lobby status = %d %s", name, code, raw)
		}
	}
}

func TestCancelLobbyLeavesTheQueueAndIsIdempotent(t *testing.T) {
	a := newAPI(t, withMedia())
	org := a.organization()
	host := a.person(org, "owner")
	room := a.newRoom(host, org, `"guest_policy":"link","lobby_policy":"everyone_waits"`)
	knock := a.waitingGuest(room.Slug)

	code, raw := a.send(uuid.Nil, uuid.Nil, "DELETE", "/"+room.Slug+"/lobby", "", nil)
	if code != http.StatusForbidden || a.errorCode(raw) != "meeting.ticket_invalid" {
		t.Fatalf("cancel without ticket = %d %s", code, raw)
	}

	a.send(uuid.Nil, uuid.Nil, "DELETE", "/"+room.Slug+"/lobby", "", ticketHeader(knock.LobbyTicket))
	code, raw = a.send(uuid.Nil, uuid.Nil, "DELETE", "/"+room.Slug+"/lobby", "", ticketHeader(knock.LobbyTicket))
	if code != http.StatusNoContent {
		t.Fatalf("second cancel = %d %s", code, raw)
	}
	code, raw = a.send(uuid.Nil, uuid.Nil, "GET", "/"+room.Slug+"/lobby", "", ticketHeader(knock.LobbyTicket))
	if code != http.StatusOK || !jsonHas(raw, `"status":"cancelled"`) {
		t.Fatalf("status after cancel = %d %s", code, raw)
	}

	// A cancelled request cannot be admitted any more: the guest has to knock again.
	code, raw = a.send(uuid.Nil, uuid.Nil, "POST", "/"+room.Slug+"/lobby/join", `{"lobby_ticket":"`+knock.LobbyTicket+`"}`, nil)
	if code != http.StatusForbidden || a.errorCode(raw) != "meeting.ticket_invalid" {
		t.Fatalf("lobby join after cancel = %d %s", code, raw)
	}
}

func TestLobbyJoinNeedsAnAdmissionAndSpendsTheTicket(t *testing.T) {
	a := newAPI(t, withMedia())
	org := a.organization()
	host := a.person(org, "owner")
	room := a.newRoom(host, org, `"guest_policy":"link","lobby_policy":"everyone_waits"`)
	knock := a.waitingGuest(room.Slug)
	body := `{"lobby_ticket":"` + knock.LobbyTicket + `"}`

	// Still waiting: the ticket is not yet a pass.
	code, raw := a.send(uuid.Nil, uuid.Nil, "POST", "/"+room.Slug+"/lobby/join", body, nil)
	if code != http.StatusForbidden || a.errorCode(raw) != "meeting.ticket_invalid" {
		t.Fatalf("join while pending = %d %s", code, raw)
	}

	a.expect(host, org, "POST", "/"+room.Slug+"/lobby/"+knock.RequestID.String()+"/admit", "", http.StatusNoContent, nil)
	var admitted joinBody
	a.expect(uuid.Nil, uuid.Nil, "POST", "/"+room.Slug+"/lobby/join", body, http.StatusOK, &admitted)
	if admitted.Status != "joined" || admitted.Token == "" || admitted.ParticipantID == uuid.Nil {
		t.Fatalf("admitted join = %+v", admitted)
	}

	// A guest is issued the visitor grant: camera and microphone, no screen share and no data channel.
	grant, ok := a.media.GrantOf(room.ID.String(), admitted.ParticipantID.String())
	if !ok || !grant.CanPublish || grant.CanPublishData || len(grant.Sources) != 2 {
		t.Fatalf("guest grant = %+v (found %v)", grant, ok)
	}

	// The ticket is spent.
	code, raw = a.send(uuid.Nil, uuid.Nil, "POST", "/"+room.Slug+"/lobby/join", body, nil)
	if code != http.StatusForbidden || a.errorCode(raw) != "meeting.ticket_invalid" {
		t.Fatalf("second exchange = %d %s", code, raw)
	}
}

func TestDeniedGuestCannotExchangeTheTicket(t *testing.T) {
	a := newAPI(t, withMedia())
	org := a.organization()
	host := a.person(org, "owner")
	room := a.newRoom(host, org, `"guest_policy":"link","lobby_policy":"everyone_waits"`)
	knock := a.waitingGuest(room.Slug)

	a.expect(host, org, "POST", "/"+room.Slug+"/lobby/"+knock.RequestID.String()+"/deny", "", http.StatusNoContent, nil)
	code, raw := a.send(uuid.Nil, uuid.Nil, "GET", "/"+room.Slug+"/lobby", "", ticketHeader(knock.LobbyTicket))
	if code != http.StatusOK || !jsonHas(raw, `"status":"denied"`) {
		t.Fatalf("status after deny = %d %s", code, raw)
	}
	code, raw = a.send(uuid.Nil, uuid.Nil, "POST", "/"+room.Slug+"/lobby/join",
		`{"lobby_ticket":"`+knock.LobbyTicket+`"}`, nil)
	if code != http.StatusForbidden || a.errorCode(raw) != "meeting.lobby_denied" {
		t.Fatalf("join after deny = %d %s", code, raw)
	}
}

func TestOnlyModeratorsDecideTheLobby(t *testing.T) {
	a := newAPI(t, withMedia())
	org := a.organization()
	other := a.organization()
	host := a.person(org, "owner")
	member := a.person(org, "member")
	outsider := a.person(other, "owner")
	room := a.newRoom(host, org, `"guest_policy":"link","lobby_policy":"everyone_waits"`)
	knock := a.waitingGuest(room.Slug)
	admit := "/" + room.Slug + "/lobby/" + knock.RequestID.String() + "/admit"

	// A plain member is forbidden to decide; an outsider does not even see the room.
	code, raw := a.send(member, org, "POST", admit, "", nil)
	if code != http.StatusForbidden || a.errorCode(raw) != "meeting.forbidden" {
		t.Fatalf("member admit = %d %s", code, raw)
	}
	code, raw = a.send(outsider, other, "POST", admit, "", nil)
	if code != http.StatusNotFound || a.errorCode(raw) != "meeting.not_found" {
		t.Fatalf("outsider admit = %d %s", code, raw)
	}

	// A request id that is not in this room, or is malformed, is not found.
	a.expect(host, org, "POST", "/"+room.Slug+"/lobby/"+uuid.New().String()+"/admit", "", http.StatusNotFound, nil)
	a.expect(host, org, "POST", "/"+room.Slug+"/lobby/not-an-id/deny", "", http.StatusNotFound, nil)

	// The decision is final: once denied, it cannot be admitted afterwards.
	a.expect(host, org, "POST", "/"+room.Slug+"/lobby/"+knock.RequestID.String()+"/deny", "", http.StatusNoContent, nil)
	code, raw = a.send(host, org, "POST", admit, "", nil)
	if code != http.StatusConflict || a.errorCode(raw) != "meeting.lobby_state" {
		t.Fatalf("admit after deny = %d %s", code, raw)
	}
}

func TestAdmittedVisitorJoinsStraightAwayWhenTheLobbyIsOpen(t *testing.T) {
	// Without media the lobby status still works: only the calls that need the media server answer 503.
	a := newAPI(t, meeting.Options{PublicURL: publicURL})
	org := a.organization()
	host := a.person(org, "owner")
	room := a.newRoom(host, org, `"guest_policy":"link","lobby_policy":"open"`)

	var knock knockAnswer
	a.expect(uuid.Nil, uuid.Nil, "POST", "/"+room.Slug+"/knock", `{"name":"Visita"}`, http.StatusAccepted, &knock)
	if knock.Status != string(domain.LobbyAdmitted) {
		t.Fatalf("open-lobby knock = %+v", knock)
	}
	code, raw := a.send(uuid.Nil, uuid.Nil, "GET", "/"+room.Slug+"/lobby", "", ticketHeader(knock.LobbyTicket))
	if code != http.StatusOK || !jsonHas(raw, `"status":"admitted"`) {
		t.Fatalf("status without media = %d %s", code, raw)
	}
	code, raw = a.send(uuid.Nil, uuid.Nil, "POST", "/"+room.Slug+"/lobby/join", `{"lobby_ticket":"`+knock.LobbyTicket+`"}`, nil)
	if code != http.StatusServiceUnavailable || a.errorCode(raw) != "meeting.media_unavailable" {
		t.Fatalf("lobby join without media = %d %s", code, raw)
	}
}

// lobbyRequestBody is one waiting request as the host list returns it.
type lobbyRequestBody struct {
	ID          uuid.UUID `json:"id"`
	DisplayName string    `json:"display_name"`
	CreatedAt   time.Time `json:"created_at"`
}

func TestLobbyRequestsListsTheWaitingOldestFirstForModerators(t *testing.T) {
	a := newAPI(t, withMedia())
	org := a.organization()
	host := a.person(org, "owner")
	room := a.newRoom(host, org, `"guest_policy":"link","lobby_policy":"everyone_waits"`)
	first := a.waitingGuest(room.Slug)
	second := a.waitingGuest(room.Slug)
	path := "/" + room.Slug + "/lobby/requests"

	var waiting []lobbyRequestBody
	raw := a.expect(host, org, "GET", path, "", http.StatusOK, &waiting)
	if len(waiting) != 2 || waiting[0].ID != first.RequestID || waiting[1].ID != second.RequestID {
		t.Fatalf("waiting = %+v, want the two guests oldest first", waiting)
	}
	if waiting[0].DisplayName != "Visita" || waiting[0].CreatedAt.IsZero() {
		t.Fatalf("first waiting entry = %+v", waiting[0])
	}
	// The tickets are the only credential of a waiting person: the host list never shows them.
	if bytes.Contains(raw, []byte(first.LobbyTicket)) || bytes.Contains(raw, []byte("ticket")) {
		t.Fatalf("host list leaks a ticket: %s", raw)
	}

	// A decided request leaves the list.
	a.expect(host, org, "POST", "/"+room.Slug+"/lobby/"+first.RequestID.String()+"/deny", "", http.StatusNoContent, nil)
	waiting = nil
	a.expect(host, org, "GET", path, "", http.StatusOK, &waiting)
	if len(waiting) != 1 || waiting[0].ID != second.RequestID {
		t.Fatalf("waiting after deny = %+v", waiting)
	}
}

func TestLobbyRequestsShowsTheAccountNameOfAMemberWhoWaits(t *testing.T) {
	a := newAPI(t, withMedia())
	org := a.organization()
	host := a.person(org, "owner")
	member := a.person(org, "member")
	room := a.newRoom(host, org, `"guest_policy":"link","lobby_policy":"everyone_waits"`)

	var joined joinBody
	a.expect(member, org, "POST", "/"+room.Slug+"/join", "", http.StatusAccepted, &joined)

	var waiting []lobbyRequestBody
	a.expect(host, org, "GET", "/"+room.Slug+"/lobby/requests", "", http.StatusOK, &waiting)
	if len(waiting) != 1 || waiting[0].ID != joined.RequestID || waiting[0].DisplayName != "Persona" {
		t.Fatalf("waiting member = %+v", waiting)
	}
}

func TestLobbyRequestsAreForHostAndCohostOnly(t *testing.T) {
	a := newAPI(t, withMedia())
	org := a.organization()
	other := a.organization()
	host := a.person(org, "owner")
	member := a.person(org, "member")
	cohost := a.person(org, "member")
	outsider := a.person(other, "owner")
	// The default org_skips policy lets organization members in directly, so the cohost can join the open session.
	room := a.newRoom(host, org, `"guest_policy":"link"`)
	a.waitingGuest(room.Slug)
	path := "/" + room.Slug + "/lobby/requests"

	// A plain member is forbidden; an outsider does not even see the room, the same answer as the decisions.
	code, raw := a.send(member, org, "GET", path, "", nil)
	if code != http.StatusForbidden || a.errorCode(raw) != "meeting.forbidden" {
		t.Fatalf("member list = %d %s", code, raw)
	}
	code, raw = a.send(outsider, other, "GET", path, "", nil)
	if code != http.StatusNotFound || a.errorCode(raw) != "meeting.not_found" {
		t.Fatalf("outsider list = %d %s", code, raw)
	}

	// Anonymous callers are refused before the use case runs.
	code, _ = a.send(uuid.Nil, uuid.Nil, "GET", path, "", nil)
	if code != http.StatusUnauthorized {
		t.Fatalf("anonymous list = %d", code)
	}

	// A cohost, promoted by the host, may see the list.
	co := a.enter(cohost, org, room.Slug)
	a.expect(host, org, "PUT", "/"+room.Slug+"/participants/"+co.ParticipantID.String()+"/role", `{"role":"cohost"}`,
		http.StatusNoContent, nil)
	var waiting []lobbyRequestBody
	a.expect(cohost, org, "GET", path, "", http.StatusOK, &waiting)
	if len(waiting) != 1 {
		t.Fatalf("cohost sees %d waiting, want 1", len(waiting))
	}
}

// jsonHas reports whether the raw answer contains the compact JSON fragment.
func jsonHas(raw []byte, fragment string) bool {
	return bytes.Contains(raw, []byte(fragment))
}
