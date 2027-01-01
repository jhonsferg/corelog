package orgstream

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/platform/apperror"
	"github.com/jhonsferg/corelog/platform/httpresponse"
	appmw "github.com/jhonsferg/corelog/platform/middleware"
	"github.com/jhonsferg/corelog/platform/sse"
)

// Access answers the questions the stream asks. The composition root wires it to the organization, authorization
// and kanban modules. Every answer must fail closed: an error is never treated as permission.
type Access interface {
	// IsMember reports whether the user is a member of the organization.
	IsMember(ctx context.Context, userID, orgID uuid.UUID) (bool, error)
	// CanBrowseProject reports whether the user may see the project and the changes of its issues.
	CanBrowseProject(ctx context.Context, userID, projectID uuid.UUID) (bool, error)
	// CanViewBoard reports whether the user may see the kanban board.
	CanViewBoard(ctx context.Context, userID, boardID uuid.UUID) (bool, error)
}

// SessionValidator confirms that a session is still open.
type SessionValidator func(ctx context.Context, sessionID, userID uuid.UUID) error

// Ticker returns a channel that fires every d and a function that stops it. Tests replace it.
type Ticker func(d time.Duration) (<-chan time.Time, func())

// Options configure the handler; zero values take the defaults.
type Options struct {
	Heartbeat    time.Duration // comment line period (default 20s)
	Recheck      time.Duration // membership, session and permission re-check period (default 60s)
	WriteTimeout time.Duration // deadline of each write (default 10s); it replaces the server WriteTimeout
	RetryMillis  int           // reconnection hint sent to the client (default 3000)
	Validate     SessionValidator
	Ticker       Ticker
	Logger       *slog.Logger
}

// Handler serves GET /organizations/{org}/stream. It must run behind the authentication middleware and inside the
// organization route, which provides the {org} parameter.
type Handler struct {
	hub    *sse.Hub
	access Access
	opts   Options
}

// NewHandler builds the handler over the hub that carries the organization signals.
func NewHandler(hub *sse.Hub, access Access, opts Options) *Handler {
	if opts.Heartbeat <= 0 {
		opts.Heartbeat = 20 * time.Second
	}
	if opts.Recheck <= 0 {
		opts.Recheck = time.Minute
	}
	if opts.WriteTimeout <= 0 {
		opts.WriteTimeout = 10 * time.Second
	}
	if opts.RetryMillis <= 0 {
		opts.RetryMillis = 3000
	}
	if opts.Ticker == nil {
		opts.Ticker = func(d time.Duration) (<-chan time.Time, func()) {
			t := time.NewTicker(d)
			return t.C, t.Stop
		}
	}
	if opts.Logger == nil {
		opts.Logger = slog.Default()
	}
	return &Handler{hub: hub, access: access, opts: opts}
}

// control is the data of an "org" event: the stream itself changed state.
type control struct {
	Type string `json:"type"`
}

// conn is one open stream.
type conn struct {
	h      *Handler
	w      http.ResponseWriter
	rc     *http.ResponseController
	userID uuid.UUID
	orgID  uuid.UUID
	sid    uuid.UUID
	// visible caches the permission decisions of the current recheck window, keyed by resource.
	visible map[string]bool
}

// ServeHTTP implements http.Handler.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID, ok := appmw.UserIDFromContext(ctx)
	if !ok {
		httpresponse.Error(w, apperror.New(apperror.KindUnauthorized, "not authenticated"))
		return
	}
	if _, viaToken := appmw.APITokenIDFromContext(ctx); viaToken {
		httpresponse.Error(w, apperror.WithCode(apperror.KindForbidden, "organization.stream_session_only", "El canal en vivo solo admite sesiones de usuario"))
		return
	}
	orgID, err := uuid.Parse(chi.URLParam(r, "org"))
	if err != nil {
		httpresponse.Error(w, apperror.New(apperror.KindNotFound, "organization not found"))
		return
	}
	// A non-member gets the same answer as a missing organization, like the other organization routes.
	member, err := h.access.IsMember(ctx, userID, orgID)
	if err != nil {
		httpresponse.Error(w, apperror.New(apperror.KindInternal, "could not check the membership"))
		return
	}
	if !member {
		httpresponse.Error(w, apperror.New(apperror.KindNotFound, "organization not found"))
		return
	}
	sid, _ := appmw.SessionIDFromContext(ctx)

	hd := w.Header()
	hd.Set("Content-Type", "text/event-stream")
	hd.Set("Cache-Control", "no-store")
	hd.Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	c := &conn{h: h, w: w, rc: http.NewResponseController(w), userID: userID, orgID: orgID, sid: sid, visible: map[string]bool{}}
	// The server timeouts protect ordinary requests. A stream lives for hours, so its read deadline is lifted and
	// each write gets its own short deadline instead.
	_ = c.rc.SetReadDeadline(time.Time{})

	sub := h.hub.SubscribeOrg(userID, orgID, sid)
	defer sub.Close()

	if err := c.write(fmt.Sprintf("retry: %d\n\n", h.opts.RetryMillis)); err != nil {
		return
	}
	c.loop(ctx, sub)
}

