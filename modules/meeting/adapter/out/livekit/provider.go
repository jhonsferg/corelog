// Package livekit implements port.MediaProvider over a self-hosted LiveKit server with the official Go server SDK
// (github.com/livekit/server-sdk-go/v2, Apache-2.0). The SDK and protocol types stay inside this package.
package livekit

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/livekit/protocol/auth"
	"github.com/livekit/protocol/livekit"
	"github.com/livekit/protocol/webhook"
	lksdk "github.com/livekit/server-sdk-go/v2"
	"github.com/twitchtv/twirp"

	"github.com/jhonsferg/corelog/modules/meeting/application/port"
	"github.com/jhonsferg/corelog/modules/meeting/domain"
)

// DefaultEmptyTimeout is how long, in seconds, a media room stays alive after its last participant leaves.
const DefaultEmptyTimeout = 300

// Config is the connection of the adapter. Keys and secrets come from the wiring and are never logged.
type Config struct {
	// URL is the base address of the LiveKit server, for example https://livekit.example.com. The server API is
	// called on it, and clients connect to the same host over wss (ws for http).
	URL string
	// APIKey and APISecret sign the tokens and the server API calls, and verify the webhooks.
	APIKey    string
	APISecret string
}

// Provider is the LiveKit adapter.
type Provider struct {
	rooms        *lksdk.RoomServiceClient
	keys         auth.KeyProvider
	signalURL    string
	apiKey       string
	apiSecret    string
	emptyTimeout uint32
	now          func() time.Time
}

var _ port.MediaProvider = (*Provider)(nil)

// New builds the adapter. It validates the configuration but does not contact the server.
func New(cfg Config) (*Provider, error) {
	if cfg.URL == "" || cfg.APIKey == "" || cfg.APISecret == "" {
		return nil, errors.New("livekit: URL, API key and API secret are required")
	}
	signal, err := signalURL(cfg.URL)
	if err != nil {
		return nil, err
	}
	return &Provider{
		rooms:        lksdk.NewRoomServiceClient(cfg.URL, cfg.APIKey, cfg.APISecret),
		keys:         auth.NewSimpleKeyProvider(cfg.APIKey, cfg.APISecret),
		signalURL:    signal,
		apiKey:       cfg.APIKey,
		apiSecret:    cfg.APISecret,
		emptyTimeout: DefaultEmptyTimeout,
		now:          time.Now,
	}, nil
}

// signalURL maps the server address to the websocket address that clients connect to.
func signalURL(base string) (string, error) {
	u, err := url.Parse(base)
	if err != nil || u.Host == "" {
		return "", errors.New("livekit: URL must be an absolute address")
	}
	switch u.Scheme {
	case "https":
		u.Scheme = "wss"
	case "http":
		u.Scheme = "ws"
	default:
		return "", errors.New("livekit: URL must use http or https")
	}
	return u.String(), nil
}

// SignalURL implements port.MediaProvider.
func (p *Provider) SignalURL() string { return p.signalURL }

// EnsureRoom implements port.MediaProvider. CreateRoom on an existing room returns it, so the call is idempotent.
func (p *Provider) EnsureRoom(ctx context.Context, room string, maxParticipants int) error {
	_, err := p.rooms.CreateRoom(ctx, &livekit.CreateRoomRequest{
		Name:            room,
		EmptyTimeout:    p.emptyTimeout,
		MaxParticipants: uint32(maxParticipants),
	})
	return err
}

// sources maps the domain track sources to the SDK enum.
func sources(in []domain.TrackSource) []livekit.TrackSource {
	out := make([]livekit.TrackSource, 0, len(in))
	for _, s := range in {
		switch s {
		case domain.SourceCamera:
			out = append(out, livekit.TrackSource_CAMERA)
		case domain.SourceMicrophone:
			out = append(out, livekit.TrackSource_MICROPHONE)
		case domain.SourceScreenShare:
			out = append(out, livekit.TrackSource_SCREEN_SHARE)
		case domain.SourceScreenShareAudio:
			out = append(out, livekit.TrackSource_SCREEN_SHARE_AUDIO)
		}
	}
	return out
}

// IssueToken implements port.MediaProvider. The token is signed with the API secret and lasts TTL.
func (p *Provider) IssueToken(_ context.Context, t port.TokenRequest) (string, error) {
	canPublish := t.Grant.CanPublish
	canSubscribe := t.Grant.CanSubscribe
	canPublishData := t.Grant.CanPublishData
	grant := &auth.VideoGrant{
		RoomJoin:       true,
		Room:           t.Room,
		CanPublish:     &canPublish,
		CanSubscribe:   &canSubscribe,
		CanPublishData: &canPublishData,
	}
	grant.SetCanPublishSources(sources(t.Grant.Sources))
	token, err := auth.NewAccessToken(p.apiKey, p.apiSecret).
		SetIdentity(t.Identity).
		SetName(t.Name).
		SetValidFor(t.TTL).
		SetVideoGrant(grant).
		ToJWT()
	if err != nil {
		return "", fmt.Errorf("sign token: %w", err)
	}
	return token, nil
}

