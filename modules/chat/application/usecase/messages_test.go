package usecase_test

import (
	"context"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/chat/application/port"
	"github.com/jhonsferg/corelog/modules/chat/application/usecase"
	"github.com/jhonsferg/corelog/modules/chat/domain"
	"github.com/jhonsferg/corelog/platform/apperror"
)

// send posts a message and returns the stored view, failing the test on error.
func send(t *testing.T, e *env, who domain.Actor, conv uuid.UUID, body string) usecase.MessageView {
	t.Helper()
	res, err := e.svc.Send(context.Background(), who, conv, usecase.SendInput{Body: body})
	noErr(t, err)
	return res.Message
}

// countMessages counts the stored rows of a conversation, bypassing the service.
func countMessages(t *testing.T, e *env, conv uuid.UUID) int {
	t.Helper()
	var n int
	if err := e.db.Get(&n, `SELECT COUNT(*) FROM chat_messages WHERE conversation_id = $1`, conv); err != nil {
		t.Fatal(err)
	}
	return n
}

// groupOf creates a group owned by owner with the given members.
func groupOf(t *testing.T, e *env, owner domain.Actor, members ...uuid.UUID) uuid.UUID {
	t.Helper()
	g, err := e.svc.CreateGroup(context.Background(), owner, usecase.GroupInput{Name: "chat", MemberIDs: members})
	noErr(t, err)
	e.bus.take()
	return g.Conversation.ID
}

func TestSendAppendsGapFreeSequenceAndEvents(t *testing.T) {
	e := newEnv(t)
	org := e.org()
	owner := e.user(org, "member")
	bob := e.user(org, "member")
	ctx := context.Background()
	gid := groupOf(t, e, as(owner, org), bob)

	first := send(t, e, as(owner, org), gid, "  hola  ")
	second := send(t, e, as(bob, org), gid, "respuesta\nen dos líneas")
	if first.Row.Message.Body != "hola" || first.Row.Message.Seq != 1 || first.Row.AuthorName != "Test" {
		t.Fatalf("first = %+v", first.Row)
	}
	if second.Row.Message.Seq != 2 || second.Row.Message.Kind != domain.MessageUser || second.Row.Message.Version != 1 {
		t.Fatalf("second = %+v", second.Row.Message)
	}

	e.bus.take()
	third := send(t, e, as(owner, org), gid, "tercero")
	evs := e.bus.take()
	if len(evs) != 1 || evs[0].typ != usecase.EventMessageCreated {
		t.Fatalf("events = %v, want one message.created", evTypes(evs))
	}
	if evs[0].payload["seq"] != int64(3) || evs[0].payload["message_id"] != third.Row.Message.ID.String() {
		t.Fatalf("message.created payload = %+v", evs[0].payload)
	}
	if len(evs[0].users) != 2 {
		t.Fatalf("message.created recipients = %d, want 2 members", len(evs[0].users))
	}

	// The unread counter of bob follows the conversation counter.
	v, err := e.svc.Conversation(ctx, as(bob, org), gid)
	noErr(t, err)
	if v.UnreadCount != 3 {
		t.Fatalf("bob unread = %d, want 3", v.UnreadCount)
	}
	if n := countMessages(t, e, gid); n != 3 {
		t.Fatalf("stored messages = %d, want 3", n)
	}
}

func TestSendRejectsInvalidInput(t *testing.T) {
	e := newEnv(t)
	org := e.org()
	owner := e.user(org, "member")
	gid := groupOf(t, e, as(owner, org))
	ctx := context.Background()
	actor := as(owner, org)

	cases := map[string]usecase.SendInput{
		"empty body":          {Body: "   "},
		"too long":            {Body: strings.Repeat("a", domain.MaxBodyRunes+1)},
		"control character":   {Body: "hola\x07"},
		"idempotency too big": {Body: "x", IdempotencyKey: strings.Repeat("k", domain.MaxIdempotencyKeyLen+1)},
		"idempotency space":   {Body: "x", IdempotencyKey: "con espacio"},
	}
	for name, in := range cases {
		_, err := e.svc.Send(ctx, actor, gid, in)
		if err == nil {
			t.Fatalf("%s: accepted", name)
		}
		wantKind(t, err, apperror.KindValidation)
	}
	if n := countMessages(t, e, gid); n != 0 {
		t.Fatalf("rejected sends stored %d messages", n)
	}
}

