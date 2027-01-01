package orgstream

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/platform/authtoken"
	appmw "github.com/jhonsferg/corelog/platform/middleware"
	"github.com/jhonsferg/corelog/platform/sse"
)

const testSecret = "org-stream-test-secret"

// fakeAccess answers for one user. Its answers can change while the stream is open.
type fakeAccess struct {
	mu       sync.Mutex
	member   bool
	projects map[uuid.UUID]bool
	boards   map[uuid.UUID]bool
	fail     error
	checks   int // membership checks so far
}

func (f *fakeAccess) IsMember(context.Context, uuid.UUID, uuid.UUID) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.checks++
	if f.fail != nil {
		return false, f.fail
	}
	return f.member, nil
}

func (f *fakeAccess) checkCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.checks
}

// waitChecks waits until the handler has run a membership check after the count before.
func (f *fakeAccess) waitChecks(t *testing.T, before int) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for f.checkCount() <= before {
		if time.Now().After(deadline) {
			t.Fatal("recheck did not run")
		}
		time.Sleep(time.Millisecond)
	}
}

func (f *fakeAccess) grantProject(id uuid.UUID) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.projects[id] = true
}

func (f *fakeAccess) CanBrowseProject(_ context.Context, _, id uuid.UUID) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.projects[id], nil
}

func (f *fakeAccess) CanViewBoard(_ context.Context, _, id uuid.UUID) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.boards[id], nil
}

func (f *fakeAccess) setMember(v bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.member = v
}

// manualTicks hands out tickers that fire only when the test says so.
type manualTicks struct {
	mu    sync.Mutex
	chans map[time.Duration]chan time.Time
}

func (m *manualTicks) ticker(d time.Duration) (<-chan time.Time, func()) {
	m.mu.Lock()
	defer m.mu.Unlock()
	ch := make(chan time.Time, 1)
	m.chans[d] = ch
	return ch, func() {}
}

// fire waits until the handler has created the ticker of d, then ticks it.
func (m *manualTicks) fire(t *testing.T, d time.Duration) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		m.mu.Lock()
		ch := m.chans[d]
		m.mu.Unlock()
		if ch != nil {
			ch <- time.Now()
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("no ticker for %s", d)
		}
		time.Sleep(time.Millisecond)
	}
}

type orgEnv struct {
	t      *testing.T
	hub    *sse.Hub
	access *fakeAccess
	ticks  *manualTicks
	srv    *httptest.Server
	org    uuid.UUID
}

const testRecheck = 42 * time.Second

func newOrgEnv(t *testing.T, access *fakeAccess) *orgEnv {
	t.Helper()
	e := &orgEnv{t: t, hub: sse.NewHub(sse.Options{}), access: access, ticks: &manualTicks{chans: map[time.Duration]chan time.Time{}}, org: uuid.New()}
	appmw.SetSessionValidator(func(context.Context, uuid.UUID, uuid.UUID) error { return nil })
	t.Cleanup(func() { appmw.SetSessionValidator(nil) })
	h := NewHandler(e.hub, access, Options{
		Heartbeat: time.Hour,
		Recheck:   testRecheck,
		Ticker:    e.ticks.ticker,
	})
	r := chi.NewRouter()
	r.Route("/organizations/{org}", func(r chi.Router) {
		r.Use(appmw.Authenticate(testSecret))
		r.Get("/stream", h.ServeHTTP)
	})
	e.srv = httptest.NewServer(r)
	t.Cleanup(e.srv.Close)
	t.Cleanup(e.hub.Close)
	return e
}

// client is an open stream with its lines delivered on a channel.
type client struct {
	t     *testing.T
	lines chan string
	close func()
}

func (e *orgEnv) open(user uuid.UUID) (*client, int) {
	e.t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	e.t.Cleanup(cancel)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, e.srv.URL+"/organizations/"+e.org.String()+"/stream", nil)
	tok, err := authtoken.GenerateWithSession(testSecret, time.Hour, user, "user", uuid.New())
	if err != nil {
		e.t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+tok)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	e.t.Cleanup(func() { _ = resp.Body.Close() })
	c := &client{t: e.t, lines: make(chan string, 100), close: cancel}
	go func() {
		defer close(c.lines)
		sc := bufio.NewScanner(resp.Body)
		for sc.Scan() {
			c.lines <- sc.Text()
		}
	}()
	return c, resp.StatusCode
}

