package http

import (
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/platform/apperror"
	"github.com/jhonsferg/corelog/platform/httpresponse"
	appmw "github.com/jhonsferg/corelog/platform/middleware"
)

const (
	// streamRetryMillis is the reconnection hint sent to the client.
	streamRetryMillis = 3000
	// streamWriteTimeout bounds each write, because the server write timeout does not apply to a long stream.
	streamWriteTimeout = 10 * time.Second
)

// stream serves GET /chat/stream: one long-lived Server-Sent Events response per client. Each event is named after its
// type (for example "chat.message.created") and its data is a JSON object with identifiers only. The stream carries
// no history: after a reconnection the client reloads what it needs through the REST routes. The hub is per process.
func (h *Handler) stream(w http.ResponseWriter, r *http.Request) {
	userID, ok := appmw.UserIDFromContext(r.Context())
	if !ok {
		httpresponse.Error(w, apperror.New(apperror.KindUnauthorized, "No autenticado"))
		return
	}
	sid, _ := appmw.SessionIDFromContext(r.Context())
	if sid == uuid.Nil {
		sid = uuid.New()
	}

	hd := w.Header()
	hd.Set("Content-Type", "text/event-stream")
	hd.Set("Cache-Control", "no-store")
	hd.Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	rc := http.NewResponseController(w)
	// The server timeouts protect ordinary requests. A stream lives for hours: lift the read deadline and give each
	// write its own short deadline.
	_ = rc.SetReadDeadline(time.Time{})

	sub := h.hub.Subscribe(userID, sid)
	defer sub.Close()

	if !writeChunk(w, rc, fmt.Sprintf("retry: %d\n\n", streamRetryMillis)) {
		return
	}
	beat := time.NewTicker(h.heartbeat)
	defer beat.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-sub.Done():
			// Dropped, replaced and shutdown close without a message: the client reconnects.
			return
		case sig := <-sub.C:
			if !writeChunk(w, rc, fmt.Sprintf("event: %s\ndata: %s\n\n", sig.Kind, sig.ID)) {
				return
			}
		case <-beat.C:
			if !writeChunk(w, rc, ": ping\n\n") {
				return
			}
		}
	}
}

// writeChunk writes one frame with its own deadline and flushes it. It reports false when the client is gone.
func writeChunk(w http.ResponseWriter, rc *http.ResponseController, frame string) bool {
	_ = rc.SetWriteDeadline(time.Now().Add(streamWriteTimeout))
	if _, err := fmt.Fprint(w, frame); err != nil {
		return false
	}
	return rc.Flush() == nil
}
