package domain

import (
	"testing"
	"time"

	"github.com/google/uuid"
	apperror "github.com/jhonsferg/corelog/platform/apperror"
)

var (
	alice = uuid.MustParse("00000000-0000-4000-8000-00000000000a")
	bob   = uuid.MustParse("00000000-0000-4000-8000-00000000000b")
	carol = uuid.MustParse("00000000-0000-4000-8000-00000000000c")
)

func activeMember(role Role) *Membership {
	return &Membership{UserID: alice, Role: role, JoinedAt: time.Unix(10, 0)}
}

// wantKind fails when err does not have the wanted kind. An empty want means err must be nil.
func wantKind(t *testing.T, name string, err error, want apperror.Kind) {
	t.Helper()
	if want == "" {
		if err != nil {
			t.Fatalf("%s: unexpected error %v", name, err)
		}
		return
	}
	if err == nil {
		t.Fatalf("%s: want %s, got nil", name, want)
	}
	if got := apperror.KindOf(err); got != want {
		t.Fatalf("%s: want kind %s, got %s (%v)", name, want, got, err)
	}
}

// TestNonMemberNeverReads is the core of the isolation rule: a user outside the conversation gets not_found from every
// read or write gate, whatever the organization role, organization owners and admins included.
func TestNonMemberNeverReads(t *testing.T) {
	for _, org := range []OrgRole{OrgOwner, OrgAdmin, OrgMember, OrgGuest} {
		actor := Actor{UserID: carol, Org: org}
		for _, kind := range []Kind{KindDM, KindGroup, KindChannel} {
			c := Conversation{Kind: kind, Visibility: VisibilityPrivate}
			name := string(org) + "/" + string(kind)
			wantKind(t, "post "+name, CanPost(c, nil), apperror.KindNotFound)
			wantKind(t, "react "+name, CanReact(c, nil), apperror.KindNotFound)
			wantKind(t, "markread "+name, CanMarkRead(nil), apperror.KindNotFound)
			wantKind(t, "add "+name, CanAddMembers(c, nil, actor), apperror.KindNotFound)
			wantKind(t, "leave "+name, CanLeave(c, nil), apperror.KindNotFound)
			wantKind(t, "edit "+name, CanEditMessage(Message{AuthorID: carol}, actor, nil), apperror.KindNotFound)
			wantKind(t, "delete "+name, CanDeleteMessage(c, Message{AuthorID: alice}, actor, nil), apperror.KindNotFound)
			wantKind(t, "remove "+name, CanRemoveMember(c, nil, bob, actor), apperror.KindNotFound)
		}
	}
}

func TestOrgAdminCannotReadButCanArchive(t *testing.T) {
	admin := Actor{UserID: carol, Org: OrgAdmin}
	ch := Conversation{Kind: KindChannel, Visibility: VisibilityPrivate}
	wantKind(t, "admin archives private channel", CanArchive(ch, nil, admin), "")
	wantKind(t, "archive DM is never allowed", CanArchive(Conversation{Kind: KindDM}, nil, admin), apperror.KindConflict)
	wantKind(t, "archive group is never allowed", CanArchive(Conversation{Kind: KindGroup}, nil, admin), apperror.KindConflict)
	member := Actor{UserID: carol, Org: OrgMember}
	wantKind(t, "member cannot archive private channel it is not in", CanArchive(ch, nil, member), apperror.KindNotFound)
}

func TestSendAndArchive(t *testing.T) {
	m := activeMember(RoleMember)
	open := Conversation{Kind: KindGroup}
	wantKind(t, "member posts", CanPost(open, m), "")
	archived := time.Now()
	open.ArchivedAt = &archived
	wantKind(t, "archived refuses", CanPost(open, m), apperror.KindConflict)
	left := *m
	now := time.Now()
	left.LeftAt = &now
	wantKind(t, "left member not_found", CanPost(Conversation{Kind: KindGroup}, &left), apperror.KindNotFound)
}

func TestEditOnlyAuthor(t *testing.T) {
	actor := Actor{UserID: alice, Org: OrgMember}
	m := activeMember(RoleOwner)
	wantKind(t, "author edits", CanEditMessage(Message{AuthorID: alice, Kind: MessageUser}, actor, m), "")
	wantKind(t, "owner cannot edit others", CanEditMessage(Message{AuthorID: bob, Kind: MessageUser}, actor, m), apperror.KindForbidden)
	deleted := time.Now()
	wantKind(t, "deleted not editable", CanEditMessage(Message{AuthorID: alice, Kind: MessageUser, DeletedAt: &deleted}, actor, m), apperror.KindConflict)
	wantKind(t, "system message not editable", CanEditMessage(Message{AuthorID: alice, Kind: MessageSystem}, actor, m), apperror.KindForbidden)
}

func TestDeleteModeration(t *testing.T) {
	owner := activeMember(RoleOwner)
	member := activeMember(RoleMember)
	actor := Actor{UserID: alice, Org: OrgMember}
	foreign := Message{AuthorID: bob, Kind: MessageUser}
	channel := Conversation{Kind: KindChannel}
	group := Conversation{Kind: KindGroup}
	dm := Conversation{Kind: KindDM}

	wantKind(t, "owner moderates channel", CanDeleteMessage(channel, foreign, actor, owner), "")
	wantKind(t, "owner moderates group", CanDeleteMessage(group, foreign, actor, owner), "")
	wantKind(t, "owner cannot moderate DM", CanDeleteMessage(dm, foreign, actor, owner), apperror.KindForbidden)
	wantKind(t, "member cannot delete others", CanDeleteMessage(channel, foreign, actor, member), apperror.KindForbidden)
	own := Message{AuthorID: alice, Kind: MessageUser}
	wantKind(t, "author deletes own in DM", CanDeleteMessage(dm, own, actor, member), "")
	gone := time.Now()
	wantKind(t, "already deleted", CanDeleteMessage(channel, Message{AuthorID: alice, DeletedAt: &gone}, actor, owner), apperror.KindConflict)
}

