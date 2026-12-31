package usecase_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/chat/adapter/out/postgres"
	"github.com/jhonsferg/corelog/modules/chat/application/usecase"
)

func TestLiveEventsReachOnlyCurrentRecipients(t *testing.T) {
	e := newEnv(t)
	org := e.org()
	owner := e.user(org, "member")
	bob := e.user(org, "member")
	carol := e.user(org, "member")
	dan := e.user(org, "member")
	erin := e.user(org, "member")
	ctx := context.Background()
	gid := groupOf(t, e, as(owner, org), bob, carol, dan, erin)

	// bob leaves, carol is deactivated, dan leaves the organization.
	noErr(t, e.svc.Leave(ctx, as(bob, org), gid))
	e.deactivate(carol)
	e.exec(`DELETE FROM organization_members WHERE organization_id = $1 AND user_id = $2`, org, dan)
	e.bus.take()

	send(t, e, as(owner, org), gid, "solo para los vigentes")
	evs := e.bus.take()
	if len(evs) != 1 {
		t.Fatalf("events = %v, want one message.created", evTypes(evs))
	}
	got := map[uuid.UUID]bool{}
	for _, id := range evs[0].users {
		got[id] = true
	}
	if len(got) != 2 || !got[owner] || !got[erin] {
		t.Fatalf("recipients = %v, want owner and erin only", evs[0].users)
	}
	for _, gone := range []uuid.UUID{bob, carol, dan} {
		if got[gone] {
			t.Fatalf("user %s is not a recipient but received the event", gone)
		}
	}
}

func TestRemovedMemberReceivesRemovalOnly(t *testing.T) {
	e := newEnv(t)
	org := e.org()
	owner := e.user(org, "member")
	bob := e.user(org, "member")
	carol := e.user(org, "member")
	ctx := context.Background()
	gid := groupOf(t, e, as(owner, org), bob, carol)

	noErr(t, e.svc.RemoveMember(ctx, as(owner, org), gid, bob))
	evs := e.bus.take()
	if len(evs) != 1 || evs[0].typ != usecase.EventMemberRemoved {
		t.Fatalf("events = %v, want one member.removed", evTypes(evs))
	}
	got := map[uuid.UUID]bool{}
	for _, id := range evs[0].users {
		got[id] = true
	}
	if !got[bob] || !got[owner] || !got[carol] {
		t.Fatalf("removal recipients = %v, want the removed user plus the remaining members", evs[0].users)
	}

	// After the removal, the removed user gets nothing new.
	send(t, e, as(owner, org), gid, "despues")
	for _, ev := range e.bus.take() {
		for _, id := range ev.users {
			if id == bob {
				t.Fatalf("removed member received %s after removal", ev.typ)
			}
		}
	}
}

func TestServiceWithoutBroadcasterStillWrites(t *testing.T) {
	e := newEnv(t)
	org := e.org()
	owner := e.user(org, "member")
	bob := e.user(org, "member")
	ctx := context.Background()

	// No broadcaster and no clock, id generator or logger: the defaults apply and the writes still commit.
	quiet := usecase.New(postgres.New(e.db), usecase.Options{})
	g, err := quiet.CreateGroup(ctx, as(owner, org), usecase.GroupInput{Name: "silencio", MemberIDs: []uuid.UUID{bob}})
	noErr(t, err)
	if g.Conversation.ID == uuid.Nil || g.Conversation.CreatedAt.IsZero() {
		t.Fatalf("default clock or id generator not applied: %+v", g.Conversation)
	}
	res, err := quiet.Send(ctx, as(bob, org), g.Conversation.ID, usecase.SendInput{Body: "hola"})
	noErr(t, err)
	if res.Message.Row.Message.Seq != 1 {
		t.Fatalf("seq = %d, want 1", res.Message.Row.Message.Seq)
	}
	if n := len(e.bus.take()); n != 0 {
		t.Fatalf("the service without broadcaster published %d events to another bus", n)
	}
}
