package usecase_test

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/meeting/adapter/out/mediafake"
	"github.com/jhonsferg/corelog/modules/meeting/application/port"
	"github.com/jhonsferg/corelog/modules/meeting/domain"
)

var ctx = context.Background()

// participantID returns the id of the present participant called name in the room.
func (h *harness) participantID(slug, name string, as uuid.UUID) uuid.UUID {
	h.t.Helper()
	list, err := h.svc.Participants(ctx, as, slug)
	if err != nil {
		h.t.Fatalf("participants: %v", err)
	}
	for _, p := range list {
		if p.Name == name {
			return p.ID
		}
	}
	h.t.Fatalf("participant %q not found in %v", name, list)
	return uuid.Nil
}

func (h *harness) lastToken(t *testing.T) mediafake.Issued {
	t.Helper()
	tokens := h.media.Tokens()
	if len(tokens) == 0 {
		t.Fatal("no token issued")
	}
	return tokens[len(tokens)-1]
}

func TestOwnerJoinsAsHostWithFullGrant(t *testing.T) {
	h := newHarness(t)
	view := h.room(port.CreateRoomInput{Kind: domain.KindPersistent})

	res, err := h.svc.Join(ctx, h.owner, view.Room.Slug)
	if err != nil {
		t.Fatalf("join: %v", err)
	}
	if res.Pending || res.Token == "" {
		t.Fatalf("want token, got %+v", res)
	}
	issued := h.lastToken(t)
	if issued.Grant.CanPublish != true || issued.Grant.CanSubscribe != true || issued.Grant.CanPublishData != true {
		t.Fatalf("host grant flags: %+v", issued.Grant)
	}
	if len(issued.Grant.Sources) != 4 {
		t.Fatalf("host must publish all four sources, got %v", issued.Grant.Sources)
	}
	if issued.TTL != 10*time.Minute {
		t.Fatalf("token ttl = %v", issued.TTL)
	}
	if issued.Identity != res.ParticipantID.String() {
		t.Fatal("token identity must be the participant id, never a name or email")
	}
	got := h.events.Types()
	if strings.Join(got, ",") != "meeting.started,meeting.participant_joined" {
		t.Fatalf("events = %v", got)
	}
}

func TestMemberJoinsDirectlyUnderOrgSkips(t *testing.T) {
	h := newHarness(t)
	view := h.room(port.CreateRoomInput{Kind: domain.KindPersistent, LobbyPolicy: domain.LobbyOrgSkips})

	res, err := h.svc.Join(ctx, h.member, view.Room.Slug)
	if err != nil || res.Pending {
		t.Fatalf("member must join directly, got %+v, %v", res, err)
	}
	grant := h.lastToken(t).Grant
	if !reflect.DeepEqual(grant, domain.GrantsFor(domain.RoleMember)) {
		t.Fatalf("member grant = %+v", grant)
	}
}

func TestEveryoneWaitsLobbyAdmitThenSingleUseTicket(t *testing.T) {
	h := newHarness(t)
	view := h.room(port.CreateRoomInput{Kind: domain.KindPersistent, LobbyPolicy: domain.LobbyEveryoneWaits})
	slug := view.Room.Slug

	// The owner is host, so it enters directly even under everyone_waits.
	if _, err := h.svc.Join(ctx, h.owner, slug); err != nil {
		t.Fatalf("host join: %v", err)
	}
	res, err := h.svc.Join(ctx, h.member, slug)
	if err != nil || !res.Pending || res.Ticket == "" {
		t.Fatalf("member must wait, got %+v, %v", res, err)
	}
	view2, err := h.svc.LobbyStatus(ctx, slug, res.Ticket)
	if err != nil || view2.Status != domain.LobbyPending {
		t.Fatalf("status = %+v, %v", view2, err)
	}

	// A member cannot decide.
	mustCode(t, h.svc.Decide(ctx, h.member, slug, res.RequestID, true), "meeting.forbidden")
	if err := h.svc.Decide(ctx, h.owner, slug, res.RequestID, true); err != nil {
		t.Fatalf("admit: %v", err)
	}
	joined, err := h.svc.LobbyJoin(ctx, slug, res.Ticket)
	if err != nil || joined.Token == "" {
		t.Fatalf("lobby join: %+v, %v", joined, err)
	}
	// The ticket is single use.
	_, err = h.svc.LobbyJoin(ctx, slug, res.Ticket)
	mustCode(t, err, "meeting.ticket_invalid")
}

