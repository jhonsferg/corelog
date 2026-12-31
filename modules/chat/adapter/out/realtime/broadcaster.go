// Package realtime delivers the live events of the chat over the in-process Server-Sent Events hub of the platform.
// The hub lives in one process: an event reaches the streams open on this instance only.
package realtime

import (
	"encoding/json"
	"log/slog"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/chat/application/port"
	"github.com/jhonsferg/corelog/platform/sse"
)

// Compile-time check that the broadcaster implements the port.
var _ port.Broadcaster = (*Broadcaster)(nil)

// Broadcaster publishes chat events on an sse.Hub. The event type is the signal kind and the JSON payload travels in
// the signal ID, which the stream writes as the event data.
type Broadcaster struct {
	hub *sse.Hub
	log *slog.Logger
}

// NewBroadcaster builds a broadcaster over the hub.
func NewBroadcaster(hub *sse.Hub, log *slog.Logger) *Broadcaster {
	if log == nil {
		log = slog.Default()
	}
	return &Broadcaster{hub: hub, log: log}
}

// Broadcast sends one event to every open stream of each user. Payloads carry identifiers only.
func (b *Broadcaster) Broadcast(userIDs []uuid.UUID, eventType string, payload map[string]any) {
	data, err := json.Marshal(payload)
	if err != nil {
		b.log.Warn("chat: event payload not encodable", "event", eventType, "error", err)
		return
	}
	for _, id := range userIDs {
		b.hub.Publish(sse.Signal{UserID: id, Kind: eventType, ID: string(data)})
	}
}
