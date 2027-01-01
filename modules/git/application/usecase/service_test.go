package usecase

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/git/application/port"
	"github.com/jhonsferg/corelog/modules/git/domain"
	"github.com/jhonsferg/corelog/platform/apperror"
	"github.com/jhonsferg/corelog/platform/clock"
)

type fakeRepo struct {
	conns      map[uuid.UUID]port.StoredConnection
	issues     map[uuid.UUID]uuid.UUID // issue -> project
	byKey      map[string]uuid.UUID    // project|KEY-n -> issue
	deliveries map[string]bool
	links      []port.Link
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{
		conns: map[uuid.UUID]port.StoredConnection{}, issues: map[uuid.UUID]uuid.UUID{},
		byKey: map[string]uuid.UUID{}, deliveries: map[string]bool{},
	}
}

func keyID(project uuid.UUID, key domain.IssueKey) string {
	return project.String() + "|" + key.String()
}

func (r *fakeRepo) CreateConnection(_ context.Context, c *port.StoredConnection) error {
	c.ID = uuid.New()
	r.conns[c.ID] = *c
	return nil
}

func (r *fakeRepo) ListConnections(_ context.Context, projectID uuid.UUID) ([]domain.Connection, error) {
	var out []domain.Connection
	for _, c := range r.conns {
		if c.ProjectID == projectID {
			out = append(out, c.Connection)
		}
	}
	return out, nil
}

func (r *fakeRepo) DeleteConnection(_ context.Context, projectID, id uuid.UUID) error {
	c, ok := r.conns[id]
	if !ok || c.ProjectID != projectID {
		return domain.ErrConnectionNotFound
	}
	delete(r.conns, id)
	return nil
}

func (r *fakeRepo) StoredConnection(_ context.Context, id uuid.UUID) (port.StoredConnection, error) {
	c, ok := r.conns[id]
	if !ok {
		return port.StoredConnection{}, domain.ErrConnectionNotFound
	}
	return c, nil
}

func (r *fakeRepo) IssueProject(_ context.Context, issueID uuid.UUID) (uuid.UUID, bool, error) {
	p, ok := r.issues[issueID]
	return p, ok, nil
}

func (r *fakeRepo) FindIssueByKey(_ context.Context, projectID uuid.UUID, key domain.IssueKey) (uuid.UUID, bool, error) {
	id, ok := r.byKey[keyID(projectID, key)]
	return id, ok, nil
}

func (r *fakeRepo) InsertDelivery(_ context.Context, connectionID uuid.UUID, deliveryID string, _ time.Time) (bool, error) {
	k := connectionID.String() + "|" + deliveryID
	if r.deliveries[k] {
		return false, nil
	}
	r.deliveries[k] = true
	return true, nil
}

func (r *fakeRepo) InsertLink(_ context.Context, link port.Link) error {
	for _, l := range r.links {
		if l.IssueID == link.IssueID && l.ConnectionID == link.ConnectionID && l.Kind == link.Kind && l.Ref == link.Ref {
			return nil
		}
	}
	link.ID = uuid.New()
	r.links = append(r.links, link)
	return nil
}

func (r *fakeRepo) ListLinks(_ context.Context, issueID uuid.UUID) ([]port.Link, error) {
	var out []port.Link
	for _, l := range r.links {
		if l.IssueID == issueID {
			out = append(out, l)
		}
	}
	return out, nil
}

type fakeBox struct{}

func (fakeBox) Seal(plain string) ([]byte, error) { return []byte("sealed:" + plain), nil }

func (fakeBox) Open(sealed []byte) (string, error) {
	return strings.TrimPrefix(string(sealed), "sealed:"), nil
}

// fakeAuth allows the actions listed in allowed for every project.
type fakeAuth struct{ allowed map[string]bool }

func (a fakeAuth) Authorize(_ context.Context, action string, _ uuid.UUID, _ string, _ uuid.UUID) error {
	if a.allowed[action] {
		return nil
	}
	return apperror.New(apperror.KindForbidden, "forbidden project operation")
}

type noTx struct{}

func (noTx) InTx(ctx context.Context, fn func(ctx context.Context) error) error { return fn(ctx) }

type fixture struct {
	repo    *fakeRepo
	svc     *Service
	actor   uuid.UUID
	project uuid.UUID
	other   uuid.UUID
	issue   uuid.UUID // KAN-12 in project
	foreign uuid.UUID // OTH-5 in the other project
}

