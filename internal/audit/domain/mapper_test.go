package domain

import (
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestMapperRulesTable(t *testing.T) {
	t.Parallel()
	m := NewMapper(DefaultRules)
	when := time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC)
	org, project, actor, entity := uuid.New(), uuid.New(), uuid.New(), uuid.New()

	tests := []struct {
		name        string
		eventType   string
		payload     map[string]any
		wantSummary string
		wantEntity  string
	}{
		{"org created with actor", "org.created", map[string]any{"actor_name": "Ana", "name": "Acme"}, "Ana created the organization \"Acme\"", "organization"},
		{"org created without actor", "org.created", map[string]any{"name": "Acme"}, "A user created the organization \"Acme\"", "organization"},
		{"org updated", "org.updated", map[string]any{"actor_name": "Ana", "name": "Acme 2"}, "Ana updated the organization \"Acme 2\"", "organization"},
		{"org deleted", "org.deleted", map[string]any{"actor_name": "Ana"}, "Ana deleted the organization", "organization"},
		{"member added", "member.added", map[string]any{"actor_name": "Ana", "email": "luis@example.com"}, "Ana added luis@example.com to the organization", "member"},
		{"member removed", "member.removed", map[string]any{"actor_name": "Ana", "member_name": "Luis"}, "Ana removed Luis from the organization", "member"},
		{"member role changed", "member.role_changed", map[string]any{"actor_name": "Ana", "member_name": "Luis", "role": "admin"}, "Ana changed the role of Luis to admin", "member"},
		{"member role changed without role", "member.role_changed", map[string]any{"member_name": "Luis"}, "A user changed the role of Luis", "member"},
		{"invitation created", "invitation.created", map[string]any{"actor_name": "Ana", "email": "x@example.com"}, "Ana invited x@example.com to the organization", "invitation"},
		{"invitation accepted", "invitation.accepted", map[string]any{}, "A user accepted the invitation to the organization", "invitation"},
		{"project created", "project.created", map[string]any{"actor_name": "Ana", "name": "Web"}, "Ana created the project \"Web\"", "project"},
		{"project updated", "project.updated", map[string]any{"actor_name": "Ana", "name": "Web"}, "Ana updated the project \"Web\"", "project"},
		{"project archived", "project.archived", map[string]any{"actor_name": "Ana", "name": "Web"}, "Ana archived the project \"Web\"", "project"},
		{"project deleted", "project.deleted", map[string]any{"actor_name": "Ana", "name": "Web"}, "Ana deleted the project \"Web\"", "project"},
		{"project member added", "project.member_added", map[string]any{"actor_name": "Ana", "member_name": "Luis", "name": "Web"}, "Ana added Luis to the project \"Web\"", "project"},
		{"project role changed", "project.role_changed", map[string]any{"actor_name": "Ana", "member_name": "Luis", "role": "lead"}, "Ana changed the role of Luis in the project to lead", "project"},
		{"login", "auth.login", map[string]any{"actor_name": "Ana"}, "Ana signed in", "user"},
		{"login failed", "auth.login_failed", map[string]any{}, "A user failed to sign in", "user"},
		{"2fa enabled", "user.two_factor_enabled", map[string]any{"actor_name": "Ana"}, "Ana enabled two-step authentication", "user"},
		{"token created", "auth.token_created", map[string]any{"actor_name": "Ana"}, "Ana created an access token", "api_token"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			entry, ok := m.Map(SourceEvent{
				ID: 7, OrgID: &org, ProjectID: &project, ActorID: &actor, EntityID: &entity,
				Type: tt.eventType, Payload: tt.payload, CreatedAt: when,
			})
			if !ok {
				t.Fatalf("Map(%s) ok = false, want true", tt.eventType)
			}
			if entry.Action != tt.eventType {
				t.Errorf("Action = %q, want %q", entry.Action, tt.eventType)
			}
			if entry.Summary != tt.wantSummary {
				t.Errorf("Summary = %q, want %q", entry.Summary, tt.wantSummary)
			}
			if entry.EntityType != tt.wantEntity {
				t.Errorf("EntityType = %q, want %q", entry.EntityType, tt.wantEntity)
			}
			if entry.OrganizationID == nil || *entry.OrganizationID != org {
				t.Errorf("OrganizationID not carried over")
			}
			if entry.ProjectID == nil || *entry.ProjectID != project || entry.ActorID == nil || *entry.ActorID != actor {
				t.Errorf("project/actor not carried over")
			}
			if entry.EntityID == nil || *entry.EntityID != entity {
				t.Errorf("EntityID not carried over")
			}
			if entry.SourceEventID == nil || *entry.SourceEventID != 7 {
				t.Errorf("SourceEventID = %v, want 7", entry.SourceEventID)
			}
			if !entry.CreatedAt.Equal(when) {
				t.Errorf("CreatedAt = %v, want %v", entry.CreatedAt, when)
			}
		})
	}
}

