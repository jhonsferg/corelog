package http_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/meeting"
	"github.com/jhonsferg/corelog/modules/meeting/adapter/out/mediafake"
)

const webhookPath = "/livekit/webhook"

// event is a webhook body in the layout of the fake media provider. Its time is after the joins of the test, as
// the media server's events always are.
func event(kind string, room, identity uuid.UUID) string {
	at := time.Now().UTC().Add(time.Minute).Format(time.RFC3339Nano)
	return fmt.Sprintf(`{"id":"ev-%s","kind":%q,"room":%q,"identity":%q,"at":%q}`,
		uuid.New(), kind, room.String(), identity.String(), at)
}

func TestWebhookNeedsTheSignatureAndAWellFormedBody(t *testing.T) {
	a := newAPI(t, withMedia())
	org := a.organization()
	host := a.person(org, "owner")
	room := a.newRoom(host, org, `"lobby_policy":"open"`)
	body := event("participant_joined", room.ID, uuid.New())

	for name, headers := range map[string]map[string]string{
		"no signature":    nil,
		"wrong signature": {"Authorization": "forged"},
	} {
		code, raw := a.send(uuid.Nil, uuid.Nil, "POST", webhookPath, body, headers)
		if code != http.StatusUnauthorized || a.errorCode(raw) != "meeting.webhook_signature" {
			t.Errorf("%s: webhook = %d %s", name, code, raw)
		}
	}

	// A signed body that is not JSON is refused the same way: the signature check fails on it.
	code, raw := a.send(uuid.Nil, uuid.Nil, "POST", webhookPath, "{", map[string]string{"Authorization": mediafake.Secret})
	if code != http.StatusUnauthorized || a.errorCode(raw) != "meeting.webhook_signature" {
		t.Fatalf("broken body = %d %s", code, raw)
	}

	// Bodies over the limit are refused before they are read.
	big := `{"pad":"` + strings.Repeat("x", 65<<10) + `"}`
	code, raw = a.send(uuid.Nil, uuid.Nil, "POST", webhookPath, big, map[string]string{"Authorization": mediafake.Secret})
	if code != http.StatusUnprocessableEntity {
		t.Fatalf("oversized webhook = %d %s", code, raw)
	}
}

func TestWebhookMarksParticipantsLeftAndClosesRoomsThatFinished(t *testing.T) {
	a := newAPI(t, withMedia())
	org := a.organization()
	host := a.person(org, "owner")
	member := a.person(org, "member")
	room := a.newRoom(host, org, `"lobby_policy":"open"`)
	a.enter(host, org, room.Slug)
	left := a.enter(member, org, room.Slug)
	signed := map[string]string{"Authorization": mediafake.Secret}

	// A participant that left the call disappears from the live list.
	code, raw := a.send(uuid.Nil, uuid.Nil, "POST", webhookPath,
		event("participant_left", room.ID, left.ParticipantID), signed)
	if code != http.StatusOK {
		t.Fatalf("participant_left = %d %s", code, raw)
	}
	var people []participantBody
	a.expect(host, org, "GET", "/"+room.Slug+"/participants", "", http.StatusOK, &people)
	if len(people) != 1 || people[0].ID == left.ParticipantID {
		t.Fatalf("participants after leave = %+v", people)
	}

	// Events for people or rooms the module does not know are acknowledged and ignored.
	for _, body := range []string{
		event("participant_joined", room.ID, uuid.New()),
		event("participant_joined", room.ID, uuid.Nil),
		event("room_started", room.ID, uuid.Nil),
		event("room_finished", uuid.New(), uuid.Nil),
	} {
		if code, raw := a.send(uuid.Nil, uuid.Nil, "POST", webhookPath, body, signed); code != http.StatusOK {
			t.Fatalf("ignored event = %d %s", code, raw)
		}
	}

	// The media server reports the room finished: the session closes and the list is empty.
	code, raw = a.send(uuid.Nil, uuid.Nil, "POST", webhookPath, event("room_finished", room.ID, uuid.Nil), signed)
	if code != http.StatusOK {
		t.Fatalf("room_finished = %d %s", code, raw)
	}
	people = nil
	a.expect(host, org, "GET", "/"+room.Slug+"/participants", "", http.StatusOK, &people)
	if len(people) != 0 {
		t.Fatalf("participants after room finished = %+v", people)
	}
}

func TestWebhookWithoutMediaAnswers503(t *testing.T) {
	a := newAPI(t, meeting.Options{PublicURL: publicURL})
	code, raw := a.send(uuid.Nil, uuid.Nil, "POST", webhookPath, `{}`, map[string]string{"Authorization": mediafake.Secret})
	if code != http.StatusServiceUnavailable || a.errorCode(raw) != "meeting.media_unavailable" {
		t.Fatalf("webhook without media = %d %s", code, raw)
	}
}