func TestSendPermissions(t *testing.T) {
	e := newEnv(t)
	org := e.org()
	owner := e.user(org, "member")
	outsider := e.user(org, "member")
	foreign := e.user(e.org(), "member")
	ctx := context.Background()
	gid := groupOf(t, e, as(owner, org))

	_, err := e.svc.Send(ctx, as(outsider, org), gid, usecase.SendInput{Body: "hola"})
	wantNotFound(t, err)
	_, err = e.svc.Send(ctx, as(foreign, org), gid, usecase.SendInput{Body: "hola"})
	wantNotFound(t, err)
	_, err = e.svc.Send(ctx, as(owner, org), uuid.New(), usecase.SendInput{Body: "hola"})
	wantNotFound(t, err)

	ch, err := e.svc.CreateChannel(ctx, as(owner, org), usecase.ChannelInput{Name: "archivo", Visibility: "public"})
	noErr(t, err)
	send(t, e, as(owner, org), ch.Conversation.ID, "antes")
	noErr(t, e.svc.Archive(ctx, as(owner, org), ch.Conversation.ID))
	_, err = e.svc.Send(ctx, as(owner, org), ch.Conversation.ID, usecase.SendInput{Body: "despues"})
	wantKind(t, err, apperror.KindConflict)
}

func TestSendIdempotency(t *testing.T) {
	e := newEnv(t)
	org := e.org()
	alice := e.user(org, "member")
	bob := e.user(org, "member")
	ctx := context.Background()
	gid := groupOf(t, e, as(alice, org), bob)
	root := send(t, e, as(alice, org), gid, "raiz")
	e.bus.take()

	key := "pedido-1"
	first, err := e.svc.Send(ctx, as(alice, org), gid, usecase.SendInput{Body: "pago", IdempotencyKey: key})
	noErr(t, err)
	if first.Replayed {
		t.Fatal("first send reported as replayed")
	}
	if n := len(e.bus.take()); n != 1 {
		t.Fatalf("first send published %d broadcasts, want 1 message.created", n)
	}

	// A retry with the same key and body returns the stored message and publishes nothing.
	retry, err := e.svc.Send(ctx, as(alice, org), gid, usecase.SendInput{Body: "pago", IdempotencyKey: key})
	noErr(t, err)
	if !retry.Replayed || retry.Message.Row.Message.ID != first.Message.Row.Message.ID || retry.Message.Row.Message.Seq != first.Message.Row.Message.Seq {
		t.Fatalf("retry = %+v, want replay of %s", retry, first.Message.Row.Message.ID)
	}
	if n := len(e.bus.take()); n != 0 {
		t.Fatalf("replay published %d events", n)
	}
	if n := countMessages(t, e, gid); n != 2 {
		t.Fatalf("stored messages = %d, want 2 (root and pago)", n)
	}

	// The same key with another body is a conflict.
	_, err = e.svc.Send(ctx, as(alice, org), gid, usecase.SendInput{Body: "otro", IdempotencyKey: key})
	wantKind(t, err, apperror.KindConflict)

	// The same key and body but another thread is a conflict too.
	_, err = e.svc.Send(ctx, as(alice, org), gid, usecase.SendInput{Body: "pago", IdempotencyKey: key, ParentID: &root.Row.Message.ID})
	wantKind(t, err, apperror.KindConflict)

	// Keys are scoped to the author: bob may use the same key for his own message.
	bobMsg, err := e.svc.Send(ctx, as(bob, org), gid, usecase.SendInput{Body: "pago", IdempotencyKey: key})
	noErr(t, err)
	if bobMsg.Replayed || bobMsg.Message.Row.Message.ID == first.Message.Row.Message.ID {
		t.Fatal("another author's send was treated as a replay")
	}

	// Without a key every send is a new message.
	a := send(t, e, as(alice, org), gid, "sin clave")
	b := send(t, e, as(alice, org), gid, "sin clave")
	if a.Row.Message.ID == b.Row.Message.ID {
		t.Fatal("sends without a key collapsed into one message")
	}
}

