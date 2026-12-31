// Package mediafake is an in-memory port.MediaProvider. Tests use it to assert the tokens and grants the use cases issue
// without a media server. Nothing in production wiring uses it: the module passes it through Options.Media only.
package mediafake

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/jhonsferg/corelog/modules/meeting/application/port"
	"github.com/jhonsferg/corelog/modules/meeting/domain"
)

// Secret is the authorization value that ParseWebhook accepts. Any other value is a signature failure.
const Secret = "fake-webhook-secret"

// Issued records one token the provider signed.
type Issued struct {
	Room     string
	Identity string
	Name     string
	Grant    domain.MediaGrant
	TTL      time.Duration
}

// Provider is the in-memory media server.
type Provider struct {
	mu sync.Mutex

	signalURL string
	rooms     map[string]int // room -> max participants
	connected map[string]map[string]bool
	tokens    []Issued
	grants    map[string]domain.MediaGrant // room/identity -> last grant
	removed   []string
	muted     []string
	deleted   []string

	// FailToken makes IssueToken fail, to test the rollback of a join.
	FailToken bool
}

var _ port.MediaProvider = (*Provider)(nil)

// New returns an empty provider whose clients connect to signalURL.
func New(signalURL string) *Provider {
	return &Provider{
		signalURL: signalURL,
		rooms:     map[string]int{},
		connected: map[string]map[string]bool{},
		grants:    map[string]domain.MediaGrant{},
	}
}

// SignalURL implements port.MediaProvider.
func (p *Provider) SignalURL() string { return p.signalURL }

// EnsureRoom implements port.MediaProvider.
func (p *Provider) EnsureRoom(_ context.Context, room string, maxParticipants int) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if _, ok := p.rooms[room]; !ok {
		p.rooms[room] = maxParticipants
	}
	return nil
}

// IssueToken implements port.MediaProvider. The token itself is a readable string so tests can match it.
func (p *Provider) IssueToken(_ context.Context, t port.TokenRequest) (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.FailToken {
		return "", errors.New("fake: token signing failed")
	}
	p.tokens = append(p.tokens, Issued{Room: t.Room, Identity: t.Identity, Name: t.Name, Grant: t.Grant, TTL: t.TTL})
	p.grantLocked(t.Room, t.Identity, t.Grant)
	if p.connected[t.Room] == nil {
		p.connected[t.Room] = map[string]bool{}
	}
	return fmt.Sprintf("tok:%s:%s", t.Room, t.Identity), nil
}

func (p *Provider) grantLocked(room, identity string, g domain.MediaGrant) {
	p.grants[room+"/"+identity] = g
}

// UpdateGrant implements port.MediaProvider.
func (p *Provider) UpdateGrant(_ context.Context, room, identity string, grant domain.MediaGrant) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.grantLocked(room, identity, grant)
	return nil
}

// RemoveParticipant implements port.MediaProvider.
func (p *Provider) RemoveParticipant(_ context.Context, room, identity string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.removed = append(p.removed, room+"/"+identity)
	delete(p.connected[room], identity)
	return nil
}

// MuteTrack implements port.MediaProvider.
func (p *Provider) MuteTrack(_ context.Context, room, identity string, source domain.TrackSource, muted bool) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if muted {
		p.muted = append(p.muted, fmt.Sprintf("%s/%s/%s", room, identity, source))
	}
	return nil
}

// ListConnected implements port.MediaProvider.
func (p *Provider) ListConnected(_ context.Context, room string) ([]string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make([]string, 0, len(p.connected[room]))
	for id := range p.connected[room] {
		out = append(out, id)
	}
	return out, nil
}

// DeleteRoom implements port.MediaProvider.
func (p *Provider) DeleteRoom(_ context.Context, room string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.rooms, room)
	delete(p.connected, room)
	p.deleted = append(p.deleted, room)
	return nil
}

// Connect marks identity as connected to room, as the media server does when the client joins.
func (p *Provider) Connect(room, identity string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.connected[room] == nil {
		p.connected[room] = map[string]bool{}
	}
	p.connected[room][identity] = true
}

// Tokens returns a copy of the tokens issued so far.
func (p *Provider) Tokens() []Issued {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]Issued(nil), p.tokens...)
}

// GrantOf returns the grant last applied to a participant.
func (p *Provider) GrantOf(room, identity string) (domain.MediaGrant, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	g, ok := p.grants[room+"/"+identity]
	return g, ok
}

// Removed lists room/identity pairs disconnected by RemoveParticipant.
func (p *Provider) Removed() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]string(nil), p.removed...)
}

// Muted lists room/identity/source triples that were muted.
func (p *Provider) Muted() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]string(nil), p.muted...)
}

// Deleted lists the rooms deleted with DeleteRoom.
func (p *Provider) Deleted() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]string(nil), p.deleted...)
}

// webhookBody is the JSON layout of a fake webhook.
type webhookBody struct {
	ID       string    `json:"id"`
	Kind     string    `json:"kind"`
	Room     string    `json:"room"`
	Identity string    `json:"identity"`
	At       time.Time `json:"at"`
}

// ParseWebhook implements port.MediaProvider. It accepts the body only with the Secret authorization.
func (p *Provider) ParseWebhook(body []byte, authorization string) (port.MediaEvent, error) {
	if authorization != Secret {
		return port.MediaEvent{}, errors.New("fake: bad signature")
	}
	var b webhookBody
	if err := json.Unmarshal(body, &b); err != nil {
		return port.MediaEvent{}, fmt.Errorf("fake: decode webhook: %w", err)
	}
	return port.MediaEvent{ID: b.ID, Kind: b.Kind, Room: b.Room, Identity: b.Identity, At: b.At}, nil
}