func newFixture(t *testing.T, allowed ...string) fixture {
	t.Helper()
	f := fixture{repo: newFakeRepo(), actor: uuid.New(), project: uuid.New(), other: uuid.New(), issue: uuid.New(), foreign: uuid.New()}
	f.repo.issues[f.issue] = f.project
	f.repo.issues[f.foreign] = f.other
	f.repo.byKey[keyID(f.project, domain.IssueKey{ProjectKey: "KAN", Number: 12})] = f.issue
	f.repo.byKey[keyID(f.other, domain.IssueKey{ProjectKey: "OTH", Number: 5})] = f.foreign
	allow := map[string]bool{}
	for _, a := range allowed {
		allow[a] = true
	}
	f.svc = NewService(Deps{
		Repo: f.repo, Box: fakeBox{}, Auth: fakeAuth{allowed: allow}, Tx: noTx{},
		Clock: clock.NewFixed(time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC)),
	})
	return f
}

func (f fixture) connect(t *testing.T, provider string) (uuid.UUID, string) {
	t.Helper()
	res, err := f.svc.CreateConnection(context.Background(), f.actor, "user", f.project, provider, "Backend")
	if err != nil {
		t.Fatalf("CreateConnection: %v", err)
	}
	return res.Connection.ID, res.Secret
}

func githubSig(secret string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return domain.GitHubSignaturePrefix + hex.EncodeToString(mac.Sum(nil))
}

func TestCreateConnectionRequiresProjectManagement(t *testing.T) {
	f := newFixture(t) // nothing allowed
	_, err := f.svc.CreateConnection(context.Background(), f.actor, "user", f.project, "github", "Repo")
	if apperror.KindOf(err) != apperror.KindForbidden {
		t.Fatalf("err = %v, want forbidden", err)
	}
}

func TestCreateConnectionReturnsSecretOnce(t *testing.T) {
	f := newFixture(t, ActionManage)
	res, err := f.svc.CreateConnection(context.Background(), f.actor, "user", f.project, "gitlab", " Repo ")
	if err != nil {
		t.Fatal(err)
	}
	if res.Connection.Name != "Repo" || res.Connection.Provider != domain.ProviderGitLab || len(res.Secret) != 64 {
		t.Fatalf("result = %+v", res)
	}
	stored := f.repo.conns[res.Connection.ID]
	if string(stored.SecretEncrypted) != "sealed:"+res.Secret {
		t.Fatal("the stored secret must be the sealed one, never the plain value")
	}
}

func TestCreateConnectionValidatesInput(t *testing.T) {
	f := newFixture(t, ActionManage)
	if _, err := f.svc.CreateConnection(context.Background(), f.actor, "user", f.project, "bitbucket", "Repo"); !errors.Is(err, domain.ErrInvalidProvider) {
		t.Fatalf("provider err = %v", err)
	}
	if _, err := f.svc.CreateConnection(context.Background(), f.actor, "user", f.project, "github", "  "); !errors.Is(err, domain.ErrInvalidName) {
		t.Fatalf("name err = %v", err)
	}
}

func TestReceiveGitHubPushLinksOnlyOwnProjectIssues(t *testing.T) {
	f := newFixture(t, ActionManage)
	connID, secret := f.connect(t, "github")
	body := []byte(`{"ref":"refs/heads/kan-12-login","commits":[
		{"id":"abc123","message":"KAN-12 fix; also OTH-5","url":"https://github.com/a/b/commit/abc123"}]}`)

	res, err := f.svc.Receive(context.Background(), ReceiveInput{
		ConnectionID: connID, Headers: ghHeaders(githubSig(secret, body), "d-1", "push"), Body: body,
	})
	if err != nil {
		t.Fatalf("Receive: %v", err)
	}
	if res.Status != StatusProcessed || res.Links != 2 {
		t.Fatalf("result = %+v, want processed with the branch and commit linked to KAN-12", res)
	}
	for _, l := range f.repo.links {
		if l.IssueID == f.foreign {
			t.Fatal("a key of another project must never be linked")
		}
	}
	if got, _ := f.repo.ListLinks(context.Background(), f.issue); len(got) != 2 {
		t.Fatalf("issue has %d links, want 2", len(got))
	}
}

func TestReceiveRedeliveryIsIdempotent(t *testing.T) {
	f := newFixture(t, ActionManage)
	connID, secret := f.connect(t, "github")
	body := []byte(`{"action":"opened","pull_request":{"number":7,"title":"KAN-12 work","html_url":"https://github.com/a/b/pull/7","head":{"ref":"x"}}}`)
	in := ReceiveInput{ConnectionID: connID, Headers: ghHeaders(githubSig(secret, body), "same", "pull_request"), Body: body}

	first, err := f.svc.Receive(context.Background(), in)
	if err != nil || first.Status != StatusProcessed || first.Links != 1 {
		t.Fatalf("first delivery = %+v, %v", first, err)
	}
	second, err := f.svc.Receive(context.Background(), in)
	if err != nil || second.Status != StatusDuplicate || second.Links != 0 {
		t.Fatalf("redelivery = %+v, %v", second, err)
	}
	if len(f.repo.links) != 1 {
		t.Fatalf("redelivery changed the links: %d", len(f.repo.links))
	}
}