func TestSendIdempotencyConcurrentRetriesStoreOneMessage(t *testing.T) {
	e := newEnv(t)
	org := e.org()
	alice := e.user(org, "member")
	bob := e.user(org, "member")
	ctx := context.Background()
	gid := groupOf(t, e, as(alice, org), bob)

	const workers = 5
	var wg sync.WaitGroup
	results := make([]usecase.SendResult, workers)
	errs := make([]error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			results[i], errs[i] = e.svc.Send(ctx, as(alice, org), gid, usecase.SendInput{Body: "unico", IdempotencyKey: "same"})
		}(i)
	}
	wg.Wait()

	replays := 0
	for i := 0; i < workers; i++ {
		if errs[i] != nil {
			t.Fatalf("worker %d: %v", i, errs[i])
		}
		if results[i].Message.Row.Message.ID != results[0].Message.Row.Message.ID {
			t.Fatalf("worker %d stored a different message", i)
		}
		if results[i].Replayed {
			replays++
		}
	}
	if replays != workers-1 {
		t.Fatalf("replayed = %d, want %d", replays, workers-1)
	}
	if n := countMessages(t, e, gid); n != 1 {
		t.Fatalf("stored messages = %d, want 1", n)
	}
}

func TestSendMentionsUsersAndSpecialGroups(t *testing.T) {
	e := newEnv(t)
	org := e.org()
	owner := e.user(org, "member")
	bob := e.user(org, "member")
	carol := e.user(org, "member")
	outsider := e.user(org, "member")
	ctx := context.Background()
	gid := groupOf(t, e, as(owner, org), bob, carol)

	res, err := e.svc.Send(ctx, as(owner, org), gid, usecase.SendInput{
		Body: "hola @bob @bob", UserIDs: []uuid.UUID{bob, bob}, Special: domain.SpecialHere,
	})
	noErr(t, err)
	mentions := res.Message.Row.Message.Mentions
	if len(mentions) != 2 {
		t.Fatalf("mentions = %+v, want bob once and @here", mentions)
	}
	if mentions[0].UserID == nil || *mentions[0].UserID != bob || mentions[1].Special != domain.SpecialHere {
		t.Fatalf("mentions = %+v", mentions)
	}
	evs := e.bus.take()
	var mentionEvents int
	for _, ev := range evs {
		if ev.typ == usecase.EventMentionCreated {
			mentionEvents++
		}
	}
	if mentionEvents != 2 {
		t.Fatalf("mention events = %d, want 2 in %v", mentionEvents, evTypes(evs))
	}

	// Mentioning someone who is not a member of the conversation is rejected.
	_, err = e.svc.Send(ctx, as(owner, org), gid, usecase.SendInput{Body: "ojo", UserIDs: []uuid.UUID{outsider}})
	wantKind(t, err, apperror.KindValidation)

	// A removed member is not a valid mention target either.
	noErr(t, e.svc.RemoveMember(ctx, as(owner, org), gid, carol))
	_, err = e.svc.Send(ctx, as(owner, org), gid, usecase.SendInput{Body: "ojo", UserIDs: []uuid.UUID{carol}})
	wantKind(t, err, apperror.KindValidation)

	// Special mentions and too many person mentions are rule violations.
	_, err = e.svc.Send(ctx, as(owner, org), gid, usecase.SendInput{Body: "x", Special: domain.Special("todos")})
	wantKind(t, err, apperror.KindValidation)
	tooMany := make([]uuid.UUID, domain.MaxMentionUsers+1)
	for i := range tooMany {
		tooMany[i] = uuid.New()
	}
	_, err = e.svc.Send(ctx, as(owner, org), gid, usecase.SendInput{Body: "x", UserIDs: tooMany})
	wantKind(t, err, apperror.KindValidation)

	// Direct conversations have no special mentions.
	dm, _, err := e.svc.OpenDirect(ctx, as(owner, org), bob)
	noErr(t, err)
	_, err = e.svc.Send(ctx, as(owner, org), dm.Conversation.ID, usecase.SendInput{Body: "x", Special: domain.SpecialChannel})
	wantKind(t, err, apperror.KindValidation)

	// A direct mention is allowed.
	dmRes, err := e.svc.Send(ctx, as(owner, org), dm.Conversation.ID, usecase.SendInput{Body: "tu turno", UserIDs: []uuid.UUID{bob}})
	noErr(t, err)
	if len(dmRes.Message.Row.Message.Mentions) != 1 {
		t.Fatalf("direct mention = %+v", dmRes.Message.Row.Message.Mentions)
	}
}

