package postgres

import (
	"context"

	"github.com/jmoiron/sqlx"

	"github.com/jhonsferg/corelog/modules/meeting/application/port"
	"github.com/jhonsferg/corelog/platform/database"
	"github.com/jhonsferg/corelog/platform/events"
)

// EventPublisher stores domain events in the domain_events outbox, in the transaction of the context, so that an
// event exists only when the change it describes committed.
type EventPublisher struct {
	inner events.Publisher
}

// NewEventPublisher returns the outbox publisher. Events join the transaction bound to the context.
func NewEventPublisher(db *sqlx.DB) *EventPublisher {
	return &EventPublisher{inner: events.NewPostgresPublisher(func(ctx context.Context) sqlx.ExtContext {
		return database.Executor(ctx, db)
	})}
}

var _ port.Events = (*EventPublisher)(nil)

// Publish implements port.Events. The use cases always publish inside a transaction.
func (p *EventPublisher) Publish(ctx context.Context, e port.Event) error {
	return p.inner.Publish(ctx, events.Event{
		OrgID:      e.OrgID,
		EntityID:   e.EntityID,
		ActorID:    e.ActorID,
		Type:       e.Type,
		EntityType: e.EntityType,
		Payload:    e.Payload,
	})
}