func TestLobbyDenyBlocksTheTicket(t *testing.T) {
	h := newHarness(t)
	view := h.room(port.CreateRoomInput{Kind: domain.KindPersistent, LobbyPolicy: domain.LobbyEveryoneWaits})
	slug := view.Room.Slug
	if _, err := h.svc.Join(ctx, h.owner, slug); err != nil {
		t.Fatal(err)
	}
	res, _ := h.svc.Join(ctx, h.member, slug)

	if err := h.svc.Decide(ctx, h.owner, slug, res.RequestID, false); err != nil {
		t.Fatalf("deny: %v", err)
	}
	_, err := h.svc.LobbyJoin(ctx, slug, res.Ticket)
	mustCode(t, err, "meeting.lobby_denied")
	// A decided request cannot be decided again.
	mustCode(t, h.svc.Decide(ctx, h.owner, slug, res.RequestID, true), "meeting.lobby_state")
}

func TestGuestKnockExpiresWhileWaiting(t *testing.T) {
	h := newHarness(t)
	view := h.room(port.CreateRoomInput{Kind: domain.KindPersistent, LobbyPolicy: domain.LobbyOrgSkips})
	slug := view.Room.Slug

	knock, err := h.svc.Knock(ctx, slug, port.KnockInput{Name: "Visitante"})
	if err != nil || knock.Status != domain.LobbyPending {
		t.Fatalf("knock = %+v, %v", knock, err)
	}
	h.clock.Add(11 * time.Minute)
	st, err := h.svc.LobbyStatus(ctx, slug, knock.Ticket)
	if err != nil || st.Status != domain.LobbyExpired {
		t.Fatalf("status after ttl = %+v, %v", st, err)
	}
	mustCode(t, h.svc.Decide(ctx, h.owner, slug, knock.RequestID, true), "meeting.lobby_expired")
}

func TestGuestAdmittedDirectlyUnderOpenPolicyHasLimitedGrant(t *testing.T) {
	h := newHarness(t)
	view := h.room(port.CreateRoomInput{Kind: domain.KindPersistent, LobbyPolicy: domain.LobbyOpen})
	slug := view.Room.Slug

	knock, err := h.svc.Knock(ctx, slug, port.KnockInput{Name: "Invitada"})
	if err != nil || knock.Status != domain.LobbyAdmitted {
		t.Fatalf("open policy must admit at knock, got %+v, %v", knock, err)
	}
	res, err := h.svc.LobbyJoin(ctx, slug, knock.Ticket)
	if err != nil || res.Token == "" {
		t.Fatalf("lobby join: %+v, %v", res, err)
	}
	grant := h.lastToken(t).Grant
	if grant.CanPublishData {
		t.Fatal("guest must not publish data")
	}
	for _, s := range grant.Sources {
		if s == domain.SourceScreenShare || s == domain.SourceScreenShareAudio {
			t.Fatalf("guest must not share screen, got %v", grant.Sources)
		}
	}
	if len(grant.Sources) != 2 {
		t.Fatalf("guest sources = %v", grant.Sources)
	}
}

func TestPasscodeLockoutAfterFiveFailures(t *testing.T) {
	h := newHarness(t)
	view := h.room(port.CreateRoomInput{Kind: domain.KindPersistent, LobbyPolicy: domain.LobbyOpen,
		Passcode: "clave-2026"})
	slug := view.Room.Slug

	for i := 0; i < 4; i++ {
		_, err := h.svc.Knock(ctx, slug, port.KnockInput{Name: "X", Passcode: "mal"})
		mustCode(t, err, "meeting.passcode_invalid")
	}
	_, err := h.svc.Knock(ctx, slug, port.KnockInput{Name: "X", Passcode: "mal"})
	mustCode(t, err, "meeting.passcode_locked")

	// Even the right passcode is refused while the lock holds.
	_, err = h.svc.Knock(ctx, slug, port.KnockInput{Name: "X", Passcode: "clave-2026"})
	mustCode(t, err, "meeting.passcode_locked")

	h.clock.Add(10 * time.Minute)
	if _, err := h.svc.Knock(ctx, slug, port.KnockInput{Name: "X", Passcode: "clave-2026"}); err != nil {
		t.Fatalf("after lock expiry the right passcode must work: %v", err)
	}
}

