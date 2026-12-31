package http_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"
)

func TestLockKeepsMembersOutUntilUnlocked(t *testing.T) {
	a := newAPI(t, withMedia())
	org := a.organization()
	host := a.person(org, "owner")
	cohost := a.person(org, "member")
	member := a.person(org, "member")
	room := a.newRoom(host, org, `"lobby_policy":"open"`)
	a.expect(host, org, "PUT", "/"+room.Slug+"/participants/"+a.enter(cohost, org, room.Slug).ParticipantID.String()+"/role",
		`{"role":"cohost"}`, http.StatusNoContent, nil)

	// A member cannot lock; the host and a cohost can.
	a.expect(member, org, "POST", "/"+room.Slug+"/lock", "", http.StatusForbidden, nil)
	a.expect(cohost, org, "POST", "/"+room.Slug+"/lock", "", http.StatusNoContent, nil)

	var pre struct {
		Status string `json:"status"`
	}
	a.expect(uuid.Nil, uuid.Nil, "GET", "/"+room.Slug, "", http.StatusOK, &pre)
	if pre.Status != "locked" {
		t.Fatalf("preflight after lock = %+v", pre)
	}
	code, raw := a.send(member, org, "POST", "/"+room.Slug+"/join", "", nil)
	if code != http.StatusConflict || a.errorCode(raw) != "meeting.locked" {
		t.Fatalf("member join while locked = %d %s", code, raw)
	}
	a.expect(host, org, "POST", "/"+room.Slug+"/unlock", "", http.StatusNoContent, nil)
	a.expect(member, org, "POST", "/"+room.Slug+"/join", "", http.StatusOK, nil)
}

func TestEndingTheMeetingIsHostOnlyAndFinal(t *testing.T) {
	a := newAPI(t, withMedia())
	org := a.organization()
	host := a.person(org, "owner")
	cohost := a.person(org, "member")
	room := a.newRoom(host, org, `"lobby_policy":"open"`)
	a.enter(host, org, room.Slug)
	co := a.enter(cohost, org, room.Slug)
	a.expect(host, org, "PUT", "/"+room.Slug+"/participants/"+co.ParticipantID.String()+"/role",
		`{"role":"cohost"}`, http.StatusNoContent, nil)

	a.expect(cohost, org, "POST", "/"+room.Slug+"/end", "", http.StatusForbidden, nil)
	a.expect(host, org, "POST", "/"+room.Slug+"/end", "", http.StatusNoContent, nil)

	// The media room is deleted, the session is closed, and the room reads as ended.
	if len(a.media.Deleted()) != 1 || a.media.Deleted()[0] != room.ID.String() {
		t.Fatalf("deleted media rooms = %v", a.media.Deleted())
	}
	var pre struct {
		Status string `json:"status"`
	}
	a.expect(uuid.Nil, uuid.Nil, "GET", "/"+room.Slug, "", http.StatusOK, &pre)
	if pre.Status != "ended" {
		t.Fatalf("preflight after end = %+v", pre)
	}
	var people []participantBody
	a.expect(host, org, "GET", "/"+room.Slug+"/participants", "", http.StatusOK, &people)
	if len(people) != 0 {
		t.Fatalf("participants after end = %+v", people)
	}

	// An ended meeting cannot be ended again, locked, or joined.
	a.expect(host, org, "POST", "/"+room.Slug+"/end", "", http.StatusConflict, nil)
	a.expect(host, org, "POST", "/"+room.Slug+"/lock", "", http.StatusConflict, nil)
	code, raw := a.send(cohost, org, "POST", "/"+room.Slug+"/join", "", nil)
	if code != http.StatusConflict || a.errorCode(raw) != "meeting.ended" {
		t.Fatalf("join after end = %d %s", code, raw)
	}
}
