package domain_test

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	apperror "github.com/jhonsferg/corelog/platform/apperror"

	"github.com/jhonsferg/corelog/modules/meeting/domain"
)

func TestSlugShapeAndAlphabet(t *testing.T) {
	// 256 bytes of every value: masking with 31 must cover the 32 symbols exactly.
	raw := make([]byte, 256)
	for i := range raw {
		raw[i] = byte(i)
	}
	slug, err := domain.NewSlug(bytes.NewReader(raw[:12]))
	if err != nil {
		t.Fatalf("slug: %v", err)
	}
	if len(slug) != domain.SlugLength || !domain.ValidSlug(slug) {
		t.Fatalf("slug %q is not valid", slug)
	}
	if !domain.ValidSlug("abcdefgh2345") || domain.ValidSlug("ABCDEFGH2345") || domain.ValidSlug("abcdefgh0189") {
		t.Fatal("ValidSlug must accept base32 lower case only")
	}
	if domain.ValidSlug("abc") {
		t.Fatal("short slug accepted")
	}
}

func TestSlugFailsOnShortRandomSource(t *testing.T) {
	if _, err := domain.NewSlug(bytes.NewReader([]byte{1, 2})); err == nil {
		t.Fatal("slug must fail when the random source is short")
	}
}

func TestNeedsLobbyPerPolicyAndRole(t *testing.T) {
	cases := []struct {
		policy domain.LobbyPolicy
		role   domain.Role
		want   bool
	}{
		{domain.LobbyOpen, domain.RoleGuest, false},
		{domain.LobbyOrgSkips, domain.RoleMember, false},
		{domain.LobbyOrgSkips, domain.RoleGuest, true},
		{domain.LobbyEveryoneWaits, domain.RoleMember, true},
		{domain.LobbyEveryoneWaits, domain.RoleGuest, true},
		{domain.LobbyEveryoneWaits, domain.RoleHost, false},
		{domain.LobbyEveryoneWaits, domain.RoleCohost, false},
	}
	for _, c := range cases {
		if got := domain.NeedsLobby(c.policy, c.role); got != c.want {
			t.Errorf("NeedsLobby(%s, %s) = %t, want %t", c.policy, c.role, got, c.want)
		}
	}
}

func TestMediaGrantsPerRole(t *testing.T) {
	all := []domain.TrackSource{domain.SourceCamera, domain.SourceMicrophone, domain.SourceScreenShare,
		domain.SourceScreenShareAudio}
	for _, role := range []domain.Role{domain.RoleHost, domain.RoleCohost, domain.RoleMember} {
		g := domain.GrantsFor(role)
		if !g.CanPublish || !g.CanSubscribe || !g.CanPublishData {
			t.Errorf("%s must publish, subscribe and use data: %+v", role, g)
		}
		if !reflect.DeepEqual(g.Sources, all) {
			t.Errorf("%s sources = %v", role, g.Sources)
		}
	}
	guest := domain.GrantsFor(domain.RoleGuest)
	if guest.CanPublishData {
		t.Error("guest must not publish data")
	}
	if !reflect.DeepEqual(guest.Sources, []domain.TrackSource{domain.SourceCamera, domain.SourceMicrophone}) {
		t.Errorf("guest sources = %v", guest.Sources)
	}
	if !guest.CanPublish || !guest.CanSubscribe {
		t.Error("guest must publish camera and microphone and subscribe")
	}
	if g := domain.GrantsFor(domain.Role("otro")); g.CanPublish || g.CanSubscribe || len(g.Sources) != 0 {
		t.Errorf("unknown role must get no grant, got %+v", g)
	}
}

func TestRoleRules(t *testing.T) {
	if !domain.RoleHost.CanModerate() || !domain.RoleCohost.CanModerate() || domain.RoleMember.CanModerate() {
		t.Error("only host and cohost moderate")
	}
	if !domain.RoleHost.CanEnd() || domain.RoleCohost.CanEnd() {
		t.Error("only host ends the meeting")
	}
	if domain.AssignableByHost(domain.RoleHost) || !domain.AssignableByHost(domain.RoleGuest) {
		t.Error("host is never assigned")
	}
	owner := uuid.New()
	if domain.ResolveRole(true, domain.RoleGuest, true) != domain.RoleHost {
		t.Error("owner is host")
	}
	if domain.ResolveRole(false, domain.RoleCohost, true) != domain.RoleCohost {
		t.Error("invitation role applies")
	}
	if domain.ResolveRole(false, "", false) != domain.RoleMember {
		t.Error("default role is member")
	}
	_ = owner
}

func TestCheckEntryOrderAndWindows(t *testing.T) {
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	ended := now.Add(-time.Minute)
	r := &domain.Room{Kind: domain.KindPersistent, EndedAt: &ended}
	if err := r.CheckEntry(now, domain.RoleHost); err != domain.ErrEnded {
		t.Fatalf("ended room: %v", err)
	}
	past := now.Add(-time.Second)
	r = &domain.Room{Kind: domain.KindInstant, ExpiresAt: &past}
	if err := r.CheckEntry(now, domain.RoleHost); err != domain.ErrExpired {
		t.Fatalf("expired room: %v", err)
	}
	start := now.Add(20 * time.Minute)
	r = &domain.Room{Kind: domain.KindScheduled, StartsAt: &start}
	if err := r.CheckEntry(now, domain.RoleHost); err != domain.ErrNotStarted {
		t.Fatalf("scheduled too early: %v", err)
	}
	r = &domain.Room{Kind: domain.KindPersistent, Locked: true}
	if err := r.CheckEntry(now, domain.RoleMember); err != domain.ErrLocked {
		t.Fatalf("locked for member: %v", err)
	}
	if err := r.CheckEntry(now, domain.RoleCohost); err != nil {
		t.Fatalf("locked for cohost must pass: %v", err)
	}
}