func TestRepliesStayInTheirThread(t *testing.T) {
	e := newEnv(t)
	org := e.org()
	owner := e.user(org, "member")
	bob := e.user(org, "member")
	outsider := e.user(org, "member")
	ctx := context.Background()
	gid := groupOf(t, e, as(owner, org), bob)
	other := groupOf(t, e, as(owner, org), bob)
	root := send(t, e, as(owner, org), gid, "raiz")

	reply, err := e.svc.Send(ctx, as(bob, org), gid, usecase.SendInput{Body: "respuesta", ParentID: ptr(root.Row.Message.ID)})
	noErr(t, err)
	if reply.Message.Row.Message.ParentID == nil || *reply.Message.Row.Message.ParentID != root.Row.Message.ID {
		t.Fatalf("reply parent = %v", reply.Message.Row.Message.ParentID)
	}
	_, err = e.svc.Send(ctx, as(owner, org), gid, usecase.SendInput{Body: "en hilo", ParentID: ptr(reply.Message.Row.Message.ID)})
	wantKind(t, err, apperror.KindValidation)

	_, err = e.svc.Send(ctx, as(owner, org), gid, usecase.SendInput{Body: "fantasma", ParentID: ptr(uuid.New())})
	wantNotFound(t, err)
	_, err = e.svc.Send(ctx, as(owner, org), other, usecase.SendInput{Body: "cruzado", ParentID: ptr(root.Row.Message.ID)})
	wantNotFound(t, err)

	replies, err := e.svc.Replies(ctx, as(bob, org), gid, root.Row.Message.ID, 0, 0)
	noErr(t, err)
	if len(replies) != 1 || replies[0].Row.Message.ID != reply.Message.Row.Message.ID {
		t.Fatalf("replies = %+v, want only the reply of the thread", replies)
	}
	if _, err := e.svc.Replies(ctx, as(outsider, org), gid, root.Row.Message.ID, 0, 0); err == nil {
		t.Fatal("outsider read the replies")
	} else {
		wantNotFound(t, err)
	}
	_, err = e.svc.Replies(ctx, as(bob, org), gid, uuid.New(), 0, 0)
	wantNotFound(t, err)

	// A deleted root cannot receive new replies.
	noErr(t, e.svc.Delete(ctx, as(owner, org), gid, root.Row.Message.ID))
	_, err = e.svc.Send(ctx, as(bob, org), gid, usecase.SendInput{Body: "tarde", ParentID: ptr(root.Row.Message.ID)})
	wantKind(t, err, apperror.KindConflict)
}

