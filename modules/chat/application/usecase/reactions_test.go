package usecase_test

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/chat/application/port"
	"github.com/jhonsferg/corelog/modules/chat/application/usecase"
	"github.com/jhonsferg/corelog/modules/chat/domain"
	"github.com/jhonsferg/corelog/platform/apperror"
)

// reactionsOf returns the reaction counts of one message as the viewer sees them.
func reactionsOf(t *testing.T, e *env, viewer domain.Actor, conv, msg uuid.UUID) []port.ReactionCount {
	t.Helper()
	views, err := e.svc.Messages(context.Background(), viewer, conv, port.MessageQuery{})
	noErr(t, err)
	for _, v := range views {
		if v.Row.Message.ID == msg {
			return v.Reactions
		}
	}
	t.Fatalf("message %s not in the timeline", msg)
	return nil
}

func TestReactionsAddAndRemove(t *testing.T) {
	e := newEnv(t)
	org := e.org()
	alice := e.user(org, "member")
	bob := e.user(org, "member")
	ctx := context.Background()
	gid := groupOf(t, e, as(alice, org), bob)
	msg := send(t, e, as(alice, org), gid, "reacciona")
	id := msg.Row.Message.ID
	e.bus.take()

	noErr(t, e.svc.React(ctx, as(bob, org), gid, id, "👍", true))
	evs := e.bus.take()
	if len(evs) != 1 || evs[0].typ != usecase.EventReactionChanged || evs[0].payload["added"] != true ||
		evs[0].payload["emoji"] != "👍" {
		t.Fatalf("add events = %+v", evs)
	}

	// Adding the same reaction again changes nothing and publishes nothing.
	noErr(t, e.svc.React(ctx, as(bob, org), gid, id, "👍", true))
	if n := len(e.bus.take()); n != 0 {
		t.Fatalf("duplicate reaction published %d events", n)
	}

	noErr(t, e.svc.React(ctx, as(alice, org), gid, id, "👍", true))
	e.bus.take()
	counts := reactionsOf(t, e, as(bob, org), gid, id)
	if len(counts) != 1 || counts[0].Emoji != "👍" || counts[0].Count != 2 || !counts[0].Me {
		t.Fatalf("bob's view of reactions = %+v, want 👍 x2 with me", counts)
	}
	counts = reactionsOf(t, e, as(alice, org), gid, id)
	if len(counts) != 1 || counts[0].Count != 2 {
		t.Fatalf("alice's view of reactions = %+v", counts)
	}

	noErr(t, e.svc.React(ctx, as(bob, org), gid, id, "👍", false))
	evs = e.bus.take()
	if len(evs) != 1 || evs[0].payload["added"] != false {
		t.Fatalf("remove events = %+v", evs)
	}
	counts = reactionsOf(t, e, as(bob, org), gid, id)
	if len(counts) != 1 || counts[0].Count != 1 || counts[0].Me {
		t.Fatalf("after bob removed: %+v, want 1 without me", counts)
	}

	// Removing a reaction that is not there changes nothing.
	noErr(t, e.svc.React(ctx, as(bob, org), gid, id, "🎉", false))
	if n := len(e.bus.take()); n != 0 {
		t.Fatalf("removing a missing reaction published %d events", n)
	}
}

