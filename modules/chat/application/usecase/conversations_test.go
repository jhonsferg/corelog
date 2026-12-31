package usecase_test

import (
	"context"
	"sync"
	"testing"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/chat/application/port"
	"github.com/jhonsferg/corelog/modules/chat/application/usecase"
	"github.com/jhonsferg/corelog/modules/chat/domain"
	"github.com/jhonsferg/corelog/platform/apperror"
)

// memberIDs returns the user ids of the members, in the order the service lists them.
func memberIDs(members []port.MemberView) []uuid.UUID {
	out := make([]uuid.UUID, 0, len(members))
	for _, m := range members {
		out = append(out, m.Membership.UserID)
	}
	return out
}

// roleOf returns the role of a user among the active members, or "" when it is not one.
func roleOf(members []port.MemberView, user uuid.UUID) domain.Role {
	for _, m := range members {
		if m.Membership.UserID == user {
			return m.Membership.Role
		}
	}
	return ""
}

func contains(ids []uuid.UUID, id uuid.UUID) bool {
	for _, x := range ids {
		if x == id {
			return true
		}
	}
	return false
}

func TestOpenDirectCreatesOnceAndReturnsExisting(t *testing.T) {
	e := newEnv(t)
	org := e.org()
	alice := e.user(org, "member")
	bob := e.user(org, "member")

	first, created, err := e.svc.OpenDirect(context.Background(), as(alice, org), bob)
	must(t, first, err)
	if !created {
		t.Fatal("first open: created = false, want true")
	}
	if first.Conversation.Kind != domain.KindDM || first.Conversation.Visibility != domain.VisibilityPrivate {
		t.Fatalf("kind/visibility = %s/%s, want dm/private", first.Conversation.Kind, first.Conversation.Visibility)
	}
	if first.Membership.Role != domain.RoleMember || first.UnreadCount != 0 {
		t.Fatalf("membership = %+v unread = %d", first.Membership, first.UnreadCount)
	}
	evs := e.bus.take()
	if len(evs) != 1 || evs[0].typ != usecase.EventConversationCreated {
		t.Fatalf("events = %+v, want one conversation.created", evs)
	}
	if evs[0].payload["member_count"] != 2 || len(evs[0].users) != 2 {
		t.Fatalf("created event = %+v, want two recipients and member_count 2", evs[0])
	}

	again, created, err := e.svc.OpenDirect(context.Background(), as(bob, org), alice)
	must(t, again, err)
	if created {
		t.Fatal("second open from the other side: created = true, want false")
	}
	if again.Conversation.ID != first.Conversation.ID {
		t.Fatalf("second open returned %s, want %s", again.Conversation.ID, first.Conversation.ID)
	}
	if n := len(e.bus.take()); n != 0 {
		t.Fatalf("reopening published %d events, want none", n)
	}
}

func TestOpenDirectConcurrentCallsShareOneConversation(t *testing.T) {
	e := newEnv(t)
	org := e.org()
	alice := e.user(org, "member")
	bob := e.user(org, "member")

	const workers = 6
	var wg sync.WaitGroup
	ids := make([]uuid.UUID, workers)
	createdCount := 0
	var mu sync.Mutex
	errs := make([]error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			v, created, err := e.svc.OpenDirect(context.Background(), as(alice, org), bob)
			errs[i] = err
			ids[i] = v.Conversation.ID
			if created {
				mu.Lock()
				createdCount++
				mu.Unlock()
			}
		}(i)
	}
	wg.Wait()
	for i := range workers {
		if errs[i] != nil {
			t.Fatalf("worker %d: %v", i, errs[i])
		}
		if ids[i] != ids[0] {
			t.Fatalf("worker %d got conversation %s, want %s", i, ids[i], ids[0])
		}
	}
	if createdCount != 1 {
		t.Fatalf("created by %d calls, want exactly 1", createdCount)
	}
}

func TestOpenDirectRejectsInvalidRequests(t *testing.T) {
	e := newEnv(t)
	org := e.org()
	alice := e.user(org, "member")
	bob := e.user(org, "member")
	guest := e.user(org, "guest")
	outsider := e.user(e.org(), "member")
	stranger := e.user(e.org(), "member") // member of another organization only

	ctx := context.Background()
	_, _, err := e.svc.OpenDirect(ctx, as(alice, org), alice)
	wantKind(t, err, apperror.KindValidation)

	_, _, err = e.svc.OpenDirect(ctx, as(alice, org), stranger)
	wantKind(t, err, apperror.KindNotFound)

	_, _, err = e.svc.OpenDirect(ctx, as(guest, org), bob)
	wantKind(t, err, apperror.KindForbidden)

	_, _, err = e.svc.OpenDirect(ctx, as(outsider, org), bob)
	wantKind(t, err, apperror.KindForbidden)

	_, _, err = e.svc.OpenDirect(ctx, domain.Actor{OrgID: org}, bob)
	wantKind(t, err, apperror.KindForbidden)

	e.deactivate(bob)
	_, _, err = e.svc.OpenDirect(ctx, as(alice, org), bob)
	wantKind(t, err, apperror.KindNotFound)
}

