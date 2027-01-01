package sse

import (
	"testing"

	"github.com/google/uuid"
)

func orgSignal(orgID uuid.UUID, id string) Signal {
	return Signal{OrgID: orgID, Kind: KindOrgChange, ID: id}
}

func TestOrgSubscriptionReceivesOnlyItsOrganization(t *testing.T) {
	hub := NewHub(Options{})
	user := uuid.New()
	orgA, orgB := uuid.New(), uuid.New()
	subA := hub.SubscribeOrg(user, orgA, uuid.New())
	defer subA.Close()

	if n := hub.Publish(orgSignal(orgB, `{"type":"issue.created"}`)); n != 0 {
		t.Fatalf("other organization delivered %d", n)
	}
	if n := hub.Publish(orgSignal(orgA, `{"type":"issue.updated"}`)); n != 1 {
		t.Fatalf("own organization delivered %d", n)
	}
	if got := recv(t, subA); got.Kind != KindOrgChange || got.OrgID != orgA {
		t.Fatalf("unexpected signal %+v", got)
	}
}

func TestOrgSignalsDoNotReachUserStreamsAndUserSignalsDoNotReachOrgStreams(t *testing.T) {
	hub := NewHub(Options{})
	user := uuid.New()
	org := uuid.New()
	userSub := hub.Subscribe(user, uuid.New())
	defer userSub.Close()
	orgSub := hub.SubscribeOrg(user, org, uuid.New())
	defer orgSub.Close()

	// A change signal addressed to the user id must not be treated as a user signal.
	if n := hub.Publish(Signal{UserID: user, Kind: KindOrgChange, ID: "{}"}); n != 0 {
		t.Fatalf("org change with a user id delivered %d (must route by org id)", n)
	}
	if n := hub.Publish(Signal{UserID: user, Kind: KindNotification, ID: uuid.NewString()}); n != 1 {
		t.Fatalf("user signal delivered %d, want only the user stream", n)
	}
	if len(orgSub.C) != 0 {
		t.Fatal("org stream received a user signal")
	}
	if len(userSub.C) != 1 {
		t.Fatal("user stream did not receive its signal")
	}
}

func TestOrgLimitCountsAllOrganizationsOfTheUser(t *testing.T) {
	hub := NewHub(Options{MaxOrgPerUser: 2})
	user := uuid.New()
	first := hub.SubscribeOrg(user, uuid.New(), uuid.New())
	second := hub.SubscribeOrg(user, uuid.New(), uuid.New())
	third := hub.SubscribeOrg(user, uuid.New(), uuid.New())
	defer third.Close()

	if got := hub.CountOrg(user); got != 2 {
		t.Fatalf("CountOrg = %d, want 2", got)
	}
	if first.Reason() != ReasonReplaced {
		t.Fatalf("oldest reason = %q, want %q", first.Reason(), ReasonReplaced)
	}
	if second.Reason() != "" {
		t.Fatalf("second subscription ended early with %q", second.Reason())
	}
}

func TestOrgLimitIsSeparateFromUserLimit(t *testing.T) {
	hub := NewHub(Options{MaxPerUser: 1, MaxOrgPerUser: 1})
	user := uuid.New()
	userSub := hub.Subscribe(user, uuid.New())
	defer userSub.Close()
	orgSub := hub.SubscribeOrg(user, uuid.New(), uuid.New())
	defer orgSub.Close()

	if userSub.Reason() != "" || orgSub.Reason() != "" {
		t.Fatal("a user stream and an organization stream must not replace each other")
	}
}

func TestOrgSlowSubscriberIsDroppedWithoutBlockingPublisher(t *testing.T) {
	hub := NewHub(Options{Buffer: 2})
	user := uuid.New()
	org := uuid.New()
	sub := hub.SubscribeOrg(user, org, uuid.New())

	for i := 0; i < 3; i++ {
		hub.Publish(orgSignal(org, "{}"))
	}
	<-sub.Done()
	if sub.Reason() != ReasonDropped {
		t.Fatalf("reason = %q, want %q", sub.Reason(), ReasonDropped)
	}
	if hub.CountOrg(user) != 0 {
		t.Fatal("dropped subscription is still registered")
	}
	if n := hub.Publish(orgSignal(org, "{}")); n != 0 {
		t.Fatalf("publish after drop delivered %d", n)
	}
}

func TestOrgCloseRemovesFromBothIndexes(t *testing.T) {
	hub := NewHub(Options{})
	user := uuid.New()
	org := uuid.New()
	sub := hub.SubscribeOrg(user, org, uuid.New())
	sub.Close()

	if sub.Reason() != ReasonClosed {
		t.Fatalf("reason = %q, want %q", sub.Reason(), ReasonClosed)
	}
	if hub.CountOrg(user) != 0 {
		t.Fatal("closed subscription still counted")
	}
	if n := hub.Publish(orgSignal(org, "{}")); n != 0 {
		t.Fatalf("closed subscription still receives, delivered %d", n)
	}
}

func TestOrgCloseHubEndsOrgSubscriptionsAndRefusesNew(t *testing.T) {
	hub := NewHub(Options{})
	sub := hub.SubscribeOrg(uuid.New(), uuid.New(), uuid.New())
	hub.Close()

	<-sub.Done()
	if sub.Reason() != ReasonShutdown {
		t.Fatalf("reason = %q, want %q", sub.Reason(), ReasonShutdown)
	}
	late := hub.SubscribeOrg(uuid.New(), uuid.New(), uuid.New())
	<-late.Done()
	if late.Reason() != ReasonShutdown {
		t.Fatalf("late reason = %q, want %q", late.Reason(), ReasonShutdown)
	}
}

func TestOrgEncodeDecodeRoutesByOrganization(t *testing.T) {
	org := uuid.New()
	payload := `{"type":"issue.created","project_id":"` + uuid.NewString() + `"}`
	sig, ok := decode(encode(Signal{OrgID: org, Kind: KindOrgChange, ID: payload}))
	if !ok || sig.Kind != KindOrgChange || sig.OrgID != org || sig.UserID != uuid.Nil || sig.ID != payload {
		t.Fatalf("round trip: %+v %v", sig, ok)
	}
}