func TestPasscodeLockoutCountsAndResets(t *testing.T) {
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	r := &domain.Room{}
	for i := 0; i < domain.MaxPasscodeFailures-1; i++ {
		r.RecordPasscodeFailure(now)
	}
	if r.PasscodeBlocked(now) {
		t.Fatal("blocked before the limit")
	}
	r.RecordPasscodeFailure(now)
	if !r.PasscodeBlocked(now) {
		t.Fatal("must block at the limit")
	}
	if r.PasscodeBlocked(now.Add(domain.PasscodeLockDuration)) {
		t.Fatal("block must end after the lock duration")
	}
	r.ResetPasscodeFailures()
	if r.PasscodeBlocked(now) || r.PasscodeFailures != 0 {
		t.Fatal("reset must clear the counter")
	}
}

func TestPasscodeHashAndShape(t *testing.T) {
	hash, err := domain.HashPasscode("clave-2026")
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	if strings.Contains(hash, "clave-2026") {
		t.Fatal("hash must not contain the passcode")
	}
	if !domain.MatchPasscode(hash, "clave-2026") || domain.MatchPasscode(hash, "otra") {
		t.Fatal("match is wrong")
	}
	for _, bad := range []string{"abc", " cuatro", strings.Repeat("x", 33)} {
		if err := domain.ValidPasscode(bad); err == nil {
			t.Errorf("ValidPasscode(%q) accepted", bad)
		}
	}
	if err := domain.ValidPasscode("1234"); err != nil {
		t.Fatalf("4 characters must be valid: %v", err)
	}
}

func TestTicketHashingIsStable(t *testing.T) {
	ticket, err := domain.NewTicket(bytes.NewReader(make([]byte, 32)))
	if err != nil || len(ticket) != 43 {
		t.Fatalf("ticket = %q, %v", ticket, err)
	}
	if domain.HashTicket(ticket) == ticket {
		t.Fatal("ticket hash must differ from the ticket and be stable")
	}
}

func TestLobbyStateMachine(t *testing.T) {
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	decider := uuid.New()

	t.Run("admit then consume once", func(t *testing.T) {
		req := domain.NewLobbyRequest(uuid.New(), nil, "Ana", "h", now)
		if err := req.Admit(decider, now.Add(time.Minute)); err != nil {
			t.Fatalf("admit: %v", err)
		}
		if err := req.Consume(now.Add(2 * time.Minute)); err != nil {
			t.Fatalf("consume: %v", err)
		}
		if err := req.Consume(now.Add(2 * time.Minute)); err == nil {
			t.Fatal("second consume must fail")
		}
	})

	t.Run("deny blocks consumption", func(t *testing.T) {
		req := domain.NewLobbyRequest(uuid.New(), nil, "Ana", "h", now)
		if err := req.Deny(decider, now); err != nil {
			t.Fatalf("deny: %v", err)
		}
		if err := req.Consume(now); apperror.CodeOf(err) != "meeting.lobby_denied" {
			t.Fatalf("consume after deny = %v", err)
		}
		if err := req.Admit(decider, now); apperror.CodeOf(err) != "meeting.lobby_state" {
			t.Fatalf("admit after deny = %v", err)
		}
	})

	t.Run("pending expires after the ttl", func(t *testing.T) {
		req := domain.NewLobbyRequest(uuid.New(), nil, "Ana", "h", now)
		if got := req.EffectiveStatus(now.Add(domain.LobbyTTL - time.Second)); got != domain.LobbyPending {
			t.Fatalf("before ttl: %s", got)
		}
		if got := req.EffectiveStatus(now.Add(domain.LobbyTTL)); got != domain.LobbyExpired {
			t.Fatalf("at ttl: %s", got)
		}
		if err := req.Admit(decider, now.Add(domain.LobbyTTL)); apperror.CodeOf(err) != "meeting.lobby_expired" {
			t.Fatalf("admit after ttl = %v", err)
		}
	})

	t.Run("admitted ticket expires after the admit window", func(t *testing.T) {
		req := domain.NewLobbyRequest(uuid.New(), nil, "Ana", "h", now)
		if err := req.Admit(decider, now); err != nil {
			t.Fatal(err)
		}
		if err := req.Consume(now.Add(domain.AdmitWindow + time.Second)); apperror.CodeOf(err) != "meeting.lobby_expired" {
			t.Fatalf("consume after window = %v", err)
		}
	})

	t.Run("cancel only while pending", func(t *testing.T) {
		req := domain.NewLobbyRequest(uuid.New(), nil, "Ana", "h", now)
		if err := req.Cancel(now); err != nil || req.Status != domain.LobbyCancelled {
			t.Fatalf("cancel: %v, %s", err, req.Status)
		}
		if err := req.Cancel(now); apperror.CodeOf(err) != "meeting.lobby_state" {
			t.Fatalf("cancel twice = %v", err)
		}
	})
}

func TestStatusPrecedence(t *testing.T) {
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	ended := now
	past := now.Add(-time.Hour)
	r := &domain.Room{EndedAt: &ended, ExpiresAt: &past, Locked: true}
	if r.StatusAt(now) != domain.StatusEnded {
		t.Fatal("ended wins")
	}
	r.EndedAt = nil
	if r.StatusAt(now) != domain.StatusExpired {
		t.Fatal("expired wins over locked")
	}
	r.ExpiresAt = nil
	if r.StatusAt(now) != domain.StatusLocked {
		t.Fatal("locked status")
	}
}