func TestCreateGroupWithOwnerAndMembers(t *testing.T) {
	e := newEnv(t)
	org := e.org()
	owner := e.user(org, "member")
	bob := e.user(org, "member")
	carol := e.user(org, "admin")
	ctx := context.Background()

	g, err := e.svc.CreateGroup(ctx, as(owner, org), usecase.GroupInput{
		Name:      "  Equipo   norte ",
		MemberIDs: []uuid.UUID{bob, carol, owner, uuid.Nil, bob},
	})
	must(t, g, err)
	if g.Conversation.Kind != domain.KindGroup || g.Conversation.Name != "Equipo   norte" {
		t.Fatalf("group = kind %s name %q", g.Conversation.Kind, g.Conversation.Name)
	}
	if g.Membership.Role != domain.RoleOwner {
		t.Fatalf("creator role = %s, want owner", g.Membership.Role)
	}
	members, err := e.svc.Members(ctx, as(owner, org), g.Conversation.ID)
	must(t, members, err)
	if len(members) != 3 || roleOf(members, owner) != domain.RoleOwner ||
		roleOf(members, bob) != domain.RoleMember || roleOf(members, carol) != domain.RoleMember {
		t.Fatalf("members = %+v, want owner plus two members", members)
	}

	evs := e.bus.take()
	if len(evs) != 3 || evs[0].typ != usecase.EventConversationCreated || evs[1].typ != usecase.EventMemberAdded {
		t.Fatalf("events = %v, want created plus one member.added per invited user", evTypes(evs))
	}
}

func TestCreateGroupRejectsInvalidRequests(t *testing.T) {
	e := newEnv(t)
	org := e.org()
	owner := e.user(org, "member")
	guest := e.user(org, "guest")
	ctx := context.Background()

	_, err := e.svc.CreateGroup(ctx, as(guest, org), usecase.GroupInput{Name: "x"})
	wantKind(t, err, apperror.KindForbidden)

	// Groups may be unnamed: a blank name is stored as an empty string.
	blank, err := e.svc.CreateGroup(ctx, as(owner, org), usecase.GroupInput{Name: "   "})
	noErr(t, err)
	if blank.Conversation.Name != "" {
		t.Fatalf("blank group name = %q, want empty", blank.Conversation.Name)
	}

	big := make([]uuid.UUID, domain.MaxGroupMembersOnCreate)
	for i := range big {
		big[i] = uuid.New()
	}
	_, err = e.svc.CreateGroup(ctx, as(owner, org), usecase.GroupInput{Name: "grande", MemberIDs: big})
	wantKind(t, err, apperror.KindValidation)

	foreign := e.user(e.org(), "member")
	_, err = e.svc.CreateGroup(ctx, as(owner, org), usecase.GroupInput{Name: "ajeno", MemberIDs: []uuid.UUID{foreign}})
	wantKind(t, err, apperror.KindValidation)
}

func TestCreateChannelLinkedToTeamOrProject(t *testing.T) {
	e := newEnv(t)
	org := e.org()
	member := e.user(org, "member")
	other := e.user(org, "member")
	ctx := context.Background()

	team := e.team(org, member)
	project := e.project(org, member, member)

	ch, err := e.svc.CreateChannel(ctx, as(member, org), usecase.ChannelInput{
		Name: "general", Topic: " Todo  el equipo ", Visibility: "public", TeamID: &team,
	})
	must(t, ch, err)
	if ch.Conversation.Kind != domain.KindChannel || ch.Conversation.Visibility != domain.VisibilityPublic {
		t.Fatalf("channel kind/visibility = %s/%s", ch.Conversation.Kind, ch.Conversation.Visibility)
	}
	if ch.Conversation.TeamID == nil || *ch.Conversation.TeamID != team || ch.Conversation.Topic != "Todo  el equipo" {
		t.Fatalf("channel = %+v, want team link and normalised topic", ch.Conversation)
	}
	if ch.Membership.Role != domain.RoleOwner {
		t.Fatalf("channel creator role = %s, want owner", ch.Membership.Role)
	}

	pr, err := e.svc.CreateChannel(ctx, as(member, org), usecase.ChannelInput{
		Name: "proyecto", Visibility: "private", ProjectID: &project,
	})
	must(t, pr, err)
	if pr.Conversation.ProjectID == nil || *pr.Conversation.ProjectID != project {
		t.Fatalf("project channel = %+v, want project link", pr.Conversation)
	}

	_, err = e.svc.CreateChannel(ctx, as(other, org), usecase.ChannelInput{Name: "ajeno", Visibility: "private", TeamID: &team})
	wantKind(t, err, apperror.KindForbidden)
	_, err = e.svc.CreateChannel(ctx, as(other, org), usecase.ChannelInput{Name: "ajeno", Visibility: "private", ProjectID: &project})
	wantKind(t, err, apperror.KindForbidden)

	both := e.team(org)
	_, err = e.svc.CreateChannel(ctx, as(member, org), usecase.ChannelInput{
		Name: "doble", Visibility: "private", TeamID: &both, ProjectID: &project,
	})
	wantKind(t, err, apperror.KindValidation)
}