func TestGuestsCreateAndJoinNothing(t *testing.T) {
	guest := Actor{UserID: alice, Org: OrgGuest}
	wantKind(t, "guest creates DM", CanCreate(KindDM, guest), apperror.KindForbidden)
	wantKind(t, "member creates channel", CanCreate(KindChannel, Actor{Org: OrgMember}), "")
	public := Conversation{Kind: KindChannel, Visibility: VisibilityPublic}
	wantKind(t, "guest joins public", CanJoinPublic(public, guest), apperror.KindForbidden)
	wantKind(t, "member joins public", CanJoinPublic(public, Actor{Org: OrgMember}), "")
	private := Conversation{Kind: KindChannel, Visibility: VisibilityPrivate}
	wantKind(t, "private cannot be joined directly", CanJoinPublic(private, Actor{Org: OrgMember}), apperror.KindNotFound)
	wantKind(t, "guest adds members", CanAddMembers(Conversation{Kind: KindGroup}, activeMember(RoleMember), guest), apperror.KindForbidden)
}

func TestMembershipRules(t *testing.T) {
	member := activeMember(RoleMember)
	owner := activeMember(RoleOwner)
	actor := Actor{UserID: alice, Org: OrgMember}
	wantKind(t, "group member adds", CanAddMembers(Conversation{Kind: KindGroup}, member, actor), "")
	wantKind(t, "channel member cannot add", CanAddMembers(Conversation{Kind: KindChannel}, member, actor), apperror.KindForbidden)
	wantKind(t, "channel owner adds", CanAddMembers(Conversation{Kind: KindChannel}, owner, actor), "")
	wantKind(t, "DM is fixed", CanAddMembers(Conversation{Kind: KindDM}, member, actor), apperror.KindConflict)
	wantKind(t, "member removes other", CanRemoveMember(Conversation{Kind: KindGroup}, member, bob, actor), apperror.KindForbidden)
	wantKind(t, "member leaves itself", CanRemoveMember(Conversation{Kind: KindGroup}, member, alice, actor), "")
	wantKind(t, "owner removes other", CanRemoveMember(Conversation{Kind: KindGroup}, owner, bob, actor), "")
	wantKind(t, "DM leave refused", CanLeave(Conversation{Kind: KindDM}, member), apperror.KindConflict)
	wantKind(t, "member cannot rename channel", CanRename(Conversation{Kind: KindChannel}, member), apperror.KindForbidden)
	wantKind(t, "owner renames channel", CanRename(Conversation{Kind: KindChannel}, owner), "")
	wantKind(t, "special mention refused in DM", CanSpecialMention(Conversation{Kind: KindDM}, member, SpecialChannel), apperror.KindValidation)
}

func TestSuccessorOnLeave(t *testing.T) {
	t0 := time.Unix(100, 0)
	members := []Membership{
		{UserID: alice, Role: RoleOwner, JoinedAt: t0},
		{UserID: bob, Role: RoleMember, JoinedAt: t0.Add(time.Minute)},
		{UserID: carol, Role: RoleMember, JoinedAt: t0.Add(2 * time.Minute)},
	}
	got := SuccessorOnLeave(members, alice)
	if got == nil || *got != bob {
		t.Fatalf("oldest remaining member must succeed the owner, got %v", got)
	}
	members[1].Role = RoleOwner
	if SuccessorOnLeave(members, alice) != nil {
		t.Fatal("another owner exists: no successor needed")
	}
}

func TestDMKeyIsOrderIndependent(t *testing.T) {
	ab, err := DMKey(alice, bob)
	if err != nil {
		t.Fatal(err)
	}
	ba, _ := DMKey(bob, alice)
	if ab != ba {
		t.Fatalf("keys differ: %s vs %s", ab, ba)
	}
	if _, err := DMKey(alice, alice); apperror.KindOf(err) != apperror.KindValidation {
		t.Fatalf("self DM must be refused, got %v", err)
	}
}

func TestBodyAndNameValidation(t *testing.T) {
	if _, err := NormalizeBody("   "); apperror.KindOf(err) != apperror.KindValidation {
		t.Fatal("blank body refused")
	}
	long := make([]rune, MaxBodyRunes+1)
	for i := range long {
		long[i] = 'a'
	}
	if _, err := NormalizeBody(string(long)); apperror.KindOf(err) != apperror.KindValidation {
		t.Fatal("body over limit refused")
	}
	if b, err := NormalizeBody("  hola\nmundo  "); err != nil || b != "hola\nmundo" {
		t.Fatalf("multiline body trimmed, got %q %v", b, err)
	}
	if _, err := NormalizeBody("hola\x00"); err == nil {
		t.Fatal("control character refused")
	}
	if _, err := NormalizeChannelName(" "); err == nil {
		t.Fatal("channel name required")
	}
	if _, err := NormalizeChannelName("ventas\nx"); err == nil {
		t.Fatal("channel name without line break")
	}
	if err := ValidateIdempotencyKey("abc-123"); err != nil {
		t.Fatal(err)
	}
	if err := ValidateIdempotencyKey("con espacio"); err == nil {
		t.Fatal("key with space refused")
	}
	if _, err := MentionRules(KindChannel, []uuid.UUID{alice, alice, bob}, SpecialHere); err != nil {
		t.Fatal(err)
	}
	if _, err := MentionRules(KindDM, nil, SpecialHere); err == nil {
		t.Fatal("special mention refused in DM")
	}
}