func TestMessagesPaging(t *testing.T) {
	e := newEnv(t)
	org := e.org()
	owner := e.user(org, "member")
	bob := e.user(org, "member")
	outsider := e.user(org, "member")
	ctx := context.Background()
	gid := groupOf(t, e, as(owner, org), bob)
	for i := 1; i <= 5; i++ {
		send(t, e, as(owner, org), gid, "mensaje")
	}

	seqs := func(views []usecase.MessageView) []int64 {
		out := make([]int64, 0, len(views))
		for _, v := range views {
			out = append(out, v.Row.Message.Seq)
		}
		return out
	}
	eq := func(got, want []int64) bool {
		if len(got) != len(want) {
			return false
		}
		for i := range got {
			if got[i] != want[i] {
				return false
			}
		}
		return true
	}

	all, err := e.svc.Messages(ctx, as(bob, org), gid, port.MessageQuery{})
	noErr(t, err)
	if !eq(seqs(all), []int64{1, 2, 3, 4, 5}) {
		t.Fatalf("default page = %v, want 1..5 ascending", seqs(all))
	}

	newest, err := e.svc.Messages(ctx, as(bob, org), gid, port.MessageQuery{Limit: 2})
	noErr(t, err)
	if !eq(seqs(newest), []int64{4, 5}) {
		t.Fatalf("newest 2 = %v, want 4 5", seqs(newest))
	}

	before := int64(4)
	older, err := e.svc.Messages(ctx, as(bob, org), gid, port.MessageQuery{BeforeSeq: &before, Limit: 2})
	noErr(t, err)
	if !eq(seqs(older), []int64{2, 3}) {
		t.Fatalf("before 4 = %v, want 2 3", seqs(older))
	}

	after := int64(2)
	newer, err := e.svc.Messages(ctx, as(bob, org), gid, port.MessageQuery{AfterSeq: &after})
	noErr(t, err)
	if !eq(seqs(newer), []int64{3, 4, 5}) {
		t.Fatalf("after 2 = %v, want 3 4 5", seqs(newer))
	}

	_, err = e.svc.Messages(ctx, as(bob, org), gid, port.MessageQuery{BeforeSeq: &before, AfterSeq: &after})
	wantKind(t, err, apperror.KindValidation)

	_, err = e.svc.Messages(ctx, as(outsider, org), gid, port.MessageQuery{})
	wantNotFound(t, err)
}

func TestEditMessageRules(t *testing.T) {
	e := newEnv(t)
	org := e.org()
	owner := e.user(org, "member")
	bob := e.user(org, "member")
	outsider := e.user(org, "member")
	ctx := context.Background()
	gid := groupOf(t, e, as(owner, org), bob)
	msg := send(t, e, as(owner, org), gid, "borrador")
	id := msg.Row.Message.ID
	e.bus.take()

	edited, err := e.svc.Edit(ctx, as(owner, org), gid, id, "  version final ")
	noErr(t, err)
	if edited.Row.Message.Body != "version final" || edited.Row.Message.Version != 2 || edited.Row.Message.EditedAt == nil {
		t.Fatalf("edited = %+v", edited.Row.Message)
	}
	evs := e.bus.take()
	if len(evs) != 1 || evs[0].typ != usecase.EventMessageEdited || evs[0].payload["version"] != 2 {
		t.Fatalf("edit events = %v", evTypes(evs))
	}

	// The same body again changes nothing and publishes nothing.
	same, err := e.svc.Edit(ctx, as(owner, org), gid, id, "version final")
	noErr(t, err)
	if same.Row.Message.Version != 2 || len(e.bus.take()) != 0 {
		t.Fatalf("no-op edit bumped the version to %d", same.Row.Message.Version)
	}

	_, err = e.svc.Edit(ctx, as(bob, org), gid, id, "robado")
	wantKind(t, err, apperror.KindForbidden)
	_, err = e.svc.Edit(ctx, as(outsider, org), gid, id, "robado")
	wantNotFound(t, err)
	_, err = e.svc.Edit(ctx, as(owner, org), gid, id, "   ")
	wantKind(t, err, apperror.KindValidation)
	_, err = e.svc.Edit(ctx, as(owner, org), gid, uuid.New(), "nada")
	wantNotFound(t, err)

	// Messages of another conversation are not reachable through this one.
	other := groupOf(t, e, as(owner, org))
	_, err = e.svc.Edit(ctx, as(owner, org), other, id, "cruzado")
	wantNotFound(t, err)

	// System messages are never edited by their author.
	sysID := uuid.New()
	e.exec(`INSERT INTO chat_messages (id, conversation_id, seq, author_id, kind, body) VALUES ($1, $2, 50, $3, 'system', 'Sistema')`,
		sysID, gid, owner)
	_, err = e.svc.Edit(ctx, as(owner, org), gid, sysID, "cambio")
	wantKind(t, err, apperror.KindForbidden)

	// Deleted messages cannot be edited.
	noErr(t, e.svc.Delete(ctx, as(owner, org), gid, id))
	_, err = e.svc.Edit(ctx, as(owner, org), gid, id, "resucitado")
	wantKind(t, err, apperror.KindConflict)
}