func TestCreateChannelRejectsInvalidRequests(t *testing.T) {
	e := newEnv(t)
	org := e.org()
	member := e.user(org, "member")
	guest := e.user(org, "guest")
	ctx := context.Background()

	_, err := e.svc.CreateChannel(ctx, as(guest, org), usecase.ChannelInput{Name: "x", Visibility: "private"})
	wantKind(t, err, apperror.KindForbidden)

	_, err = e.svc.CreateChannel(ctx, as(member, org), usecase.ChannelInput{Name: "", Visibility: "private"})
	wantKind(t, err, apperror.KindValidation)

	_, err = e.svc.CreateChannel(ctx, as(member, org), usecase.ChannelInput{Name: "ok", Visibility: "secreto"})
	wantKind(t, err, apperror.KindValidation)

	_, err = e.svc.CreateChannel(ctx, as(member, org), usecase.ChannelInput{Name: "ok", Visibility: "private", Topic: "\x01"})
	wantKind(t, err, apperror.KindValidation)

	_, err = e.svc.CreateChannel(ctx, as(member, org), usecase.ChannelInput{Name: "General", Visibility: "private"})
	noErr(t, err)
	_, err = e.svc.CreateChannel(ctx, as(member, org), usecase.ChannelInput{Name: "general", Visibility: "private"})
	wantKind(t, err, apperror.KindConflict)
}

func TestConversationVisibilityToMembersAndOrganizations(t *testing.T) {
	e := newEnv(t)
	org := e.org()
	owner := e.user(org, "member")
	bob := e.user(org, "member")
	outsider := e.user(org, "member")
	otherOrg := e.org()
	foreign := e.user(otherOrg, "owner")
	ctx := context.Background()

	g, err := e.svc.CreateGroup(ctx, as(owner, org), usecase.GroupInput{Name: "privado", MemberIDs: []uuid.UUID{bob}})
	must(t, g, err)
	id := g.Conversation.ID

	v, err := e.svc.Conversation(ctx, as(bob, org), id)
	must(t, v, err)
	if v.Conversation.ID != id {
		t.Fatalf("member view id = %s, want %s", v.Conversation.ID, id)
	}

	_, err = e.svc.Conversation(ctx, as(outsider, org), id)
	wantNotFound(t, err)
	_, err = e.svc.Conversation(ctx, as(foreign, otherOrg), id)
	wantNotFound(t, err)
	_, err = e.svc.Conversation(ctx, as(owner, org), uuid.New())
	wantNotFound(t, err)

	members, err := e.svc.Members(ctx, as(bob, org), id)
	must(t, members, err)
	if len(members) != 2 {
		t.Fatalf("members = %d, want 2", len(members))
	}
	_, err = e.svc.Members(ctx, as(outsider, org), id)
	wantNotFound(t, err)

}