func TestReactionsRejectInvalidInputAndState(t *testing.T) {
	e := newEnv(t)
	org := e.org()
	owner := e.user(org, "member")
	bob := e.user(org, "member")
	outsider := e.user(org, "member")
	ctx := context.Background()
	gid := groupOf(t, e, as(owner, org), bob)
	msg := send(t, e, as(owner, org), gid, "hola")
	id := msg.Row.Message.ID

	for _, bad := range []string{"", "con espacio", "tab\tx", strings.Repeat("e", domain.MaxEmojiLen+1)} {
		err := e.svc.React(ctx, as(bob, org), gid, id, bad, true)
		wantKind(t, err, apperror.KindValidation)
	}

	err := e.svc.React(ctx, as(outsider, org), gid, id, "👍", true)
	wantNotFound(t, err)
	err = e.svc.React(ctx, as(bob, org), gid, uuid.New(), "👍", true)
	wantNotFound(t, err)
	other := groupOf(t, e, as(owner, org))
	err = e.svc.React(ctx, as(owner, org), other, id, "👍", true)
	wantNotFound(t, err)

	// A deleted message takes no reactions.
	noErr(t, e.svc.Delete(ctx, as(owner, org), gid, id))
	err = e.svc.React(ctx, as(bob, org), gid, id, "👍", true)
	wantNotFound(t, err)

	// An archived channel takes no reactions.
	ch, err := e.svc.CreateChannel(ctx, as(owner, org), usecase.ChannelInput{Name: "reacciones", Visibility: "public"})
	noErr(t, err)
	chMsg := send(t, e, as(owner, org), ch.Conversation.ID, "vivo")
	noErr(t, e.svc.Archive(ctx, as(owner, org), ch.Conversation.ID))
	err = e.svc.React(ctx, as(owner, org), ch.Conversation.ID, chMsg.Row.Message.ID, "👍", true)
	wantKind(t, err, apperror.KindConflict)
}

func TestReadMarkerMovesForwardOnly(t *testing.T) {
	e := newEnv(t)
	org := e.org()
	owner := e.user(org, "member")
	bob := e.user(org, "member")
	outsider := e.user(org, "member")
	ctx := context.Background()
	gid := groupOf(t, e, as(owner, org), bob)
	for i := 0; i < 5; i++ {
		send(t, e, as(owner, org), gid, "mensaje")
	}
	e.bus.take()

	last, err := e.svc.MarkRead(ctx, as(bob, org), gid, 3)
	noErr(t, err)
	if last != 3 {
		t.Fatalf("marker = %d, want 3", last)
	}
	v, err := e.svc.Conversation(ctx, as(bob, org), gid)
	noErr(t, err)
	if v.UnreadCount != 2 {
		t.Fatalf("unread after marking 3 of 5 = %d, want 2", v.UnreadCount)
	}

	// The marker never moves back.
	last, err = e.svc.MarkRead(ctx, as(bob, org), gid, 1)
	noErr(t, err)
	if last != 3 {
		t.Fatalf("marker moved back to %d", last)
	}

	// The marker never passes the newest message.
	last, err = e.svc.MarkRead(ctx, as(bob, org), gid, 100)
	noErr(t, err)
	if last != 5 {
		t.Fatalf("marker = %d, want it capped at 5", last)
	}
	v, err = e.svc.Conversation(ctx, as(bob, org), gid)
	noErr(t, err)
	if v.UnreadCount != 0 {
		t.Fatalf("unread after reading everything = %d, want 0", v.UnreadCount)
	}

	// The marker is personal: it produces no live event.
	if n := len(e.bus.take()); n != 0 {
		t.Fatalf("marking read published %d events", n)
	}

	// The owner's marker is independent of bob's.
	ownerView, err := e.svc.Conversation(ctx, as(owner, org), gid)
	noErr(t, err)
	if ownerView.UnreadCount != 5 || ownerView.Membership.LastReadSeq != 0 {
		t.Fatalf("owner = unread %d marker %d, want 5 unread and marker 0", ownerView.UnreadCount, ownerView.Membership.LastReadSeq)
	}

	_, err = e.svc.MarkRead(ctx, as(bob, org), gid, -1)
	wantKind(t, err, apperror.KindValidation)
	_, err = e.svc.MarkRead(ctx, as(outsider, org), gid, 2)
	wantNotFound(t, err)
}