// next returns the next line, failing the test after a timeout.
func (c *client) next() string {
	c.t.Helper()
	select {
	case line, ok := <-c.lines:
		if !ok {
			c.t.Fatal("stream closed")
		}
		return line
	case <-time.After(5 * time.Second):
		c.t.Fatal("no line received")
	}
	return ""
}

// waitClosed fails the test unless the server ends the stream.
func (c *client) waitClosed() {
	c.t.Helper()
	timeout := time.After(5 * time.Second)
	for {
		select {
		case _, ok := <-c.lines:
			if !ok {
				return
			}
		case <-timeout:
			c.t.Fatal("stream was not closed")
		}
	}
}

// openStream connects and consumes the first frame.
func (e *orgEnv) openStream(user uuid.UUID) *client {
	e.t.Helper()
	c, status := e.open(user)
	if status != http.StatusOK {
		e.t.Fatalf("status = %d, want 200", status)
	}
	if got := c.next(); got != "retry: 3000" {
		e.t.Fatalf("first line = %q", got)
	}
	c.next() // blank line
	return c
}

// waitSubscribed waits until the hub holds one organization stream of the user.
func (e *orgEnv) waitSubscribed(user uuid.UUID) {
	e.t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for e.hub.CountOrg(user) == 0 {
		if time.Now().After(deadline) {
			e.t.Fatal("stream not subscribed")
		}
		time.Sleep(time.Millisecond)
	}
}

func changeSignal(t *testing.T, org uuid.UUID, ch Change) sse.Signal {
	t.Helper()
	body, err := json.Marshal(ch)
	if err != nil {
		t.Fatal(err)
	}
	return sse.Signal{Kind: sse.KindOrgChange, OrgID: org, ID: string(body)}
}

func TestStreamRefusesNonMembersAsMissing(t *testing.T) {
	user := uuid.New()
	e := newOrgEnv(t, &fakeAccess{member: false})
	_, status := e.open(user)
	if status != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", status)
	}
	if e.hub.CountOrg(user) != 0 {
		t.Fatal("a non-member must not be subscribed")
	}
}

func TestStreamRefusesWhenMembershipCannotBeChecked(t *testing.T) {
	user := uuid.New()
	e := newOrgEnv(t, &fakeAccess{member: true, fail: errors.New("database down")})
	_, status := e.open(user)
	if status == http.StatusOK {
		t.Fatal("an unverifiable membership must not open the stream")
	}
	if e.hub.CountOrg(user) != 0 {
		t.Fatal("must not subscribe without verifying membership")
	}
}

func TestStreamForwardsOnlyVisibleChanges(t *testing.T) {
	user := uuid.New()
	visibleProject, hiddenProject, board := uuid.New(), uuid.New(), uuid.New()
	access := &fakeAccess{
		member:   true,
		projects: map[uuid.UUID]bool{visibleProject: true},
		boards:   map[uuid.UUID]bool{board: true},
	}
	e := newOrgEnv(t, access)
	c := e.openStream(user)
	e.waitSubscribed(user)

	e.hub.Publish(changeSignal(t, e.org, Change{Type: "issue.created", ProjectID: &hiddenProject, At: "2026-12-31T10:00:00Z"}))
	e.hub.Publish(changeSignal(t, e.org, Change{Type: "kanban.board_changed", BoardID: &board, At: "2026-12-31T10:00:01Z"}))
	e.hub.Publish(changeSignal(t, e.org, Change{Type: "issue.updated", ProjectID: &visibleProject, At: "2026-12-31T10:00:02Z"}))
	// A change that names no resource is never forwarded, even when it reaches the hub.
	e.hub.Publish(changeSignal(t, e.org, Change{Type: "issue.updated", At: "2026-12-31T10:00:03Z"}))

	if got := c.next(); got != "event: change" {
		t.Fatalf("first frame = %q", got)
	}
	if data := c.next(); !strings.Contains(data, "kanban.board_changed") {
		t.Fatalf("expected the visible board change first, got %q", data)
	}
	c.next() // blank
	if got := c.next(); got != "event: change" {
		t.Fatalf("frame = %q", got)
	}
	if data := c.next(); !strings.Contains(data, "issue.updated") || !strings.Contains(data, visibleProject.String()) {
		t.Fatalf("expected the visible project change, got %q", data)
	}
}

