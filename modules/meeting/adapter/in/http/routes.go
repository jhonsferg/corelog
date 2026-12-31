package http

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	appmw "github.com/jhonsferg/corelog/platform/middleware"
	"github.com/jhonsferg/corelog/platform/ratelimit"
)

// RegisterRoutes mounts the meeting routes on r. The public routes serve link visitors and the LiveKit webhook; the
// rest require an access token and check the organization of the room in the use cases.
func (h *Handler) RegisterRoutes(r chi.Router) {
	lim := h.limits
	clientIP := func(r *http.Request) string { return appmw.ClientIP(r) }
	roomKey := func(r *http.Request) string { return chi.URLParam(r, "slug") }
	ticketKey := func(r *http.Request) string { return r.Header.Get(TicketHeader) }
	accountKey := func(r *http.Request) string {
		id, _ := appmw.UserIDFromContext(r.Context())
		return id.String()
	}

	r.Route("/meetings", func(r chi.Router) {
		// Public: the LiveKit webhook, verified by its signature, and the link visitors, each with its own limit.
		r.Post("/livekit/webhook", h.Webhook)
		r.With(limited(lim.Preflight, clientIP)).Get("/{slug}", h.Preflight)
		r.With(limited(lim.KnockIP, clientIP), limited(lim.KnockRoom, roomKey)).Post("/{slug}/knock", h.Knock)
		r.With(limited(lim.Ticket, ticketKey)).Get("/{slug}/lobby", h.LobbyStatus)
		r.With(limited(lim.Ticket, ticketKey)).Delete("/{slug}/lobby", h.CancelLobby)
		r.With(limited(lim.LobbyJoin, clientIP)).Post("/{slug}/lobby/join", h.LobbyJoin)

		// Authenticated: members of the organization; moderation is checked per room role in the use cases.
		r.Group(func(r chi.Router) {
			r.Use(appmw.Authenticate(h.jwtSecret))
			r.Get("/", h.ListRooms)
			r.Post("/", h.CreateRoom)
			r.With(limited(lim.Join, accountKey)).Post("/{slug}/join", h.Join)
			r.Get("/{slug}/participants", h.Participants)
			r.Put("/{slug}/participants/{participantID}/role", h.ChangeRole)
			r.Post("/{slug}/participants/{participantID}/mute", h.Mute)
			r.Delete("/{slug}/participants/{participantID}", h.Remove)
			r.Get("/{slug}/lobby/requests", h.LobbyRequests)
			r.Post("/{slug}/lobby/{requestID}/admit", h.Decide(true))
			r.Post("/{slug}/lobby/{requestID}/deny", h.Decide(false))
			r.Post("/{slug}/lock", h.SetLocked(true))
			r.Post("/{slug}/unlock", h.SetLocked(false))
			r.Post("/{slug}/end", h.End)
		})
	})
}

// limited applies l with the key of the request, or lets the request through when l allows everything.
func limited(l *ratelimit.Limiter, key func(*http.Request) string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !ratelimit.Check(l, w, key(r)) {
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