func TestUpdateChannelByOwnerOnly(t *testing.T) {
	e := newEnv(t)
	org := e.org()
	owner := e.user(org, "member")
	member := e.user(org, "member")
	outsider := e.user(org, "member")
	ctx := context.Background()

	ch, err := e.svc.CreateChannel(ctx, as(owner, org), usecase.ChannelInput{Name: "dev", Visibility: "public"})
	must(t, ch, err)
	id := ch.Conversation.ID
	_, err = e.svc.Join(ctx, as(member, org), id)
	noErr(t, err)
	e.bus.take()

	name, topic := "desarrollo", "Cosas de dev"
	v, err := e.svc.UpdateConversation(ctx, as(owner, org), id, usecase.ConversationPatch{Name: &name, Topic: &topic})
	must(t, v, err)
	if v.Conversation.Name != "desarrollo" || v.Conversation.Topic != "Cosas de dev" {
		t.Fatalf("updated = %q / %q", v.Conversation.Name, v.Conversation.Topic)
	}
	evs := e.bus.take()
	if len(evs) != 1 || evs[0].typ != usecase.EventConversationUpdated {
		t.Fatalf("events = %v, want one conversation.updated", evTypes(evs))
	}

	// An empty patch changes nothing and publishes nothing.
	same, err := e.svc.UpdateConversation(ctx, as(owner, org), id, usecase.ConversationPatch{})
	must(t, same, err)
	if same.Conversation.Name != "desarrollo" || len(e.bus.take()) != 0 {
		t.Fatal("empty patch changed the channel or published an event")
	}

	_, err = e.svc.UpdateConversation(ctx, as(member, org), id, usecase.ConversationPatch{Name: &name})
	wantKind(t, err, apperror.KindForbidden)
	_, err = e.svc.UpdateConversation(ctx, as(outsider, org), id, usecase.ConversationPatch{Name: &name})
	wantNotFound(t, err)

	bad := ""
	_, err = e.svc.UpdateConversation(ctx, as(owner, org), id, usecase.ConversationPatch{Name: &bad})
	wantKind(t, err, apperror.KindValidation)
	long := repeat('x', 501)
	_, err = e.svc.UpdateConversation(ctx, as(owner, org), id, usecase.ConversationPatch{Topic: &long})
	wantKind(t, err, apperror.KindValidation)

	other, err := e.svc.CreateChannel(ctx, as(owner, org), usecase.ChannelInput{Name: "random", Visibility: "public"})
	must(t, other, err)
	taken := "desarrollo"
	_, err = e.svc.UpdateConversation(ctx, as(owner, org), other.Conversation.ID, usecase.ConversationPatch{Name: &taken})
	wantKind(t, err, apperror.KindConflict)

	g, err := e.svc.CreateGroup(ctx, as(owner, org), usecase.GroupInput{Name: "grupo"})
	must(t, g, err)
	_, err = e.svc.UpdateConversation(ctx, as(owner, org), g.Conversation.ID, usecase.ConversationPatch{Name: &name})
	wantKind(t, err, apperror.KindConflict)
}

func TestArchiveChannelPermissions(t *testing.T) {
	e := newEnv(t)
	org := e.org()
	owner := e.user(org, "member")
	member := e.user(org, "member")
	orgAdmin := e.user(org, "admin")
	outsider := e.user(org, "member")
	ctx := context.Background()

	pub, err := e.svc.CreateChannel(ctx, as(owner, org), usecase.ChannelInput{Name: "publico", Visibility: "public"})
	must(t, pub, err)
	priv, err := e.svc.CreateChannel(ctx, as(owner, org), usecase.ChannelInput{Name: "privado", Visibility: "private"})
	must(t, priv, err)
	_, err = e.svc.Join(ctx, as(member, org), priv.Conversation.ID)
	wantNotFound(t, err)

	err = e.svc.Archive(ctx, as(member, org), pub.Conversation.ID)
	wantKind(t, err, apperror.KindForbidden)
	err = e.svc.Archive(ctx, as(outsider, org), priv.Conversation.ID)
	wantNotFound(t, err)

	// An organization administrator archives a channel without reading it.
	e.bus.take()
	noErr(t, e.svc.Archive(ctx, as(orgAdmin, org), priv.Conversation.ID))
	evs := e.bus.take()
	if len(evs) != 1 || evs[0].typ != usecase.EventConversationArchived {
		t.Fatalf("events = %v, want one conversation.archived", evTypes(evs))
	}
	err = e.svc.Archive(ctx, as(owner, org), priv.Conversation.ID)
	wantKind(t, err, apperror.KindConflict)

	noErr(t, e.svc.Archive(ctx, as(owner, org), pub.Conversation.ID))
	err = e.svc.Archive(ctx, as(owner, org), pub.Conversation.ID)
	wantKind(t, err, apperror.KindConflict)

	// Archived channels are read-only: no rename, no join.
	name := "nuevo"
	_, err = e.svc.UpdateConversation(ctx, as(owner, org), pub.Conversation.ID, usecase.ConversationPatch{Name: &name})
	wantKind(t, err, apperror.KindConflict)
	_, err = e.svc.Join(ctx, as(outsider, org), pub.Conversation.ID)
	wantKind(t, err, apperror.KindConflict)

	g, err := e.svc.CreateGroup(ctx, as(owner, org), usecase.GroupInput{Name: "grupo"})
	must(t, g, err)
	err = e.svc.Archive(ctx, as(owner, org), g.Conversation.ID)
	wantKind(t, err, apperror.KindConflict)
}

