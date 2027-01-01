// Package sse holds the in-process fan-out of server-sent events and its PostgreSQL LISTEN/NOTIFY bridge,
// so any API instance can deliver an event raised by another one.
package sse

import (
	"sync"

	"github.com/google/uuid"
)

// Signal kinds. A signal carries only identifiers: the subscriber loads whatever it needs to render.
const (
	// KindNotification announces a new in-app notification; ID is the notification id.
	KindNotification = "n"
	// KindSessionRevoked announces that one session was closed; ID is the session id.
	KindSessionRevoked = "r"
	// KindSessionsRevokedExcept announces that every session of the user but ID was closed; an empty ID
	// closes all of them.
	KindSessionsRevokedExcept = "x"
	// KindOrgChange announces a change inside an organization. It is routed by OrgID and reaches the
	// organization streams, never the user streams. ID is the JSON of the change (identifiers only); the
	// subscriber decides whether its user may see the change.
	KindOrgChange = "g"
)

// Signal is one event. User signals go to every stream of UserID; KindOrgChange signals go to every
// organization stream of OrgID and ignore UserID.
type Signal struct {
	UserID uuid.UUID
	OrgID  uuid.UUID
	Kind   string
	ID     string
}

// Reasons a subscription ends.
const (
	ReasonClosed   = "closed"   // the subscriber left
	ReasonDropped  = "dropped"  // its buffer overflowed: it was too slow
	ReasonReplaced = "replaced" // the user opened more streams than allowed and this was the oldest
	ReasonShutdown = "shutdown" // the hub was closed
)

// Options tune a Hub.
type Options struct {
	// MaxPerUser is the number of simultaneous user subscriptions of one user (default 5). The oldest is closed.
	MaxPerUser int
	// MaxOrgPerUser is the number of simultaneous organization subscriptions of one user, across all of its
	// organizations (default 3). The oldest is closed.
	MaxOrgPerUser int
	// Buffer is the number of pending signals per subscription before it is dropped (default 32).
	Buffer int
}

// Hub registers subscriptions and fans signals out to them. It is safe for concurrent use.
type Hub struct {
	mu        sync.Mutex
	opts      Options
	byUser    map[uuid.UUID][]*Subscription
	byOrg     map[uuid.UUID][]*Subscription
	orgByUser map[uuid.UUID][]*Subscription
	closed    bool
}

// NewHub builds an empty hub.
func NewHub(opts Options) *Hub {
	if opts.MaxPerUser <= 0 {
		opts.MaxPerUser = 5
	}
	if opts.MaxOrgPerUser <= 0 {
		opts.MaxOrgPerUser = 3
	}
	if opts.Buffer <= 0 {
		opts.Buffer = 32
	}
	return &Hub{
		opts:      opts,
		byUser:    map[uuid.UUID][]*Subscription{},
		byOrg:     map[uuid.UUID][]*Subscription{},
		orgByUser: map[uuid.UUID][]*Subscription{},
	}
}

// Subscription is one open stream. Read C until Done is closed, then read Reason.
type Subscription struct {
	UserID    uuid.UUID
	SessionID uuid.UUID
	// OrgID is the organization of an organization subscription; it is the nil UUID for a user subscription.
	OrgID uuid.UUID
	C     <-chan Signal

	hub    *Hub
	ch     chan Signal
	done   chan struct{}
	once   sync.Once
	reason string
}

// Done is closed when the subscription ends for any reason.
func (s *Subscription) Done() <-chan struct{} { return s.done }

// Reason says why the subscription ended; it is only meaningful after Done is closed.
func (s *Subscription) Reason() string {
	select {
	case <-s.done:
		return s.reason
	default:
		return ""
	}
}

// finish ends the subscription once. The caller holds no hub lock requirement: it only touches the subscription.
func (s *Subscription) finish(reason string) {
	s.once.Do(func() {
		s.reason = reason
		close(s.done)
	})
}

// Close removes the subscription from the hub.
func (s *Subscription) Close() {
	s.hub.remove(s, ReasonClosed)
}