func TestLockBlocksNewJoinsUntilUnlocked(t *testing.T) {
	h := newHarness(t)
	view := h.room(port.CreateRoomInput{Kind: domain.KindPersistent, LobbyPolicy: domain.LobbyOpen})
	slug := view.Room.Slug
	if _, err := h.svc.Join(ctx, h.owner, slug); err != nil {
		t.Fatal(err)
	}

	mustCode(t, h.svc.SetLocked(ctx, h.member, slug, true), "meeting.forbidden")
	if err := h.svc.SetLocked(ctx, h.owner, slug, true); err != nil {
		t.Fatalf("lock: %v", err)
	}
	_, err := h.svc.Join(ctx, h.member, slug)
	mustCode(t, err, "meeting.locked")
	_, err = h.svc.Knock(ctx, slug, port.KnockInput{Name: "Visitante"})
	mustCode(t, err, "meeting.locked")
	if _, err := h.svc.Join(ctx, h.owner, slug); err != nil {
		t.Fatalf("host must still enter a locked room: %v", err)
	}
	pre, _ := h.svc.Preflight(ctx, slug)
	if pre.Status != domain.StatusLocked {
		t.Fatalf("preflight status = %s", pre.Status)
	}

	if err := h.svc.SetLocked(ctx, h.owner, slug, false); err != nil {
		t.Fatalf("unlock: %v", err)
	}
	if _, err := h.svc.Join(ctx, h.member, slug); err != nil {
		t.Fatalf("member after unlock: %v", err)
	}
}

func TestEndMeetingIsHostOnlyAndTerminal(t *testing.T) {
	h := newHarness(t)
	view := h.room(port.CreateRoomInput{Kind: domain.KindPersistent, LobbyPolicy: domain.LobbyOpen})
	slug := view.Room.Slug
	if _, err := h.svc.Join(ctx, h.owner, slug); err != nil {
		t.Fatal(err)
	}
	if _, err := h.svc.Join(ctx, h.member, slug); err != nil {
		t.Fatal(err)
	}

	mustCode(t, h.svc.End(ctx, h.member, slug), "meeting.forbidden")
	if err := h.svc.End(ctx, h.owner, slug); err != nil {
		t.Fatalf("end: %v", err)
	}
	if len(h.media.Deleted()) != 1 {
		t.Fatalf("media room must be deleted, got %v", h.media.Deleted())
	}
	mustCode(t, h.svc.End(ctx, h.owner, slug), "meeting.ended")
	_, err := h.svc.Join(ctx, h.member, slug)
	mustCode(t, err, "meeting.ended")

	found := false
	for _, ev := range h.events.events {
		if ev.Type == "meeting.ended" {
			found = true
			var body map[string]any
			raw, _ := json.Marshal(ev.Payload)
			_ = json.Unmarshal(raw, &body)
			if body["end_reason"] != domain.EndByHost {
				t.Fatalf("end_reason = %v", body["end_reason"])
			}
		}
	}
	if !found {
		t.Fatal("meeting.ended not published")
	}
}

func TestChangeRoleUpdatesGrantAndCohostLimits(t *testing.T) {
	h := newHarness(t)
	view := h.room(port.CreateRoomInput{Kind: domain.KindPersistent, LobbyPolicy: domain.LobbyOpen})
	slug := view.Room.Slug
	if _, err := h.svc.Join(ctx, h.owner, slug); err != nil {
		t.Fatal(err)
	}
	if _, err := h.svc.Join(ctx, h.member, slug); err != nil {
		t.Fatal(err)
	}
	memberPart := h.participantID(slug, "Luis", h.owner)
	hostPart := h.participantID(slug, "Ana", h.owner)

	mustCode(t, h.svc.ChangeRole(ctx, h.owner, slug, memberPart, domain.RoleHost), "meeting.invalid_input")
	if err := h.svc.ChangeRole(ctx, h.owner, slug, memberPart, domain.RoleCohost); err != nil {
		t.Fatalf("promote: %v", err)
	}
	grant, ok := h.media.GrantOf(view.Room.ID.String(), memberPart.String())
	if !ok || !reflect.DeepEqual(grant, domain.GrantsFor(domain.RoleCohost)) {
		t.Fatalf("grant after promotion = %+v", grant)
	}
	mustCode(t, h.svc.ChangeRole(ctx, h.owner, slug, hostPart, domain.RoleMember), "meeting.host_protected")

	// The cohost moderates (mute) but cannot end or change roles.
	if err := h.svc.Mute(ctx, h.member, slug, hostPart, port.MuteRequest{Source: domain.SourceMicrophone}); err != nil {
		t.Fatalf("cohost mute: %v", err)
	}
	mustCode(t, h.svc.End(ctx, h.member, slug), "meeting.forbidden")
	mustCode(t, h.svc.ChangeRole(ctx, h.member, slug, memberPart, domain.RoleMember), "meeting.forbidden")
}

