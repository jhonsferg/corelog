package http_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/meeting/domain"
)

// enter has user join the room directly (the lobby is open) and returns the participant the join created.
func (a *api) enter(user, org uuid.UUID, slug string) joinBody {
	a.t.Helper()
	var joined joinBody
	a.expect(user, org, "POST", "/"+slug+"/join", "", http.StatusOK, &joined)
	return joined
}

func TestParticipantsListsThePeopleInTheOpenSession(t *testing.T) {
	a := newAPI(t, withMedia())
	org := a.organization()
	host := a.person(org, "owner")
	member := a.person(org, "member")
	room := a.newRoom(host, org, `"lobby_policy":"open","guest_policy":"link"`)

	// Before anyone joins there is no session, and the list is an empty array, not null.
	raw := a.expect(member, org, "GET", "/"+room.Slug+"/participants", "", http.StatusOK, nil)
	if !strings.Contains(string(raw), `"data":[]`) {
		t.Fatalf("empty participants = %s", raw)
	}

	hostJoin := a.enter(host, org, room.Slug)
	memberJoin := a.enter(member, org, room.Slug)
	// A link visitor admitted through the open lobby is a guest.
	var knock knockAnswer
	a.expect(uuid.Nil, uuid.Nil, "POST", "/"+room.Slug+"/knock", `{"name":"Visita"}`, http.StatusAccepted, &knock)
	var guest joinBody
	a.expect(uuid.Nil, uuid.Nil, "POST", "/"+room.Slug+"/lobby/join", `{"lobby_ticket":"`+knock.LobbyTicket+`"}`,
		http.StatusOK, &guest)
	a.media.Connect(room.ID.String(), hostJoin.ParticipantID.String())

	var people []participantBody
	a.expect(member, org, "GET", "/"+room.Slug+"/participants", "", http.StatusOK, &people)
	if len(people) != 3 {
		t.Fatalf("participants = %+v", people)
	}
	byID := map[uuid.UUID]participantBody{}
	for _, p := range people {
		byID[p.ID] = p
	}
	if p := byID[hostJoin.ParticipantID]; p.Role != "host" || !p.Connected || p.IsGuest {
		t.Fatalf("host row = %+v", p)
	}
	if p := byID[memberJoin.ParticipantID]; p.Role != "member" || p.Connected || p.IsGuest {
		t.Fatalf("member row = %+v", p)
	}
	if p := byID[guest.ParticipantID]; p.Role != "guest" || !p.IsGuest {
		t.Fatalf("guest row = %+v", p)
	}
}

func TestParticipantsAreHiddenFromOtherOrganizations(t *testing.T) {
	a := newAPI(t, withMedia())
	org := a.organization()
	other := a.organization()
	host := a.person(org, "owner")
	outsider := a.person(other, "owner")
	room := a.newRoom(host, org, `"lobby_policy":"open"`)
	a.enter(host, org, room.Slug)

	code, raw := a.send(outsider, other, "GET", "/"+room.Slug+"/participants", "", nil)
	if code != http.StatusNotFound || a.errorCode(raw) != "meeting.not_found" {
		t.Fatalf("outsider participants = %d %s", code, raw)
	}
}

func TestChangeRoleIsHostOnlyAndUpdatesTheMediaGrant(t *testing.T) {
	a := newAPI(t, withMedia())
	org := a.organization()
	host := a.person(org, "owner")
	cohost := a.person(org, "member")
	member := a.person(org, "member")
	room := a.newRoom(host, org, `"lobby_policy":"open"`)
	hostJoin := a.enter(host, org, room.Slug)
	co := a.enter(cohost, org, room.Slug)
	mem := a.enter(member, org, room.Slug)
	path := func(p uuid.UUID) string { return "/" + room.Slug + "/participants/" + p.String() + "/role" }

	a.expect(host, org, "PUT", path(co.ParticipantID), `{"role":"cohost"}`, http.StatusNoContent, nil)
	a.expect(host, org, "PUT", path(mem.ParticipantID), `{"role":"guest"}`, http.StatusNoContent, nil)

	grant, ok := a.media.GrantOf(room.ID.String(), mem.ParticipantID.String())
	if !ok || grant.CanPublishData || len(grant.Sources) != 2 {
		t.Fatalf("demoted grant = %+v (found %v)", grant, ok)
	}

	// The new cohost moderates; a cohost cannot change roles.
	a.expect(cohost, org, "PUT", path(mem.ParticipantID), `{"role":"member"}`, http.StatusForbidden, nil)
	a.expect(cohost, org, "POST", "/"+room.Slug+"/participants/"+mem.ParticipantID.String()+"/mute",
		`{"source":"camera"}`, http.StatusNoContent, nil)

	// The host role cannot be assigned, and the host's own role cannot be changed.
	for _, role := range []string{"host", "owner", ""} {
		code, raw := a.send(host, org, "PUT", path(mem.ParticipantID), `{"role":"`+role+`"}`, nil)
		if code != http.StatusUnprocessableEntity || a.errorCode(raw) != "meeting.invalid_input" {
			t.Fatalf("assign role %q = %d %s", role, code, raw)
		}
	}
	code, raw := a.send(host, org, "PUT", path(hostJoin.ParticipantID), `{"role":"member"}`, nil)
	if code != http.StatusConflict || a.errorCode(raw) != "meeting.host_protected" {
		t.Fatalf("change host role = %d %s", code, raw)
	}
}