func TestReceiveRejectsBadCredentials(t *testing.T) {
	f := newFixture(t, ActionManage)
	connID, _ := f.connect(t, "github")
	body := []byte(`{"ref":"refs/heads/kan-12","commits":[]}`)

	cases := map[string]uuid.UUID{
		"wrong signature":    connID,
		"unknown connection": uuid.New(),
	}
	for name, id := range cases {
		_, err := f.svc.Receive(context.Background(), ReceiveInput{
			ConnectionID: id, Headers: ghHeaders(githubSig("wrong", body), "d", "push"), Body: body,
		})
		if !errors.Is(err, domain.ErrInvalidSignature) {
			t.Fatalf("%s: err = %v, want ErrInvalidSignature", name, err)
		}
	}
	if len(f.repo.links) != 0 {
		t.Fatal("a rejected delivery must not link anything")
	}
}

func TestReceiveNeedsDeliveryIDAndIgnoresPing(t *testing.T) {
	f := newFixture(t, ActionManage)
	connID, secret := f.connect(t, "github")
	body := []byte(`{"zen":"Keep it logically awesome."}`)

	if _, err := f.svc.Receive(context.Background(), ReceiveInput{
		ConnectionID: connID, Headers: ghHeaders(githubSig(secret, body), "", "ping"), Body: body,
	}); !errors.Is(err, domain.ErrInvalidDelivery) {
		t.Fatalf("missing delivery id err = %v", err)
	}
	res, err := f.svc.Receive(context.Background(), ReceiveInput{
		ConnectionID: connID, Headers: ghHeaders(githubSig(secret, body), "ping-1", "ping"), Body: body,
	})
	if err != nil || res.Status != StatusIgnored {
		t.Fatalf("ping = %+v, %v", res, err)
	}
}

func TestListIssueLinksHidesInvisibleIssues(t *testing.T) {
	f := newFixture(t, ActionManage, ActionView)
	connID, secret := f.connect(t, "github")
	body := []byte(`{"ref":"refs/heads/main","commits":[{"id":"c1","message":"KAN-12 done","url":""}]}`)
	if _, err := f.svc.Receive(context.Background(), ReceiveInput{
		ConnectionID: connID, Headers: ghHeaders(githubSig(secret, body), "d", "push"), Body: body,
	}); err != nil {
		t.Fatal(err)
	}

	links, err := f.svc.ListIssueLinks(context.Background(), f.actor, "user", f.issue)
	if err != nil || len(links) != 1 || links[0].Kind != domain.KindCommit {
		t.Fatalf("links = %+v, %v", links, err)
	}

	// A fixture without the view right: the same issue must look missing, not forbidden.
	hidden := newFixture(t, ActionManage)
	if _, err := hidden.svc.ListIssueLinks(context.Background(), hidden.actor, "user", hidden.issue); !errors.Is(err, domain.ErrIssueNotFound) {
		t.Fatalf("a caller without view rights must see not found, got %v", err)
	}
	if _, err := f.svc.ListIssueLinks(context.Background(), f.actor, "user", uuid.New()); !errors.Is(err, domain.ErrIssueNotFound) {
		t.Fatalf("an unknown issue must be not found, got %v", err)
	}
}

func TestListAndDeleteConnectionsOfOneProject(t *testing.T) {
	f := newFixture(t, ActionManage)
	connID, _ := f.connect(t, "gitlab")

	list, err := f.svc.ListConnections(context.Background(), f.actor, "user", f.project)
	if err != nil || len(list) != 1 {
		t.Fatalf("list = %+v, %v", list, err)
	}
	if err := f.svc.DeleteConnection(context.Background(), f.actor, "user", f.other, connID); !errors.Is(err, domain.ErrConnectionNotFound) {
		t.Fatalf("deleting through another project err = %v", err)
	}
	if err := f.svc.DeleteConnection(context.Background(), f.actor, "user", f.project, connID); err != nil {
		t.Fatalf("delete: %v", err)
	}
}

// ghHeaders returns the GitHub headers of a delivery as the receiver reads them.
func ghHeaders(signature, delivery, event string) map[string]string {
	return map[string]string{
		domain.GitHubCredentialHdr: signature,
		domain.GitHubDeliveryHdr:   delivery,
		domain.GitHubEventHeader:   event,
	}
}