func TestRemoveParticipantRecordsDepartureAndProtectsHost(t *testing.T) {
	h := newHarness(t)
	view := h.room(port.CreateRoomInput{Kind: domain.KindPersistent, LobbyPolicy: domain.LobbyOpen})
	slug := view.Room.Slug
	if _, err := h.svc.Join(ctx, h.owner, slug); err != nil {
		t.Fatal(err)
	}
	if _, err := h.svc.Join(ctx, h.member, slug); err != nil {
		t.Fatal(err)
	}
	memberPart := h.participantID(slug, "Luis", h.owner)
	hostPart := h.participantID(slug, "Ana", h.owner)

	mustCode(t, h.svc.Remove(ctx, h.owner, slug, hostPart), "meeting.host_protected")
	if err := h.svc.Remove(ctx, h.owner, slug, memberPart); err != nil {
		t.Fatalf("remove: %v", err)
	}
	if len(h.media.Removed()) != 1 {
		t.Fatalf("removed = %v", h.media.Removed())
	}
	list, _ := h.svc.Participants(ctx, h.owner, slug)
	for _, p := range list {
		if p.ID == memberPart {
			t.Fatal("removed participant must not be listed")
		}
	}
}

func TestMuteValidatesSourceAndRole(t *testing.T) {
	h := newHarness(t)
	view := h.room(port.CreateRoomInput{Kind: domain.KindPersistent, LobbyPolicy: domain.LobbyOpen})
	slug := view.Room.Slug
	if _, err := h.svc.Join(ctx, h.owner, slug); err != nil {
		t.Fatal(err)
	}
	if _, err := h.svc.Join(ctx, h.member, slug); err != nil {
		t.Fatal(err)
	}
	memberPart := h.participantID(slug, "Luis", h.owner)

	mustCode(t, h.svc.Mute(ctx, h.owner, slug, memberPart, port.MuteRequest{Source: "bogus"}), "meeting.invalid_input")
	mustCode(t, h.svc.Mute(ctx, h.member, slug, memberPart, port.MuteRequest{Source: domain.SourceCamera}),
		"meeting.forbidden")
	if err := h.svc.Mute(ctx, h.owner, slug, memberPart, port.MuteRequest{Source: domain.SourceCamera}); err != nil {
		t.Fatalf("host mute: %v", err)
	}
	if len(h.media.Muted()) != 1 {
		t.Fatalf("muted = %v", h.media.Muted())
	}
}

func TestNonMemberAndUnknownSlugAreNotFound(t *testing.T) {
	h := newHarness(t)
	view := h.room(port.CreateRoomInput{Kind: domain.KindPersistent})

	_, err := h.svc.Join(ctx, h.other, view.Room.Slug)
	mustCode(t, err, "meeting.not_found")
	_, err = h.svc.Join(ctx, h.outsid, view.Room.Slug)
	mustCode(t, err, "meeting.not_found")
	_, err = h.svc.Preflight(ctx, "no-existe-0")
	mustCode(t, err, "meeting.not_found")
	_, err = h.svc.Preflight(ctx, "../../etc")
	mustCode(t, err, "meeting.not_found")
}

func TestPreflightDisclosesOnlyEntryRequirements(t *testing.T) {
	h := newHarness(t)
	view := h.room(port.CreateRoomInput{Kind: domain.KindPersistent, GuestPolicy: domain.GuestNone,
		Passcode: "clave-2026"})

	pre, err := h.svc.Preflight(ctx, view.Room.Slug)
	if err != nil {
		t.Fatalf("preflight: %v", err)
	}
	if !pre.RequiresLogin || pre.AcceptsGuests || !pre.RequiresPasscode {
		t.Fatalf("preflight = %+v", pre)
	}
	if pre.Title != "Sala de prueba" || pre.Status != domain.StatusOpen {
		t.Fatalf("preflight title/status = %+v", pre)
	}
	// The guest policy none refuses knocks with a login requirement.
	_, err = h.svc.Knock(ctx, view.Room.Slug, port.KnockInput{Name: "X", Passcode: "clave-2026"})
	mustCode(t, err, "meeting.login_required")
}

func TestScheduledRoomOpensFifteenMinutesBeforeStart(t *testing.T) {
	h := newHarness(t)
	start := h.clock.now.Add(time.Hour)
	view := h.room(port.CreateRoomInput{Kind: domain.KindScheduled, StartsAt: &start, LobbyPolicy: domain.LobbyOpen})

	_, err := h.svc.Join(ctx, h.owner, view.Room.Slug)
	mustCode(t, err, "meeting.not_started")
	h.clock.Add(46 * time.Minute)
	if _, err := h.svc.Join(ctx, h.owner, view.Room.Slug); err != nil {
		t.Fatalf("within the entry window: %v", err)
	}
}

