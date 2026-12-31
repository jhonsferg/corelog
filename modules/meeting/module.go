// Package meeting is the meeting module of CoreLog: rooms, sessions, participants, roles, invitations and the lobby,
// with the media of a LiveKit server. Every room belongs to an organization, and the module never reads outside the
// tables it owns except users, organizations, organization_members, calendar_events, projects and domain_events.
package meeting

import (
	"crypto/rand"
	"fmt"

	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"

	httpadapter "github.com/jhonsferg/corelog/modules/meeting/adapter/in/http"
	"github.com/jhonsferg/corelog/modules/meeting/adapter/out/livekit"
	pgadapter "github.com/jhonsferg/corelog/modules/meeting/adapter/out/postgres"
	"github.com/jhonsferg/corelog/modules/meeting/application/port"
	"github.com/jhonsferg/corelog/modules/meeting/application/usecase"
	"github.com/jhonsferg/corelog/platform/clock"
	"github.com/jhonsferg/corelog/platform/database"
	"github.com/jhonsferg/corelog/platform/ratelimit"
)

// Config is the media server connection. Leave every field empty to run without media: the endpoints that need the
// media server then answer 503, and everything else keeps working. Setting some fields but not all is an error.
type Config struct {
	// URL is the base address of the LiveKit server, for example https://livekit.example.com.
	URL string
	// APIKey and APISecret sign the join tokens and verify the webhooks. They are never logged.
	APIKey    string
	APISecret string
}

// Options are the settings of the module that are not the media connection.
type Options struct {
	// PublicURL is the frontend base address. Join links are PublicURL + "/m/" + slug.
	PublicURL string
	// RateLimited turns on the in-process rate limits of the public and join endpoints (per replica).
	RateLimited bool
	// Media replaces the LiveKit adapter that Config would build. Tests pass the in-memory provider here. Nil means
	// the adapter built from Config, or no media when Config is empty.
	Media port.MediaProvider
}

// Module wires the meeting hexagon.
type Module struct {
	Handler *httpadapter.Handler
}

// NewModule builds the module on the shared database. jwtSecret verifies the access tokens of the authenticated
// routes. The module creates its own tables only through its migration; it reads the shared identity tables.
func NewModule(db *sqlx.DB, jwtSecret string, cfg Config, opts Options) (*Module, error) {
	media := opts.Media
	if media == nil {
		var err error
		if media, err = newMedia(cfg); err != nil {
			return nil, err
		}
	}
	service := usecase.New(
		pgadapter.NewRepository(db),
		database.NewTxManager(db),
		pgadapter.NewEventPublisher(db),
		media,
		clock.RealClock{},
		rand.Reader,
		usecase.Settings{PublicURL: opts.PublicURL},
	)
	return &Module{Handler: httpadapter.NewHandler(service, jwtSecret, limits(opts.RateLimited))}, nil
}

// RegisterRoutes mounts the routes of the module under /meetings.
func (m *Module) RegisterRoutes(r chi.Router) { m.Handler.RegisterRoutes(r) }

// newMedia returns the LiveKit adapter for cfg, or nil when cfg is empty.
func newMedia(cfg Config) (port.MediaProvider, error) {
	if cfg == (Config{}) {
		return nil, nil
	}
	provider, err := livekit.New(livekit.Config{URL: cfg.URL, APIKey: cfg.APIKey, APISecret: cfg.APISecret})
	if err != nil {
		return nil, fmt.Errorf("meeting media: %w", err)
	}
	return provider, nil
}

// limits builds the limiters of the public and join endpoints (per minute), or none when disabled.
func limits(enabled bool) httpadapter.Limits {
	if !enabled {
		return httpadapter.Limits{}
	}
	clk := clock.RealClock{}
	return httpadapter.Limits{
		Preflight: ratelimit.New(ratelimit.PerMinute(30), clk),
		KnockIP:   ratelimit.New(ratelimit.PerMinute(10), clk),
		KnockRoom: ratelimit.New(ratelimit.PerMinute(10), clk),
		Ticket:    ratelimit.New(ratelimit.PerMinute(60), clk),
		LobbyJoin: ratelimit.New(ratelimit.PerMinute(30), clk),
		Join:      ratelimit.New(ratelimit.PerMinute(60), clk),
	}
}