func TestMembersAddedAndRemovedOnGroups(t *testing.T) {
	e := newEnv(t)
	org := e.org()
	owner := e.user(org, "member")
	bob := e.user(org, "member")
	carol := e.user(org, "member")
	dan := e.user(org, "member")
	outsider := e.user(e.org(), "member")
	guest := e.user(org, "guest")
	ctx := context.Background()

	g, err := e.svc.CreateGroup(ctx, as(owner, org), usecase.GroupInput{Name: "grupo", MemberIDs: []uuid.UUID{bob}})
	must(t, g, err)
	id := g.Conversation.ID
	e.bus.take()

	// Any active member may add people to a group; users already active are skipped without an event.
	members, err := e.svc.AddMembers(ctx, as(bob, org), id, []uuid.UUID{carol, bob, carol, uuid.Nil})
	must(t, members, err)
	if len(members) != 3 || !contains(memberIDs(members), carol) {
		t.Fatalf("members after add = %v", memberIDs(members))
	}
	evs := e.bus.take()
	if len(evs) != 1 || evs[0].typ != usecase.EventMemberAdded || evs[0].payload["user_id"] != carol.String() {
		t.Fatalf("events = %v, want one member.added for carol", evTypes(evs))
	}
	_, err = e.svc.AddMembers(ctx, as(bob, org), id, []uuid.UUID{carol})
	noErr(t, err)
	if n := len(e.bus.take()); n != 0 {
		t.Fatalf("re-adding an active member published %d events", n)
	}

	_, err = e.svc.AddMembers(ctx, as(bob, org), id, []uuid.UUID{uuid.Nil})
	wantKind(t, err, apperror.KindValidation)
	_, err = e.svc.AddMembers(ctx, as(bob, org), id, []uuid.UUID{outsider})
	wantKind(t, err, apperror.KindValidation)
	_, err = e.svc.AddMembers(ctx, as(owner, org), id, []uuid.UUID{guest})
	noErr(t, err)
	e.bus.take()
	_, err = e.svc.AddMembers(ctx, as(guest, org), id, []uuid.UUID{dan})
	wantKind(t, err, apperror.KindForbidden)
	_, err = e.svc.AddMembers(ctx, as(outsider, org), id, []uuid.UUID{dan})
	wantNotFound(t, err)

	// The owner removes carol; carol receives the removal event although she is no longer a member.
	noErr(t, e.svc.RemoveMember(ctx, as(owner, org), id, carol))
	evs = e.bus.take()
	if len(evs) != 1 || evs[0].typ != usecase.EventMemberRemoved || evs[0].payload["reason"] != "removed" {
		t.Fatalf("removal events = %v", evTypes(evs))
	}
	if !contains(evs[0].users, carol) {
		t.Fatal("removed member does not receive her own removal event")
	}
	after, err := e.svc.Members(ctx, as(owner, org), id)
	must(t, after, err)
	if contains(memberIDs(after), carol) {
		t.Fatal("removed member is still listed")
	}

	// A member cannot remove another member, and the owner cannot remove someone who is not in the group.
	err = e.svc.RemoveMember(ctx, as(bob, org), id, dan)
	wantKind(t, err, apperror.KindForbidden)
	err = e.svc.RemoveMember(ctx, as(owner, org), id, dan)
	wantKind(t, err, apperror.KindNotFound)

	// A removed member can be added again.
	back, err := e.svc.AddMembers(ctx, as(owner, org), id, []uuid.UUID{carol})
	must(t, back, err)
	if !contains(memberIDs(back), carol) {
		t.Fatal("re-added member is not listed")
	}
}

func TestRemoveAndAddMembersInDirectConversationIsRejected(t *testing.T) {
	e := newEnv(t)
	org := e.org()
	alice := e.user(org, "member")
	bob := e.user(org, "member")
	carol := e.user(org, "member")
	ctx := context.Background()

	dm, _, err := e.svc.OpenDirect(ctx, as(alice, org), bob)
	must(t, dm, err)
	err = e.svc.RemoveMember(ctx, as(alice, org), dm.Conversation.ID, bob)
	wantKind(t, err, apperror.KindConflict)
	_, err = e.svc.AddMembers(ctx, as(alice, org), dm.Conversation.ID, []uuid.UUID{carol})
	wantKind(t, err, apperror.KindConflict)
	err = e.svc.Leave(ctx, as(alice, org), dm.Conversation.ID)
	wantKind(t, err, apperror.KindConflict)
}

func TestChannelMembersAddedOnlyByOwner(t *testing.T) {
	e := newEnv(t)
	org := e.org()
	owner := e.user(org, "member")
	member := e.user(org, "member")
	carol := e.user(org, "member")
	ctx := context.Background()

	ch, err := e.svc.CreateChannel(ctx, as(owner, org), usecase.ChannelInput{Name: "canal", Visibility: "public"})
	must(t, ch, err)
	id := ch.Conversation.ID
	_, err = e.svc.Join(ctx, as(member, org), id)
	noErr(t, err)

	_, err = e.svc.AddMembers(ctx, as(member, org), id, []uuid.UUID{carol})
	wantKind(t, err, apperror.KindForbidden)

	added, err := e.svc.AddMembers(ctx, as(owner, org), id, []uuid.UUID{carol})
	must(t, added, err)
	if !contains(memberIDs(added), carol) {
		t.Fatal("owner could not add a member to the channel")
	}
}