func TestInstantRoomExpiresAfterDay(t *testing.T) {
	h := newHarness(t)
	view := h.room(port.CreateRoomInput{Kind: domain.KindInstant, LobbyPolicy: domain.LobbyOpen})
	h.clock.Add(25 * time.Hour)
	_, err := h.svc.Join(ctx, h.owner, view.Room.Slug)
	mustCode(t, err, "meeting.expired")
}

func TestCapacityRejectsExtraParticipants(t *testing.T) {
	h := newHarness(t)
	view := h.room(port.CreateRoomInput{Kind: domain.KindPersistent, LobbyPolicy: domain.LobbyOpen,
		MaxParticipants: 2})
	slug := view.Room.Slug
	if _, err := h.svc.Join(ctx, h.owner, slug); err != nil {
		t.Fatal(err)
	}
	if _, err := h.svc.Join(ctx, h.member, slug); err != nil {
		t.Fatal(err)
	}

	third := uuid.New()
	h.repo.addMember(h.org, third)
	h.repo.names[third] = "Tercera"
	_, err := h.svc.Join(ctx, third, slug)
	mustCode(t, err, "meeting.full")
}

func TestFailedTokenSigningRemovesAttendance(t *testing.T) {
	h := newHarness(t)
	view := h.room(port.CreateRoomInput{Kind: domain.KindPersistent, LobbyPolicy: domain.LobbyOpen})
	slug := view.Room.Slug
	if _, err := h.svc.Join(ctx, h.owner, slug); err != nil {
		t.Fatal(err)
	}

	h.media.FailToken = true
	if _, err := h.svc.Join(ctx, h.member, slug); err == nil {
		t.Fatal("join must fail when the token cannot be signed")
	}
	h.media.FailToken = false
	list, _ := h.svc.Participants(ctx, h.owner, slug)
	for _, p := range list {
		if p.Name == "Luis" {
			t.Fatal("a participant without token must not stay present")
		}
	}
}

func TestWebhookSignatureAndRoomFinished(t *testing.T) {
	h := newHarness(t)
	view := h.room(port.CreateRoomInput{Kind: domain.KindPersistent, LobbyPolicy: domain.LobbyOpen})
	slug := view.Room.Slug
	if _, err := h.svc.Join(ctx, h.owner, slug); err != nil {
		t.Fatal(err)
	}

	bad := []byte(`{"id":"e1","kind":"room_finished","room":"` + view.Room.ID.String() + `"}`)
	err := h.svc.HandleWebhook(ctx, bad, "wrong")
	mustCode(t, err, "meeting.webhook_signature")

	body := []byte(`{"id":"e2","kind":"room_finished","room":"` + view.Room.ID.String() + `"}`)
	if err := h.svc.HandleWebhook(ctx, body, mediafake.Secret); err != nil {
		t.Fatalf("room_finished: %v", err)
	}
	// A redelivery is harmless.
	if err := h.svc.HandleWebhook(ctx, body, mediafake.Secret); err != nil {
		t.Fatalf("redelivery: %v", err)
	}
	last := h.events.events[len(h.events.events)-1]
	if last.Type != "meeting.ended" || last.Payload["end_reason"] != domain.EndEmpty {
		t.Fatalf("last event = %+v", last)
	}
	pre, _ := h.svc.Preflight(ctx, slug)
	if pre.Status != domain.StatusOpen {
		t.Fatalf("a finished media room must not end a persistent meeting, status = %s", pre.Status)
	}
}

func TestParticipantJoinedWebhookIsIdempotent(t *testing.T) {
	h := newHarness(t)
	view := h.room(port.CreateRoomInput{Kind: domain.KindPersistent, LobbyPolicy: domain.LobbyOpen})
	slug := view.Room.Slug
	if _, err := h.svc.Join(ctx, h.owner, slug); err != nil {
		t.Fatal(err)
	}
	ownerPart := h.participantID(slug, "Ana", h.owner)

	body := []byte(`{"id":"e3","kind":"participant_joined","room":"` + view.Room.ID.String() +
		`","identity":"` + ownerPart.String() + `"}`)
	for i := 0; i < 2; i++ {
		if err := h.svc.HandleWebhook(ctx, body, mediafake.Secret); err != nil {
			t.Fatalf("participant_joined: %v", err)
		}
	}
}