func TestMapperBeforeAfterAndRequestContext(t *testing.T) {
	t.Parallel()
	m := NewMapper(DefaultRules)
	before := map[string]any{"name": "Old"}
	after := map[string]any{"name": "New"}

	entry, ok := m.Map(SourceEvent{
		ID: 1, Type: "org.updated", EntityType: "organization",
		Payload: map[string]any{
			"name":       "New",
			"before":     before,
			"after":      after,
			"ip":         "10.1.2.3",
			"user_agent": "Mozilla/5.0",
		},
	})
	if !ok {
		t.Fatal("expected mapping")
	}
	if !reflect.DeepEqual(entry.Before, before) || !reflect.DeepEqual(entry.After, after) {
		t.Errorf("before/after = %v / %v", entry.Before, entry.After)
	}
	if entry.IP != "10.1.2.0" {
		t.Errorf("IP = %q, want the anonymized 10.1.2.0", entry.IP)
	}
	if entry.UserAgent != "Mozilla/5.0" {
		t.Errorf("UserAgent = %q", entry.UserAgent)
	}
}

func TestMapperDropsInvalidIPAndNonObjectDiffs(t *testing.T) {
	t.Parallel()
	m := NewMapper(DefaultRules)
	entry, ok := m.Map(SourceEvent{
		ID: 2, Type: "auth.login",
		Payload: map[string]any{"ip": "not-an-ip", "before": "text", "after": []any{1}},
	})
	if !ok {
		t.Fatal("expected mapping")
	}
	if entry.IP != "" {
		t.Errorf("IP = %q, want empty for invalid address", entry.IP)
	}
	if entry.Before != nil || entry.After != nil {
		t.Errorf("non-object diffs must be nil, got %v / %v", entry.Before, entry.After)
	}
}

func TestMapperIgnoresUnknownEventTypes(t *testing.T) {
	t.Parallel()
	m := NewMapper(DefaultRules)
	for _, typ := range []string{"sprint.unknown", "", "org.CREATED", "board.column_resized"} {
		if _, ok := m.Map(SourceEvent{ID: 3, Type: typ}); ok {
			t.Errorf("Map(%q) ok = true, want false", typ)
		}
	}
}

func TestNewMapperCopiesRules(t *testing.T) {
	t.Parallel()
	rules := map[string]Rule{"custom.thing": {EntityType: "thing", Summary: func(a string, _ map[string]any) string { return a }}}
	m := NewMapper(rules)
	delete(rules, "custom.thing")
	if _, ok := m.Map(SourceEvent{Type: "custom.thing"}); !ok {
		t.Fatal("mapper must keep its own copy of the rules")
	}
}

func TestAnonymizeIP(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"10.1.2.3":              "10.1.2.0",
		"2001:db8:abcd:1234::1": "2001:db8:abcd::",
		"::ffff:192.168.7.9":    "192.168.7.0",
		"nope":                  "",
		"":                      "",
	} {
		if got := AnonymizeIP(in); got != want {
			t.Errorf("AnonymizeIP(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestMapperKeepsRequestIDAndMapsNewEvents(t *testing.T) {
	t.Parallel()
	m := NewMapper(DefaultRules)
	entry, ok := m.Map(SourceEvent{ID: 9, Type: "issue.created", Payload: map[string]any{"actor_name": "Ana", "key": "WEB-1", "request_id": "req-7"}})
	if !ok || entry.Summary != "Ana created the issue WEB-1" || entry.RequestID != "req-7" || entry.EntityType != "issue" {
		t.Fatalf("entry = %+v ok=%v", entry, ok)
	}
	for _, typ := range []string{"auth.password_reset", "auth.password_reset_requested", "auth.email_verified", "auth.account_locked", "auth.login_failed", "user.two_factor_enabled", "legal.consent_recorded", "version.released", "comment.created"} {
		if _, ok := m.Map(SourceEvent{ID: 1, Type: typ}); !ok {
			t.Errorf("%s must be audited", typ)
		}
	}
}