func TestLeaveAndOwnerSuccession(t *testing.T) {
	e := newEnv(t)
	org := e.org()
	owner := e.user(org, "member")
	bob := e.user(org, "member")
	carol := e.user(org, "member")
	ctx := context.Background()

	g, err := e.svc.CreateGroup(ctx, as(owner, org), usecase.GroupInput{Name: "relevo", MemberIDs: []uuid.UUID{bob}})
	must(t, g, err)
	id := g.Conversation.ID
	// carol joins later than bob, so bob is the oldest remaining member.
	_, err = e.svc.AddMembers(ctx, as(owner, org), id, []uuid.UUID{carol})
	noErr(t, err)
	e.bus.take()

	// The owner leaves: the oldest remaining member (bob, added before carol) becomes owner.
	noErr(t, e.svc.Leave(ctx, as(owner, org), id))
	members, err := e.svc.Members(ctx, as(bob, org), id)
	must(t, members, err)
	if roleOf(members, bob) != domain.RoleOwner || roleOf(members, carol) != domain.RoleMember || len(members) != 2 {
		t.Fatalf("after owner left: members = %+v", members)
	}
	evs := e.bus.take()
	if len(evs) != 1 || evs[0].typ != usecase.EventMemberRemoved || evs[0].payload["reason"] != "left" {
		t.Fatalf("leave events = %v, want one member.removed with reason left", evTypes(evs))
	}
	if !contains(evs[0].users, owner) {
		t.Fatal("the user who left does not receive her own removal event")
	}

	// The former owner can no longer read the conversation.
	_, err = e.svc.Conversation(ctx, as(owner, org), id)
	wantNotFound(t, err)
	err = e.svc.Leave(ctx, as(owner, org), id)
	wantNotFound(t, err)
	err = e.svc.RemoveMember(ctx, as(owner, org), id, owner)
	wantNotFound(t, err)

	// A plain member leaves without any change of ownership.
	noErr(t, e.svc.RemoveMember(ctx, as(carol, org), id, carol))
	members, err = e.svc.Members(ctx, as(bob, org), id)
	must(t, members, err)
	if len(members) != 1 || roleOf(members, bob) != domain.RoleOwner {
		t.Fatalf("after member left: members = %+v", members)
	}
}

func TestOwnerLeavesWhileAnotherOwnerRemains(t *testing.T) {
	e := newEnv(t)
	org := e.org()
	owner := e.user(org, "member")
	bob := e.user(org, "member")
	ctx := context.Background()

	g, err := e.svc.CreateGroup(ctx, as(owner, org), usecase.GroupInput{Name: "dos duenos", MemberIDs: []uuid.UUID{bob}})
	must(t, g, err)
	id := g.Conversation.ID
	// A second owner: promoted directly in the table, the only way to reach this state in the product.
	e.exec(`UPDATE chat_conversation_members SET role = 'owner' WHERE conversation_id = $1 AND user_id = $2`, id, bob)

	noErr(t, e.svc.Leave(ctx, as(owner, org), id))
	members, err := e.svc.Members(ctx, as(bob, org), id)
	must(t, members, err)
	if roleOf(members, bob) != domain.RoleOwner || len(members) != 1 {
		t.Fatalf("after owner left: members = %+v, want bob still owner and alone", members)
	}
}

func TestLastOwnerLeavesEmptyGroup(t *testing.T) {
	e := newEnv(t)
	org := e.org()
	owner := e.user(org, "member")
	ctx := context.Background()

	g, err := e.svc.CreateGroup(ctx, as(owner, org), usecase.GroupInput{Name: "solo"})
	must(t, g, err)
	noErr(t, e.svc.Leave(ctx, as(owner, org), g.Conversation.ID))

	var active int
	if err := e.db.Get(&active, `SELECT COUNT(*) FROM chat_conversation_members WHERE conversation_id = $1 AND left_at IS NULL`,
		g.Conversation.ID); err != nil {
		t.Fatal(err)
	}
	if active != 0 {
		t.Fatalf("active members after the last owner left = %d, want 0", active)
	}
}