func TestRoleAndModerationTargetsMustBeActiveParticipants(t *testing.T) {
	a := newAPI(t, withMedia())
	org := a.organization()
	host := a.person(org, "owner")
	member := a.person(org, "member")
	room := a.newRoom(host, org, `"lobby_policy":"open"`)
	a.enter(host, org, room.Slug)
	mem := a.enter(member, org, room.Slug)
	base := "/" + room.Slug + "/participants/"

	// A malformed or unknown participant is not found, for every moderation action.
	for _, target := range []string{"not-an-id", uuid.New().String()} {
		a.expect(host, org, "PUT", base+target+"/role", `{"role":"cohost"}`, http.StatusNotFound, nil)
		a.expect(host, org, "POST", base+target+"/mute", `{"source":"camera"}`, http.StatusNotFound, nil)
		a.expect(host, org, "DELETE", base+target, "", http.StatusNotFound, nil)
	}

	// Once removed, a participant is no longer a target.
	a.expect(host, org, "DELETE", base+mem.ParticipantID.String(), "", http.StatusNoContent, nil)
	a.expect(host, org, "PUT", base+mem.ParticipantID.String()+"/role", `{"role":"cohost"}`, http.StatusNotFound, nil)
	a.expect(host, org, "DELETE", base+mem.ParticipantID.String(), "", http.StatusNotFound, nil)
}

func TestMuteNeedsAModeratorAndAKnownSource(t *testing.T) {
	a := newAPI(t, withMedia())
	org := a.organization()
	host := a.person(org, "owner")
	member := a.person(org, "member")
	room := a.newRoom(host, org, `"lobby_policy":"open"`)
	a.enter(host, org, room.Slug)
	mem := a.enter(member, org, room.Slug)
	mute := "/" + room.Slug + "/participants/" + mem.ParticipantID.String() + "/mute"

	a.expect(member, org, "POST", mute, `{"source":"camera"}`, http.StatusForbidden, nil)
	for _, source := range []string{"video", "", "CAMERA"} {
		a.expect(host, org, "POST", mute, `{"source":"`+source+`"}`, http.StatusUnprocessableEntity, nil)
	}

	a.expect(host, org, "POST", mute, `{"source":"screen_share"}`, http.StatusNoContent, nil)
	want := room.ID.String() + "/" + mem.ParticipantID.String() + "/" + string(domain.SourceScreenShare)
	found := false
	for _, m := range a.media.Muted() {
		found = found || m == want
	}
	if !found {
		t.Fatalf("muted = %v, want %s", a.media.Muted(), want)
	}
}

func TestRemoveDisconnectsAndRecordsTheDeparture(t *testing.T) {
	a := newAPI(t, withMedia())
	org := a.organization()
	host := a.person(org, "owner")
	cohost := a.person(org, "member")
	member := a.person(org, "member")
	other := a.person(org, "member")
	room := a.newRoom(host, org, `"lobby_policy":"open"`)
	hostJoin := a.enter(host, org, room.Slug)
	co := a.enter(cohost, org, room.Slug)
	mem := a.enter(member, org, room.Slug)
	oth := a.enter(other, org, room.Slug)
	a.expect(host, org, "PUT", "/"+room.Slug+"/participants/"+co.ParticipantID.String()+"/role",
		`{"role":"cohost"}`, http.StatusNoContent, nil)
	base := "/" + room.Slug + "/participants/"

	// A plain member moderates nothing; nobody removes the host; a cohost cannot remove another cohost.
	a.expect(member, org, "DELETE", base+oth.ParticipantID.String(), "", http.StatusForbidden, nil)
	a.expect(host, org, "DELETE", base+hostJoin.ParticipantID.String(), "", http.StatusConflict, nil)
	a.expect(host, org, "PUT", base+mem.ParticipantID.String()+"/role", `{"role":"cohost"}`, http.StatusNoContent, nil)
	a.expect(cohost, org, "DELETE", base+mem.ParticipantID.String(), "", http.StatusForbidden, nil)
	a.expect(host, org, "PUT", base+mem.ParticipantID.String()+"/role", `{"role":"member"}`, http.StatusNoContent, nil)

	// The cohost removes a member; the host removes another member; both leave the list.
	a.expect(cohost, org, "DELETE", base+oth.ParticipantID.String(), "", http.StatusNoContent, nil)
	gone := room.ID.String() + "/" + oth.ParticipantID.String()
	found := false
	for _, r := range a.media.Removed() {
		found = found || r == gone
	}
	if !found {
		t.Fatalf("removed = %v, want %s", a.media.Removed(), gone)
	}

	var people []participantBody
	a.expect(host, org, "GET", "/"+room.Slug+"/participants", "", http.StatusOK, &people)
	for _, p := range people {
		if p.ID == oth.ParticipantID {
			t.Fatalf("removed participant still listed: %+v", people)
		}
	}
}