func TestMentionsInboxAndCounts(t *testing.T) {
	e := newEnv(t)
	org := e.org()
	owner := e.user(org, "member")
	bob := e.user(org, "member")
	carol := e.user(org, "member")
	ctx := context.Background()
	gid := groupOf(t, e, as(owner, org), bob, carol)

	_, err := e.svc.Send(ctx, as(owner, org), gid, usecase.SendInput{Body: "hola @bob", UserIDs: []uuid.UUID{bob}})
	noErr(t, err)
	_, err = e.svc.Send(ctx, as(owner, org), gid, usecase.SendInput{Body: "@here reunion", Special: domain.SpecialHere})
	noErr(t, err)
	send(t, e, as(owner, org), gid, "sin mencion")
	// A message that names bob and also @here counts once.
	_, err = e.svc.Send(ctx, as(owner, org), gid, usecase.SendInput{Body: "@bob @here", UserIDs: []uuid.UUID{bob}, Special: domain.SpecialHere})
	noErr(t, err)
	gone, err := e.svc.Send(ctx, as(owner, org), gid, usecase.SendInput{Body: "borrado", UserIDs: []uuid.UUID{bob}})
	noErr(t, err)
	noErr(t, e.svc.Delete(ctx, as(owner, org), gid, gone.Message.Row.Message.ID))
	e.bus.take()

	// Bob sees his direct mention and the @here of the group; the deleted message is not listed.
	inbox, err := e.svc.Mentions(ctx, domain.Actor{UserID: bob}, 0)
	noErr(t, err)
	if len(inbox) != 3 {
		t.Fatalf("bob's inbox = %d entries, want 3 (direct, @here and both at once)", len(inbox))
	}
	for _, row := range inbox {
		if row.ConversationID != gid || row.AuthorName != "Test" || row.MessageID == gone.Message.Row.Message.ID {
			t.Fatalf("inbox row = %+v", row)
		}
	}

	// The conversation list counts the unread mentions of the actor and its unread messages.
	rows, err := e.svc.ListConversations(ctx, as(bob, org), &org, nil, 0)
	noErr(t, err)
	if len(rows) != 1 || rows[0].MentionCount != 3 || rows[0].UnreadCount != 5 {
		t.Fatalf("bob's list = %+v, want 3 mentions and 5 unread", rows)
	}

	// @here reaches every member: carol has the two messages that carry it.
	carolInbox, err := e.svc.Mentions(ctx, domain.Actor{UserID: carol}, 10)
	noErr(t, err)
	if len(carolInbox) != 2 {
		t.Fatalf("carol's inbox = %d, want the two @here mentions", len(carolInbox))
	}

	// Reading past the messages clears the inbox.
	_, err = e.svc.MarkRead(ctx, as(bob, org), gid, 1000)
	noErr(t, err)
	inbox, err = e.svc.Mentions(ctx, domain.Actor{UserID: bob}, 0)
	noErr(t, err)
	if len(inbox) != 0 {
		t.Fatalf("bob's inbox after reading = %d, want 0", len(inbox))
	}
}

func TestMentionsDisappearWhenLeavingOrOrganization(t *testing.T) {
	e := newEnv(t)
	org := e.org()
	owner := e.user(org, "member")
	bob := e.user(org, "member")
	carol := e.user(org, "member")
	ctx := context.Background()
	gid := groupOf(t, e, as(owner, org), bob, carol)
	_, err := e.svc.Send(ctx, as(owner, org), gid, usecase.SendInput{Body: "para ti", UserIDs: []uuid.UUID{bob, carol}})
	noErr(t, err)

	noErr(t, e.svc.Leave(ctx, as(bob, org), gid))
	inbox, err := e.svc.Mentions(ctx, domain.Actor{UserID: bob}, 0)
	noErr(t, err)
	if len(inbox) != 0 {
		t.Fatalf("mentions after leaving the conversation = %d, want 0", len(inbox))
	}

	e.exec(`DELETE FROM organization_members WHERE organization_id = $1 AND user_id = $2`, org, carol)
	inbox, err = e.svc.Mentions(ctx, domain.Actor{UserID: carol}, 0)
	noErr(t, err)
	if len(inbox) != 0 {
		t.Fatalf("mentions after leaving the organization = %d, want 0", len(inbox))
	}
}