// Subscribe registers a stream of the user opened from the given session. When the user is at the limit the
// oldest subscription is closed with ReasonReplaced. On a closed hub the subscription is born finished.
func (h *Hub) Subscribe(userID, sessionID uuid.UUID) *Subscription {
	ch := make(chan Signal, h.opts.Buffer)
	sub := &Subscription{UserID: userID, SessionID: sessionID, C: ch, hub: h, ch: ch, done: make(chan struct{})}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		sub.finish(ReasonShutdown)
		return sub
	}
	for len(h.byUser[userID]) >= h.opts.MaxPerUser {
		h.removeLocked(h.byUser[userID][0], ReasonReplaced)
	}
	h.byUser[userID] = append(h.byUser[userID], sub)
	return sub
}

// SubscribeOrg registers an organization stream of the user. It receives the KindOrgChange signals of orgID.
// The user may hold MaxOrgPerUser organization streams in total; the oldest is closed with ReasonReplaced when
// a new one would exceed the limit. On a closed hub the subscription is born finished.
func (h *Hub) SubscribeOrg(userID, orgID, sessionID uuid.UUID) *Subscription {
	ch := make(chan Signal, h.opts.Buffer)
	sub := &Subscription{UserID: userID, SessionID: sessionID, OrgID: orgID, C: ch, hub: h, ch: ch, done: make(chan struct{})}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		sub.finish(ReasonShutdown)
		return sub
	}
	for len(h.orgByUser[userID]) >= h.opts.MaxOrgPerUser {
		h.removeLocked(h.orgByUser[userID][0], ReasonReplaced)
	}
	h.byOrg[orgID] = append(h.byOrg[orgID], sub)
	h.orgByUser[userID] = append(h.orgByUser[userID], sub)
	return sub
}

func (h *Hub) remove(sub *Subscription, reason string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.removeLocked(sub, reason)
}

// removeLocked detaches the subscription from every index that holds it and ends it. The caller holds h.mu.
func (h *Hub) removeLocked(sub *Subscription, reason string) {
	if sub.OrgID != uuid.Nil {
		detach(h.byOrg, sub.OrgID, sub)
		detach(h.orgByUser, sub.UserID, sub)
	} else {
		detach(h.byUser, sub.UserID, sub)
	}
	sub.finish(reason)
}

// detach removes sub from index[key], dropping the key when the list becomes empty.
func detach(index map[uuid.UUID][]*Subscription, key uuid.UUID, sub *Subscription) {
	list := index[key]
	for i, s := range list {
		if s == sub {
			list = append(list[:i:i], list[i+1:]...)
			break
		}
	}
	if len(list) == 0 {
		delete(index, key)
		return
	}
	index[key] = list
}

// Publish delivers the signal, never blocking: a subscriber whose buffer is full is dropped and must reconnect.
// A KindOrgChange signal goes to the organization subscriptions of OrgID, any other signal to the user
// subscriptions of UserID. It returns how many subscriptions received the signal.
func (h *Hub) Publish(sig Signal) int {
	h.mu.Lock()
	defer h.mu.Unlock()
	targets := h.byUser[sig.UserID]
	if sig.Kind == KindOrgChange {
		targets = h.byOrg[sig.OrgID]
	}
	delivered := 0
	for _, sub := range append([]*Subscription(nil), targets...) {
		select {
		case sub.ch <- sig:
			delivered++
		default:
			h.removeLocked(sub, ReasonDropped)
		}
	}
	return delivered
}

// Count returns the number of live user subscriptions of the user.
func (h *Hub) Count(userID uuid.UUID) int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.byUser[userID])
}

// CountOrg returns the number of live organization subscriptions of the user, across its organizations.
func (h *Hub) CountOrg(userID uuid.UUID) int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.orgByUser[userID])
}

// Close ends every subscription and refuses new ones.
func (h *Hub) Close() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.closed = true
	for _, list := range h.byUser {
		for _, sub := range list {
			sub.finish(ReasonShutdown)
		}
	}
	for _, list := range h.byOrg {
		for _, sub := range list {
			sub.finish(ReasonShutdown)
		}
	}
	h.byUser = map[uuid.UUID][]*Subscription{}
	h.byOrg = map[uuid.UUID][]*Subscription{}
	h.orgByUser = map[uuid.UUID][]*Subscription{}
}