// UpdateGrant implements port.MediaProvider. The permission is replaced as a whole.
func (p *Provider) UpdateGrant(ctx context.Context, room, identity string, g domain.MediaGrant) error {
	_, err := p.rooms.UpdateParticipant(ctx, &livekit.UpdateParticipantRequest{
		Room:     room,
		Identity: identity,
		Permission: &livekit.ParticipantPermission{
			CanSubscribe:      g.CanSubscribe,
			CanPublish:        g.CanPublish,
			CanPublishData:    g.CanPublishData,
			CanPublishSources: sources(g.Sources),
		},
	})
	return ignoreNotFound(err)
}

// RemoveParticipant implements port.MediaProvider. A participant that already left is not an error.
func (p *Provider) RemoveParticipant(ctx context.Context, room, identity string) error {
	_, err := p.rooms.RemoveParticipant(ctx, &livekit.RoomParticipantIdentity{Room: room, Identity: identity})
	return ignoreNotFound(err)
}

// MuteTrack implements port.MediaProvider. It mutes the published track of the source. A participant with no track
// of that source is left alone: there is nothing to mute.
func (p *Provider) MuteTrack(ctx context.Context, room, identity string, source domain.TrackSource, muted bool) error {
	info, err := p.rooms.GetParticipant(ctx, &livekit.RoomParticipantIdentity{Room: room, Identity: identity})
	if err != nil {
		return ignoreNotFound(err)
	}
	want := sources([]domain.TrackSource{source})
	if len(want) == 0 {
		return fmt.Errorf("livekit: unknown track source %q", source)
	}
	for _, tr := range info.GetTracks() {
		if tr.GetSource() != want[0] {
			continue
		}
		_, err := p.rooms.MutePublishedTrack(ctx, &livekit.MuteRoomTrackRequest{
			Room:     room,
			Identity: identity,
			TrackSid: tr.GetSid(),
			Muted:    muted,
		})
		return ignoreNotFound(err)
	}
	return nil
}

// ListConnected implements port.MediaProvider. A room that does not exist has nobody connected.
func (p *Provider) ListConnected(ctx context.Context, room string) ([]string, error) {
	res, err := p.rooms.ListParticipants(ctx, &livekit.ListParticipantsRequest{Room: room})
	if err != nil {
		if isNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	out := make([]string, 0, len(res.GetParticipants()))
	for _, pi := range res.GetParticipants() {
		out = append(out, pi.GetIdentity())
	}
	return out, nil
}

// DeleteRoom implements port.MediaProvider. The server disconnects everyone in the room.
func (p *Provider) DeleteRoom(ctx context.Context, room string) error {
	_, err := p.rooms.DeleteRoom(ctx, &livekit.DeleteRoomRequest{Room: room})
	return ignoreNotFound(err)
}

// ParseWebhook implements port.MediaProvider. The SDK verifies the signature in the Authorization header against the
// body; a body that does not match fails.
func (p *Provider) ParseWebhook(body []byte, authorization string) (port.MediaEvent, error) {
	req, err := http.NewRequest(http.MethodPost, "/", io.NopCloser(bytes.NewReader(body)))
	if err != nil {
		return port.MediaEvent{}, err
	}
	req.Header.Set("Authorization", authorization)
	ev, err := webhook.ReceiveWebhookEvent(req, p.keys)
	if err != nil {
		return port.MediaEvent{}, fmt.Errorf("verify webhook: %w", err)
	}
	at := p.now().UTC()
	if ev.GetCreatedAt() > 0 {
		at = time.Unix(ev.GetCreatedAt(), 0).UTC()
	}
	return port.MediaEvent{
		ID:       ev.GetId(),
		Kind:     mapKind(ev.GetEvent()),
		Room:     ev.GetRoom().GetName(),
		Identity: ev.GetParticipant().GetIdentity(),
		At:       at,
	}, nil
}

func mapKind(event string) string {
	switch event {
	case "room_started":
		return port.MediaRoomStarted
	case "room_finished":
		return port.MediaRoomFinished
	case "participant_joined":
		return port.MediaParticipantJoined
	case "participant_left":
		return port.MediaParticipantLeft
	}
	return port.MediaEventOther
}

func isNotFound(err error) bool {
	var tw twirp.Error
	return errors.As(err, &tw) && tw.Code() == twirp.NotFound
}

func ignoreNotFound(err error) error {
	if err == nil || isNotFound(err) {
		return nil
	}
	return err
}
