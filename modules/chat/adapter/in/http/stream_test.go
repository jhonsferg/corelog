package http_test

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/chat"
	"github.com/jhonsferg/corelog/platform/authtoken"
	"github.com/jhonsferg/corelog/platform/database/testdb"
)

// openStream connects to the live stream of the user and returns the lines it writes. The reader stops when the
// context ends. The first line is the retry hint, which the server writes after it subscribes.
func openStream(t *testing.T, ctx context.Context, base string, user uuid.UUID) <-chan string {
	t.Helper()
	token, err := authtoken.Generate(secret, time.Hour, user, "user")
	if err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/chat/stream", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		_ = resp.Body.Close()
		t.Fatalf("stream = %d", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/event-stream") {
		_ = resp.Body.Close()
		t.Fatalf("content type = %q", ct)
	}
	lines := make(chan string, 64)
	go func() {
		defer func() { _ = resp.Body.Close() }()
		defer close(lines)
		sc := bufio.NewScanner(resp.Body)
		for sc.Scan() {
			lines <- sc.Text()
		}
	}()
	select {
	case first := <-lines:
		if !strings.HasPrefix(first, "retry:") {
			t.Fatalf("first line = %q, want retry hint", first)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("stream sent nothing")
	}
	return lines
}

// waitEvent reads lines until the named event arrives, or fails after the timeout.
func waitEvent(t *testing.T, lines <-chan string, name string) string {
	t.Helper()
	deadline := time.After(5 * time.Second)
	for {
		select {
		case l, ok := <-lines:
			if !ok {
				t.Fatalf("stream closed before %s", name)
			}
			if l == "event: "+name {
				data := <-lines
				return strings.TrimPrefix(data, "data: ")
			}
		case <-deadline:
			t.Fatalf("no %s event", name)
		}
	}
}

// quiet reports the events that arrive within the window. Comment lines (heartbeats) are ignored.
func quiet(lines <-chan string, window time.Duration) []string {
	var got []string
	timer := time.After(window)
	for {
		select {
		case l, ok := <-lines:
			if !ok {
				return got
			}
			if strings.HasPrefix(l, "event: ") {
				got = append(got, l)
			}
		case <-timer:
			return got
		}
	}
}

func TestLiveEventsReachMembersOnly(t *testing.T) {
	db := testdb.New(t)
	m := chat.NewModule(db, secret)
	t.Cleanup(m.Close)
	r := chi.NewRouter()
	m.Handler.RegisterRoutes(r)
	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)
	a := &api{t: t, db: db, module: m, router: r}

	org := a.organization()
	alice := a.person(org, "member")
	bob := a.person(org, "member")
	carol := a.person(org, "member") // organization member, not in the conversation
	gid := a.group(alice, org, bob)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	bobLines := openStream(t, ctx, srv.URL, bob)
	carolLines := openStream(t, ctx, srv.URL, carol)

	var sent message
	a.call(alice, "POST", "/conversations/"+gid+"/messages", `{"body":"en vivo"}`, http.StatusCreated, &sent)

	raw := waitEvent(t, bobLines, "chat.message.created")
	var payload struct {
		ConversationID string `json:"conversation_id"`
		MessageID      string `json:"message_id"`
		Seq            int64  `json:"seq"`
	}
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.ConversationID != gid || payload.MessageID != sent.ID || payload.Seq != 1 {
		t.Fatalf("payload = %+v", payload)
	}
	if strings.Contains(raw, "en vivo") {
		t.Fatal("the event carries the message body; it must carry identifiers only")
	}
	if got := quiet(carolLines, 200*time.Millisecond); len(got) != 0 {
		t.Fatalf("a non-member received events: %v", got)
	}
}

func TestStreamRequiresToken(t *testing.T) {
	db := testdb.New(t)
	m := chat.NewModule(db, secret)
	t.Cleanup(m.Close)
	r := chi.NewRouter()
	m.Handler.RegisterRoutes(r)
	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)

	resp, err := http.Get(srv.URL + "/chat/stream")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("stream without token = %d, want 401", resp.StatusCode)
	}
}
