package livekit

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"reflect"
	"sort"
	"testing"
	"time"

	"github.com/livekit/protocol/auth"

	"github.com/jhonsferg/corelog/modules/meeting/application/port"
	"github.com/jhonsferg/corelog/modules/meeting/domain"
)

const (
	testKey    = "devkey-test"
	testSecret = "secret-test-0123456789abcdef0123456789"
)

func newTestProvider(t *testing.T) *Provider {
	t.Helper()
	p, err := New(Config{
		URL:       "https://media.test.invalid",
		APIKey:    testKey,
		APISecret: testSecret,
	})
	if err != nil {
		t.Fatalf("new: %v", err)
	}
	return p
}

func TestNewRejectsIncompleteConfig(t *testing.T) {
	cases := []Config{
		{APIKey: "k", APISecret: "s"},
		{URL: "http://x", APISecret: "s"},
		{URL: "http://x", APIKey: "k"},
		{URL: "ftp://x", APIKey: "k", APISecret: "s"},
	}
	for i, c := range cases {
		if _, err := New(c); err == nil {
			t.Errorf("case %d: incomplete config accepted", i)
		}
	}
}

// decodeToken verifies a join token with the test secret and returns its grants and expiry.
func decodeToken(t *testing.T, raw string) (*auth.VideoGrant, string, time.Time) {
	t.Helper()
	v, err := auth.ParseAPIToken(raw)
	if err != nil {
		t.Fatalf("parse token: %v", err)
	}
	reg, claims, err := v.Verify(testSecret)
	if err != nil {
		t.Fatalf("verify token: %v", err)
	}
	return claims.Video, claims.Identity, reg.ExpiresAt.Time
}

func TestTokenGrantsPerRole(t *testing.T) {
	p := newTestProvider(t)
	ctx := context.Background()
	ttl := 10 * time.Minute

	cases := []struct {
		role    domain.Role
		publish bool
		data    bool
		sources []string
	}{
		{domain.RoleHost, true, true, []string{"camera", "microphone", "screen_share", "screen_share_audio"}},
		{domain.RoleCohost, true, true, []string{"camera", "microphone", "screen_share", "screen_share_audio"}},
		{domain.RoleMember, true, true, []string{"camera", "microphone", "screen_share", "screen_share_audio"}},
		{domain.RoleGuest, true, false, []string{"camera", "microphone"}},
	}
	for _, c := range cases {
		raw, err := p.IssueToken(ctx, port.TokenRequest{
			Room:     "room-1",
			Identity: "participant-" + string(c.role),
			Name:     "Ana",
			Grant:    domain.GrantsFor(c.role),
			TTL:      ttl,
		})
		if err != nil {
			t.Fatalf("%s: issue: %v", c.role, err)
		}
		video, identity, exp := decodeToken(t, raw)
		if !video.RoomJoin || video.Room != "room-1" {
			t.Errorf("%s: room join grant = %+v", c.role, video)
		}
		if identity != "participant-"+string(c.role) {
			t.Errorf("%s: identity = %q", c.role, identity)
		}
		if video.CanPublish == nil || *video.CanPublish != c.publish {
			t.Errorf("%s: canPublish = %v", c.role, video.CanPublish)
		}
		if video.CanPublishData == nil || *video.CanPublishData != c.data {
			t.Errorf("%s: canPublishData = %v", c.role, video.CanPublishData)
		}
		if video.CanSubscribe == nil || !*video.CanSubscribe {
			t.Errorf("%s: canSubscribe must be true", c.role)
		}
		got := append([]string(nil), video.CanPublishSources...)
		sort.Strings(got)
		want := append([]string(nil), c.sources...)
		sort.Strings(want)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: sources = %v, want %v", c.role, got, want)
		}
		if video.RoomAdmin || video.Hidden || video.Recorder {
			t.Errorf("%s: admin, hidden and recorder must never be granted: %+v", c.role, video)
		}
		if d := time.Until(exp); d > ttl+time.Minute || d < ttl-time.Minute {
			t.Errorf("%s: token lifetime = %v, want about %v", c.role, d, ttl)
		}
	}
}

func TestUpdateGrantAndSourcesAreMapped(t *testing.T) {
	got := sources([]domain.TrackSource{domain.SourceCamera, domain.SourceScreenShareAudio, "bogus"})
	if len(got) != 2 {
		t.Fatalf("unknown sources must be dropped, got %v", got)
	}
}

// signedWebhook builds the Authorization header LiveKit sends: a JWT whose sha256 claim is the body digest.
func signedWebhook(t *testing.T, body []byte, key, secret string) string {
	t.Helper()
	sum := sha256.Sum256(body)
	token, err := auth.NewAccessToken(key, secret).SetSha256(base64.StdEncoding.EncodeToString(sum[:])).ToJWT()
	if err != nil {
		t.Fatalf("sign webhook: %v", err)
	}
	return token
}

func TestWebhookSignatureIsVerified(t *testing.T) {
	p := newTestProvider(t)
	body := []byte(`{"event":"participant_joined","room":{"name":"room-1"},` +
		`"participant":{"identity":"p-1"},"id":"ev-1","createdAt":1700000000}`)

	ev, err := p.ParseWebhook(body, signedWebhook(t, body, testKey, testSecret))
	if err != nil {
		t.Fatalf("valid webhook rejected: %v", err)
	}
	if ev.Kind != port.MediaParticipantJoined || ev.Room != "room-1" || ev.Identity != "p-1" || ev.ID != "ev-1" {
		t.Fatalf("event = %+v", ev)
	}
	if ev.At.Unix() != 1700000000 {
		t.Fatalf("at = %v", ev.At)
	}

	if _, err := p.ParseWebhook(body, signedWebhook(t, body, testKey, "otro-secreto-0123456789abcdef")); err == nil {
		t.Fatal("webhook signed with another secret accepted")
	}
	tampered := []byte(`{"event":"participant_joined","room":{"name":"otra"}}`)
	if _, err := p.ParseWebhook(tampered, signedWebhook(t, body, testKey, testSecret)); err == nil {
		t.Fatal("tampered body accepted")
	}
	if _, err := p.ParseWebhook(body, ""); err == nil {
		t.Fatal("webhook without signature accepted")
	}
}

func TestWebhookEventKinds(t *testing.T) {
	cases := map[string]string{
		"room_started":       port.MediaRoomStarted,
		"room_finished":      port.MediaRoomFinished,
		"participant_joined": port.MediaParticipantJoined,
		"participant_left":   port.MediaParticipantLeft,
		"track_published":    port.MediaEventOther,
	}
	for in, want := range cases {
		if got := mapKind(in); got != want {
			t.Errorf("mapKind(%s) = %s, want %s", in, got, want)
		}
	}
}

func TestSignalURLFollowsServerScheme(t *testing.T) {
	cases := map[string]string{
		"https://media.example.com": "wss://media.example.com",
		"http://127.0.0.1:7880":     "ws://127.0.0.1:7880",
	}
	for base, want := range cases {
		p, err := New(Config{URL: base, APIKey: testKey, APISecret: testSecret})
		if err != nil {
			t.Fatalf("new(%s): %v", base, err)
		}
		if got := p.SignalURL(); got != want {
			t.Errorf("SignalURL(%s) = %s, want %s", base, got, want)
		}
	}
}
