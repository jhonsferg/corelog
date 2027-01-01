// Package orgstream serves the live changes of an organization over Server-Sent Events. A consumer of the domain
// event outbox turns each published change into a light signal (identifiers and the event type, never content);
// the stream of every member forwards only the signals of the projects and boards that member may see.
package orgstream

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/platform/events"
	"github.com/jhonsferg/corelog/platform/sse"
)

// ConsumerName keys the outbox cursor of the change consumer.
const ConsumerName = "realtime.org_changes"

// BoardPayloadKey is the payload key that names the kanban board of an event.
const BoardPayloadKey = "board_id"

// maxSignalBytes bounds the JSON of one change; the bus carries it in a PostgreSQL NOTIFY, which is limited to 8000 bytes.
const maxSignalBytes = 1024

// publishedTypes is the allowlist of event types that reach the organization streams. Only changes whose existence
// is already visible to everyone who may browse the project or board are listed: a comment can carry a restricted
// visibility, so comment and worklog events stay out.
var publishedTypes = map[string]bool{
	"issue.created":        true,
	"issue.updated":        true,
	"issue.transitioned":   true,
	"issue.deleted":        true,
	"issue.restored":       true,
	"issue.link_added":     true,
	"issue.link_removed":   true,
	"kanban.board_changed": true,
}

// Change is the data of one change event. It carries identifiers and the type only. The stream sends it as is,
// so the client refreshes what it shows by loading it again through the REST routes.
type Change struct {
	Type       string     `json:"type"`
	ProjectID  *uuid.UUID `json:"project_id,omitempty"`
	BoardID    *uuid.UUID `json:"board_id,omitempty"`
	EntityType string     `json:"entity_type,omitempty"`
	EntityID   *uuid.UUID `json:"entity_id,omitempty"`
	ActorID    *uuid.UUID `json:"actor_id,omitempty"`
	At         string     `json:"at"`
}

// ChangeFromEvent maps a domain event to a change. It reports false for an event that must not be published: one
// without an organization, one whose type is not on the allowlist, or one that names neither a project nor a board,
// because nothing would limit who may see it.
func ChangeFromEvent(e events.Event) (Change, bool) {
	if e.OrgID == nil || !publishedTypes[e.Type] {
		return Change{}, false
	}
	ch := Change{
		Type:       e.Type,
		ProjectID:  e.ProjectID,
		EntityType: e.EntityType,
		EntityID:   e.EntityID,
		ActorID:    e.ActorID,
		At:         e.CreatedAt.UTC().Format(time.RFC3339),
	}
	if raw, ok := e.Payload[BoardPayloadKey].(string); ok {
		if id, err := uuid.Parse(raw); err == nil && id != uuid.Nil {
			ch.BoardID = &id
		}
	}
	if ch.ProjectID == nil && ch.BoardID == nil {
		return Change{}, false
	}
	return ch, true
}

// Sender delivers a signal to the streams of every API instance. *sse.Bus implements it.
type Sender interface {
	Publish(ctx context.Context, sig sse.Signal)
}

// Consumer publishes the changes of the outbox to the organization streams. It is at least once and idempotent by
// nature: a repeated change is only a repeated refresh signal.
type Consumer struct {
	sender Sender
}

var _ events.Consumer = (*Consumer)(nil)

// NewConsumer builds the consumer over the sender.
func NewConsumer(sender Sender) *Consumer {
	return &Consumer{sender: sender}
}

// Name identifies the consumer in the outbox.
func (c *Consumer) Name() string { return ConsumerName }

// Handle publishes the change of one event. Events that are not published are skipped without error, so a
// batch never stops on them.
func (c *Consumer) Handle(ctx context.Context, e events.Event) error {
	ch, ok := ChangeFromEvent(e)
	if !ok {
		return nil
	}
	body, err := json.Marshal(ch)
	if err != nil || len(body) > maxSignalBytes {
		return nil
	}
	c.sender.Publish(ctx, sse.Signal{Kind: sse.KindOrgChange, OrgID: *e.OrgID, ID: string(body)})
	return nil
}