func TestEditInArchivedChannelIsRejected(t *testing.T) {
	e := newEnv(t)
	org := e.org()
	owner := e.user(org, "member")
	ctx := context.Background()

	ch, err := e.svc.CreateChannel(ctx, as(owner, org), usecase.ChannelInput{Name: "historico", Visibility: "public"})
	noErr(t, err)
	msg := send(t, e, as(owner, org), ch.Conversation.ID, "original")
	noErr(t, e.svc.Archive(ctx, as(owner, org), ch.Conversation.ID))

	_, err = e.svc.Edit(ctx, as(owner, org), ch.Conversation.ID, msg.Row.Message.ID, "cambio")
	wantKind(t, err, apperror.KindConflict)
}

func TestDeleteMessageRules(t *testing.T) {
	e := newEnv(t)
	org := e.org()
	owner := e.user(org, "member")
	bob := e.user(org, "member")
	carol := e.user(org, "member")
	outsider := e.user(org, "member")
	ctx := context.Background()
	gid := groupOf(t, e, as(owner, org), bob, carol)

	own := send(t, e, as(bob, org), gid, "mio")
	byOthers := send(t, e, as(carol, org), gid, "de carol")
	e.bus.take()

	// The author deletes her own message; the body leaves the API but stays in the row.
	noErr(t, e.svc.Delete(ctx, as(bob, org), gid, own.Row.Message.ID))
	evs := e.bus.take()
	if len(evs) == 0 || evs[0].typ != usecase.EventMessageDeleted {
		t.Fatalf("delete events = %v", evTypes(evs))
	}
	views, err := e.svc.Messages(ctx, as(owner, org), gid, port.MessageQuery{})
	noErr(t, err)
	var gone usecase.MessageView
	for _, v := range views {
		if v.Row.Message.ID == own.Row.Message.ID {
			gone = v
		}
	}
	if !gone.Row.Message.Deleted() || gone.Row.Message.Visible() != "" || gone.Row.Message.DeletedBy == nil ||
		*gone.Row.Message.DeletedBy != bob {
		t.Fatalf("deleted message = %+v", gone.Row.Message)
	}

	// The owner of a group moderates the messages of others.
	noErr(t, e.svc.Delete(ctx, as(owner, org), gid, byOthers.Row.Message.ID))

	_, err = e.svc.Messages(ctx, as(owner, org), gid, port.MessageQuery{})
	noErr(t, err)
	err = e.svc.Delete(ctx, as(owner, org), gid, own.Row.Message.ID)
	wantKind(t, err, apperror.KindConflict)

	fresh := send(t, e, as(carol, org), gid, "otra")
	err = e.svc.Delete(ctx, as(bob, org), gid, fresh.Row.Message.ID)
	wantKind(t, err, apperror.KindForbidden)
	err = e.svc.Delete(ctx, as(outsider, org), gid, fresh.Row.Message.ID)
	wantNotFound(t, err)
	err = e.svc.Delete(ctx, as(owner, org), gid, uuid.New())
	wantNotFound(t, err)

	// Direct conversations have no moderator: only the author deletes.
	dm, _, err := e.svc.OpenDirect(ctx, as(owner, org), bob)
	noErr(t, err)
	dmMsg := send(t, e, as(owner, org), dm.Conversation.ID, "privado")
	err = e.svc.Delete(ctx, as(bob, org), dm.Conversation.ID, dmMsg.Row.Message.ID)
	wantKind(t, err, apperror.KindForbidden)
	noErr(t, e.svc.Delete(ctx, as(owner, org), dm.Conversation.ID, dmMsg.Row.Message.ID))
}