func (c *conn) loop(ctx context.Context, sub *sse.Subscription) {
	o := c.h.opts
	beat, stopBeat := o.Ticker(o.Heartbeat)
	defer stopBeat()
	recheck, stopRecheck := o.Ticker(o.Recheck)
	defer stopRecheck()
	for {
		select {
		case <-ctx.Done():
			return
		case <-sub.Done():
			if sub.Reason() == sse.ReasonReplaced {
				_ = c.sendControl("stream_replaced")
			}
			// Dropped and shutdown close without a message: the client reconnects and reloads what it shows.
			return
		case sig := <-sub.C:
			if !c.handle(ctx, sig) {
				return
			}
		case <-beat:
			if err := c.write(": ping\n\n"); err != nil {
				return
			}
		case <-recheck:
			if !c.recheck(ctx) {
				return
			}
		}
	}
}

// recheck confirms the membership and the session, and starts a new permission window. It reports whether the
// stream stays open. Any failure closes the stream: the client reconnects and the checks run again.
func (c *conn) recheck(ctx context.Context) bool {
	member, err := c.h.access.IsMember(ctx, c.userID, c.orgID)
	if err != nil {
		c.h.opts.Logger.Warn("organization stream: membership check failed", "error", err)
		return false
	}
	if !member {
		_ = c.sendControl("access_revoked")
		return false
	}
	if validate := c.h.opts.Validate; validate != nil && c.sid != uuid.Nil {
		if err := validate(ctx, c.sid, c.userID); err != nil {
			if apperror.KindOf(err) == apperror.KindUnauthorized {
				_ = c.sendControl("session_revoked")
			}
			return false
		}
	}
	clear(c.visible)
	return true
}

// handle forwards one signal when the user may see what it changed and reports whether the stream stays open.
func (c *conn) handle(ctx context.Context, sig sse.Signal) bool {
	if sig.Kind != sse.KindOrgChange || sig.OrgID != c.orgID {
		return true
	}
	var ch Change
	if err := json.Unmarshal([]byte(sig.ID), &ch); err != nil {
		return true
	}
	if !c.mayRead(ctx, ch) {
		return true
	}
	// The JSON is compact, so it holds no line break that would split the frame.
	return c.write(fmt.Sprintf("event: change\ndata: %s\n\n", sig.ID)) == nil
}

// mayRead reports whether the user may see every resource the change names. A change without a resource is never
// forwarded.
func (c *conn) mayRead(ctx context.Context, ch Change) bool {
	if ch.ProjectID == nil && ch.BoardID == nil {
		return false
	}
	if ch.ProjectID != nil && !c.allow(ctx, "project:", *ch.ProjectID, c.h.access.CanBrowseProject) {
		return false
	}
	if ch.BoardID != nil && !c.allow(ctx, "board:", *ch.BoardID, c.h.access.CanViewBoard) {
		return false
	}
	return true
}

// allow asks the permission once per recheck window. An error is not cached and denies the change.
func (c *conn) allow(ctx context.Context, prefix string, id uuid.UUID, check func(context.Context, uuid.UUID, uuid.UUID) (bool, error)) bool {
	key := prefix + id.String()
	if ok, cached := c.visible[key]; cached {
		return ok
	}
	ok, err := check(ctx, c.userID, id)
	if err != nil {
		c.h.opts.Logger.Warn("organization stream: permission check failed", "error", err)
		return false
	}
	c.visible[key] = ok
	return ok
}

// sendControl sends an "org" event describing a change of state of the stream.
func (c *conn) sendControl(kind string) error {
	body, err := json.Marshal(control{Type: kind})
	if err != nil {
		return nil
	}
	return c.write(fmt.Sprintf("event: org\ndata: %s\n\n", body))
}

// write sends one frame and flushes it, under its own deadline.
func (c *conn) write(frame string) error {
	_ = c.rc.SetWriteDeadline(time.Now().Add(c.h.opts.WriteTimeout))
	if _, err := c.w.Write([]byte(frame)); err != nil {
		return err
	}
	return c.rc.Flush()
}
