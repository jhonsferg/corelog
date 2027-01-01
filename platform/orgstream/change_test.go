package orgstream

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/platform/events"
	"github.com/jhonsferg/corelog/platform/sse"
)

// recordingSender keeps the signals the consumer publishes.
type recordingSender struct{ sigs []sse.Signal }

func (r *recordingSender) Publish(_ context.Context, sig sse.Signal) { r.sigs = append(r.sigs, sig) }

func issueEvent(org, project uuid.UUID, typ string) events.Event {
	actor, entity := uuid.New(), uuid.New()
	return events.Event{
		OrgID:      &org,
		ProjectID:  &project,
		ActorID:    &actor,
		EntityID:   &entity,
		Type:       typ,
		EntityType: "issue",
		Payload:    map[string]any{"changes": []any{map[string]any{"field": "summary", "from": "secret", "to": "secret 2"}}},
		CreatedAt:  time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC),
	}
}

func TestChangeFromEventKeepsIdentifiersOnly(t *testing.T) {
	org, project := uuid.New(), uuid.New()
	ch, ok := ChangeFromEvent(issueEvent(org, project, "issue.updated"))
	if !ok {
		t.Fatal("an allowed issue event must produce a change")
	}
	if ch.Type != "issue.updated" || ch.ProjectID == nil || *ch.ProjectID != project || ch.EntityType != "issue" {
		t.Fatalf("unexpected change %+v", ch)
	}
	body, err := json.Marshal(ch)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(body), "secret") || strings.Contains(string(body), "changes") {
		t.Fatalf("change carries content: %s", body)
	}
}

func TestChangeFromEventRejectsWhatMustNotLeave(t *testing.T) {
	org, project := uuid.New(), uuid.New()
	cases := map[string]events.Event{
		"no organization":           func() events.Event { e := issueEvent(org, project, "issue.created"); e.OrgID = nil; return e }(),
		"type not allowed: comment": issueEvent(org, project, "comment.created"),
		"type not allowed: worklog": issueEvent(org, project, "issue.worklogged"),
		"no project and no board":   {OrgID: &org, Type: "kanban.board_changed", EntityType: "board"},
	}
	for name, e := range cases {
		if _, ok := ChangeFromEvent(e); ok {
			t.Errorf("%s: must not produce a change", name)
		}
	}
}

func TestChangeFromEventReadsTheBoardOfAKanbanEvent(t *testing.T) {
	org, board := uuid.New(), uuid.New()
	e := events.Event{OrgID: &org, Type: "kanban.board_changed", EntityType: "board", Payload: map[string]any{BoardPayloadKey: board.String()}}
	ch, ok := ChangeFromEvent(e)
	if !ok || ch.BoardID == nil || *ch.BoardID != board || ch.ProjectID != nil {
		t.Fatalf("kanban change = %+v, %v", ch, ok)
	}

	e.Payload = map[string]any{BoardPayloadKey: "not-a-uuid"}
	if _, ok := ChangeFromEvent(e); ok {
		t.Fatal("a board event without a valid board id must not produce a change")
	}
}

func TestConsumerRoutesSignalsToTheOrganization(t *testing.T) {
	org, project := uuid.New(), uuid.New()
	sender := &recordingSender{}
	c := NewConsumer(sender)
	if c.Name() != ConsumerName {
		t.Fatalf("name = %q", c.Name())
	}

	if err := c.Handle(context.Background(), issueEvent(org, project, "issue.created")); err != nil {
		t.Fatal(err)
	}
	if err := c.Handle(context.Background(), issueEvent(org, project, "comment.created")); err != nil {
		t.Fatal(err)
	}
	if len(sender.sigs) != 1 {
		t.Fatalf("published %d signals, want 1 (comment must be skipped)", len(sender.sigs))
	}
	sig := sender.sigs[0]
	if sig.Kind != sse.KindOrgChange || sig.OrgID != org || sig.UserID != uuid.Nil {
		t.Fatalf("signal routing = %+v", sig)
	}
	var ch Change
	if err := json.Unmarshal([]byte(sig.ID), &ch); err != nil || ch.ProjectID == nil || *ch.ProjectID != project {
		t.Fatalf("signal data = %q (%v)", sig.ID, err)
	}
}