func TestJoinPublicChannel(t *testing.T) {
	e := newEnv(t)
	org := e.org()
	owner := e.user(org, "member")
	member := e.user(org, "member")
	guest := e.user(org, "guest")
	outsider := e.user(e.org(), "member")
	ctx := context.Background()

	pub, err := e.svc.CreateChannel(ctx, as(owner, org), usecase.ChannelInput{Name: "abierto", Visibility: "public"})
	must(t, pub, err)
	priv, err := e.svc.CreateChannel(ctx, as(owner, org), usecase.ChannelInput{Name: "cerrado", Visibility: "private"})
	must(t, priv, err)
	g, err := e.svc.CreateGroup(ctx, as(owner, org), usecase.GroupInput{Name: "grupo"})
	must(t, g, err)
	e.bus.take()

	joined, err := e.svc.Join(ctx, as(member, org), pub.Conversation.ID)
	must(t, joined, err)
	if joined.Membership.UserID != member || joined.Membership.Role != domain.RoleMember {
		t.Fatalf("joined membership = %+v", joined.Membership)
	}
	evs := e.bus.take()
	if len(evs) != 1 || evs[0].typ != usecase.EventMemberAdded {
		t.Fatalf("join events = %v, want one member.added", evTypes(evs))
	}

	// Joining twice is harmless and publishes nothing.
	again, err := e.svc.Join(ctx, as(member, org), pub.Conversation.ID)
	must(t, again, err)
	if n := len(e.bus.take()); n != 0 {
		t.Fatalf("second join published %d events", n)
	}

	_, err = e.svc.Join(ctx, as(guest, org), pub.Conversation.ID)
	wantKind(t, err, apperror.KindForbidden)
	_, err = e.svc.Join(ctx, as(member, org), priv.Conversation.ID)
	wantNotFound(t, err)
	_, err = e.svc.Join(ctx, as(member, org), g.Conversation.ID)
	wantNotFound(t, err)
	_, err = e.svc.Join(ctx, as(outsider, org), pub.Conversation.ID)
	wantNotFound(t, err)
}

func TestPublicChannelDirectory(t *testing.T) {
	e := newEnv(t)
	org := e.org()
	owner := e.user(org, "member")
	guest := e.user(org, "guest")
	outsider := e.user(e.org(), "member")
	ctx := context.Background()

	for _, n := range []string{"ventas", "ventas-norte", "soporte"} {
		_, err := e.svc.CreateChannel(ctx, as(owner, org), usecase.ChannelInput{Name: n, Visibility: "public"})
		noErr(t, err)
	}
	_, err := e.svc.CreateChannel(ctx, as(owner, org), usecase.ChannelInput{Name: "ventas-secretas", Visibility: "private"})
	noErr(t, err)
	archived, err := e.svc.CreateChannel(ctx, as(owner, org), usecase.ChannelInput{Name: "ventas-vieja", Visibility: "public"})
	must(t, archived, err)
	noErr(t, e.svc.Archive(ctx, as(owner, org), archived.Conversation.ID))

	all, err := e.svc.PublicChannels(ctx, as(guest, org), "", 0)
	must(t, all, err)
	if len(all) != 3 {
		t.Fatalf("directory = %d channels, want the 3 active public ones", len(all))
	}

	matched, err := e.svc.PublicChannels(ctx, as(guest, org), "ventas", 1)
	must(t, matched, err)
	if len(matched) != 1 {
		t.Fatalf("limited match = %d, want 1", len(matched))
	}
	matched, err = e.svc.PublicChannels(ctx, as(guest, org), "VENTAS", 100)
	must(t, matched, err)
	if len(matched) != 2 {
		t.Fatalf("case-insensitive match = %d, want 2", len(matched))
	}

	_, err = e.svc.PublicChannels(ctx, as(outsider, org), "", 10)
	wantKind(t, err, apperror.KindForbidden)
}

func TestUpdatePreferencesOfTheActor(t *testing.T) {
	e := newEnv(t)
	org := e.org()
	owner := e.user(org, "member")
	bob := e.user(org, "member")
	outsider := e.user(org, "member")
	ctx := context.Background()

	g, err := e.svc.CreateGroup(ctx, as(owner, org), usecase.GroupInput{Name: "avisos", MemberIDs: []uuid.UUID{bob}})
	must(t, g, err)
	id := g.Conversation.ID

	level := domain.NotifyMentions
	v, err := e.svc.UpdatePreferences(ctx, as(bob, org), id, usecase.Preferences{NotifyLevel: &level})
	must(t, v, err)
	if v.Membership.NotifyLevel != domain.NotifyMentions {
		t.Fatalf("notify level = %s, want mentions", v.Membership.NotifyLevel)
	}
	// The owner's own settings are not changed by bob's preference.
	ownerView, err := e.svc.Conversation(ctx, as(owner, org), id)
	must(t, ownerView, err)
	if ownerView.Membership.NotifyLevel != domain.NotifyAll {
		t.Fatalf("owner level = %s, want all", ownerView.Membership.NotifyLevel)
	}

	until := epoch.AddDate(10, 0, 0)
	v, err = e.svc.UpdatePreferences(ctx, as(bob, org), id, usecase.Preferences{MutedUntil: &until})
	must(t, v, err)
	if v.Membership.MutedUntil == nil || !v.Membership.MutedUntil.Equal(until) {
		t.Fatalf("muted until = %v, want %v", v.Membership.MutedUntil, until)
	}

	v, err = e.svc.UpdatePreferences(ctx, as(bob, org), id, usecase.Preferences{ClearMute: true})
	must(t, v, err)
	if v.Membership.MutedUntil != nil {
		t.Fatal("mute was not cleared")
	}

	bad := domain.NotifyLevel("siempre")
	_, err = e.svc.UpdatePreferences(ctx, as(bob, org), id, usecase.Preferences{NotifyLevel: &bad})
	wantKind(t, err, apperror.KindValidation)
	_, err = e.svc.UpdatePreferences(ctx, as(outsider, org), id, usecase.Preferences{NotifyLevel: &level})
	wantNotFound(t, err)
}