func TestStreamEndsWhenMembershipIsRevoked(t *testing.T) {
	user := uuid.New()
	project := uuid.New()
	access := &fakeAccess{member: true, projects: map[uuid.UUID]bool{project: true}}
	e := newOrgEnv(t, access)
	c := e.openStream(user)
	e.waitSubscribed(user)

	access.setMember(false)
	e.ticks.fire(t, testRecheck)

	if got := c.next(); got != "event: org" {
		t.Fatalf("frame = %q", got)
	}
	if data := c.next(); !strings.Contains(data, `"access_revoked"`) {
		t.Fatalf("data = %q", data)
	}
	c.waitClosed()
	if e.hub.CountOrg(user) != 0 {
		t.Fatal("revoked stream still subscribed")
	}
}

func TestStreamRecheckRefreshesPermissions(t *testing.T) {
	user := uuid.New()
	project, board := uuid.New(), uuid.New()
	access := &fakeAccess{member: true, projects: map[uuid.UUID]bool{}, boards: map[uuid.UUID]bool{board: true}}
	e := newOrgEnv(t, access)
	c := e.openStream(user)
	e.waitSubscribed(user)

	// Before the recheck the project is not visible: its change must be dropped. The board change that follows
	// is read back first, which proves the handler has already processed the dropped one.
	e.hub.Publish(changeSignal(t, e.org, Change{Type: "issue.created", ProjectID: &project, At: "2026-12-31T10:00:00Z"}))
	e.hub.Publish(changeSignal(t, e.org, Change{Type: "kanban.board_changed", BoardID: &board, At: "2026-12-31T10:00:01Z"}))
	if got := c.next(); got != "event: change" {
		t.Fatalf("frame = %q", got)
	}
	if data := c.next(); !strings.Contains(data, "kanban.board_changed") {
		t.Fatalf("the project change before the recheck must have been dropped, got %q", data)
	}
	c.next() // blank

	// The recheck opens a new permission window in which the project is visible. The handler runs the recheck
	// before it reads the next signal, so waiting for the membership check means the window is already reset.
	access.grantProject(project)
	before := access.checkCount()
	e.ticks.fire(t, testRecheck)
	access.waitChecks(t, before)
	e.hub.Publish(changeSignal(t, e.org, Change{Type: "issue.updated", ProjectID: &project, At: "2026-12-31T10:00:02Z"}))

	if got := c.next(); got != "event: change" {
		t.Fatalf("frame = %q", got)
	}
	if data := c.next(); !strings.Contains(data, "issue.updated") {
		t.Fatalf("the project change after the recheck must be forwarded, got %q", data)
	}
}

func TestStreamIgnoresOtherOrganizations(t *testing.T) {
	user := uuid.New()
	project := uuid.New()
	access := &fakeAccess{member: true, projects: map[uuid.UUID]bool{project: true}}
	e := newOrgEnv(t, access)
	c := e.openStream(user)
	e.waitSubscribed(user)

	// Published for another organization: the hub never delivers it to this stream.
	if n := e.hub.Publish(changeSignal(t, uuid.New(), Change{Type: "issue.created", ProjectID: &project, At: "x"})); n != 0 {
		t.Fatalf("other organization delivered %d", n)
	}
	e.hub.Publish(changeSignal(t, e.org, Change{Type: "issue.created", ProjectID: &project, At: "y"}))
	if got := c.next(); got != "event: change" {
		t.Fatalf("frame = %q", got)
	}
	if data := c.next(); !strings.Contains(data, `"y"`) {
		t.Fatalf("the stream delivered the other organization's change: %q", data)
	}
}
