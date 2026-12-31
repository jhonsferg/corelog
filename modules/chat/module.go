// Package chat is the module of the conversations of an organization: direct, group and channel conversations with
// members, messages, threads, mentions, reactions and read state. Live events reach the clients over Server-Sent
// Events from an in-process hub.
package chat

import (
	"github.com/jmoiron/sqlx"

	httpadapter "github.com/jhonsferg/corelog/modules/chat/adapter/in/http"
	"github.com/jhonsferg/corelog/modules/chat/adapter/out/postgres"
	"github.com/jhonsferg/corelog/modules/chat/adapter/out/realtime"
	"github.com/jhonsferg/corelog/modules/chat/application/usecase"
	"github.com/jhonsferg/corelog/platform/sse"
)

// Module wires the chat hexagon.
type Module struct {
	// Handler mounts the routes under /chat with RegisterRoutes.
	Handler *httpadapter.Handler

	hub *sse.Hub
}

// NewModule builds the module on the shared database, which must have the chat tables of migration 000066 applied.
// jwtSecret verifies the bearer tokens of every route, the stream included. The live events stay in memory: a
// deployment with more than one API instance delivers each event only to the streams of the instance that wrote it.
func NewModule(db *sqlx.DB, jwtSecret string) *Module {
	hub := sse.NewHub(sse.Options{MaxPerUser: 5, Buffer: 32})
	svc := usecase.New(postgres.New(db), usecase.Options{
		Broadcaster: realtime.NewBroadcaster(hub, nil),
	})
	return &Module{Handler: httpadapter.NewHandler(svc, hub, jwtSecret), hub: hub}
}

// Close ends every open stream. Call it on shutdown, before the HTTP server stops.
func (m *Module) Close() {
	m.hub.Close()
}