func TestListConversationsOfTheActor(t *testing.T) {
	e := newEnv(t)
	org := e.org()
	alice := e.user(org, "member")
	bob := e.user(org, "member")
	carol := e.user(org, "member")
	ctx := context.Background()

	var ids []uuid.UUID
	for _, n := range []string{"uno", "dos", "tres"} {
		g, err := e.svc.CreateGroup(ctx, as(alice, org), usecase.GroupInput{Name: n, MemberIDs: []uuid.UUID{bob}})
		must(t, g, err)
		ids = append(ids, g.Conversation.ID)
	}
	_, _, err := e.svc.OpenDirect(ctx, as(carol, org), alice)
	noErr(t, err)

	all, err := e.svc.ListConversations(ctx, as(alice, org), nil, nil, 0)
	must(t, all, err)
	if len(all) != 4 {
		t.Fatalf("alice sees %d conversations, want 4", len(all))
	}

	// Cursor paging by id: the second page starts after the first item.
	first, err := e.svc.ListConversations(ctx, as(alice, org), &org, nil, 2)
	must(t, first, err)
	if len(first) != 2 {
		t.Fatalf("first page = %d, want 2", len(first))
	}
	last := first[len(first)-1].Conversation.ID
	rest, err := e.svc.ListConversations(ctx, as(alice, org), &org, &last, 10)
	must(t, rest, err)
	if len(rest) != 2 {
		t.Fatalf("second page = %d, want 2", len(rest))
	}
	for _, r := range rest {
		if r.Conversation.ID == last || r.Conversation.ID.String() < last.String() {
			t.Fatal("cursor page repeats or precedes the cursor")
		}
	}

	// A conversation the actor left is no longer listed.
	noErr(t, e.svc.Leave(ctx, as(bob, org), ids[0]))
	bobList, err := e.svc.ListConversations(ctx, as(bob, org), &org, nil, 0)
	must(t, bobList, err)
	if len(bobList) != 2 {
		t.Fatalf("bob sees %d conversations after leaving one, want 2", len(bobList))
	}

	// The organization filter requires an active membership of that organization.
	outside := e.org()
	_, err = e.svc.ListConversations(ctx, as(alice, org), &outside, nil, 0)
	wantKind(t, err, apperror.KindForbidden)
}

func TestListConversationsSpansOrganizationsOfTheActor(t *testing.T) {
	e := newEnv(t)
	orgA := e.org()
	orgB := e.org()
	user := e.user(orgA, "member")
	e.exec(`INSERT INTO organization_members (organization_id, user_id, role) VALUES ($1, $2, 'member')`, orgB, user)
	peerA := e.user(orgA, "member")
	peerB := e.user(orgB, "member")
	ctx := context.Background()

	ga, err := e.svc.CreateGroup(ctx, as(user, orgA), usecase.GroupInput{Name: "a", MemberIDs: []uuid.UUID{peerA}})
	must(t, ga, err)
	gb, err := e.svc.CreateGroup(ctx, as(user, orgB), usecase.GroupInput{Name: "b", MemberIDs: []uuid.UUID{peerB}})
	must(t, gb, err)

	rows, err := e.svc.ListConversations(ctx, domain.Actor{UserID: user}, nil, nil, 0)
	must(t, rows, err)
	if len(rows) != 2 {
		t.Fatalf("cross-organization list = %d, want 2", len(rows))
	}

	// Another organization's members see none of these conversations.
	stranger := e.user(e.org(), "member")
	none, err := e.svc.ListConversations(ctx, domain.Actor{UserID: stranger}, nil, nil, 0)
	must(t, none, err)
	if len(none) != 0 {
		t.Fatalf("stranger sees %d conversations, want 0", len(none))
	}
}

func evTypes(evs []sent) []string {
	out := make([]string, 0, len(evs))
	for _, e := range evs {
		out = append(out, e.typ)
	}
	return out
}

func repeat(c rune, n int) string {
	b := make([]rune, n)
	for i := range b {
		b[i] = c
	}
	return string(b)
}
