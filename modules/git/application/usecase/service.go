// Package usecase runs the git integration: connection management, the verified webhook receiver and the issue link
// listing.
package usecase

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/git/application/port"
	"github.com/jhonsferg/corelog/modules/git/domain"
	"github.com/jhonsferg/corelog/platform/apperror"
	"github.com/jhonsferg/corelog/platform/clock"
	"github.com/jhonsferg/corelog/platform/database"
)

// Project actions of the platform authorizer. Managing connections needs the project management right; seeing an
// issue needs the right to browse its project.
const (
	ActionManage = "edit_project"
	ActionView   = "view_project"
)

// Receive outcomes.
const (
	StatusProcessed = "processed"
	StatusDuplicate = "duplicate"
	StatusIgnored   = "ignored"
)

// Deps are the collaborators of the service.
type Deps struct {
	Repo  port.Repository
	Box   port.SecretBox
	Auth  port.Authorizer
	Tx    database.TxManager
	Clock clock.Clock
}

// Service implements the git integration use cases.
type Service struct{ deps Deps }

// NewService returns the service.
func NewService(d Deps) *Service { return &Service{deps: d} }

// CreateResult is a new connection and its signing secret, which is returned only here.
type CreateResult struct {
	Connection domain.Connection
	Secret     string
}

// CreateConnection stores a connection of the project and returns its signing secret once.
func (s *Service) CreateConnection(ctx context.Context, actorID uuid.UUID, globalRole string, projectID uuid.UUID,
	rawProvider, rawName string) (CreateResult, error) {
	if err := s.deps.Auth.Authorize(ctx, ActionManage, actorID, globalRole, projectID); err != nil {
		return CreateResult{}, err
	}
	provider, err := domain.ParseProvider(rawProvider)
	if err != nil {
		return CreateResult{}, err
	}
	name, err := domain.ValidateName(rawName)
	if err != nil {
		return CreateResult{}, err
	}
	secret, err := domain.NewSecret()
	if err != nil {
		return CreateResult{}, apperror.Wrap(apperror.KindInternal, "no se pudo generar el secreto", err)
	}
	sealed, err := s.deps.Box.Seal(secret)
	if err != nil {
		return CreateResult{}, apperror.Wrap(apperror.KindInternal, "no se pudo proteger el secreto", err)
	}
	stored := port.StoredConnection{
		Connection: domain.Connection{
			ProjectID: projectID, Provider: provider, Name: name, CreatedBy: &actorID, CreatedAt: s.deps.Clock.Now(),
		},
		SecretEncrypted: sealed,
	}
	if err := s.deps.Repo.CreateConnection(ctx, &stored); err != nil {
		return CreateResult{}, err
	}
	return CreateResult{Connection: stored.Connection, Secret: secret}, nil
}

// ListConnections returns the connections of the project. Secrets are never returned.
func (s *Service) ListConnections(ctx context.Context, actorID uuid.UUID, globalRole string, projectID uuid.UUID) ([]domain.Connection, error) {
	if err := s.deps.Auth.Authorize(ctx, ActionManage, actorID, globalRole, projectID); err != nil {
		return nil, err
	}
	list, err := s.deps.Repo.ListConnections(ctx, projectID)
	if err != nil {
		return nil, err
	}
	if list == nil {
		list = []domain.Connection{}
	}
	return list, nil
}

// DeleteConnection removes a connection of the project together with its links.
func (s *Service) DeleteConnection(ctx context.Context, actorID uuid.UUID, globalRole string, projectID, id uuid.UUID) error {
	if err := s.deps.Auth.Authorize(ctx, ActionManage, actorID, globalRole, projectID); err != nil {
		return err
	}
	return s.deps.Repo.DeleteConnection(ctx, projectID, id)
}

// ListIssueLinks returns the links of an issue. An issue the caller cannot browse is reported as not found, as the
// issue itself is.
func (s *Service) ListIssueLinks(ctx context.Context, actorID uuid.UUID, globalRole string, issueID uuid.UUID) ([]port.Link, error) {
	projectID, found, err := s.deps.Repo.IssueProject(ctx, issueID)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, domain.ErrIssueNotFound
	}
	if err := s.deps.Auth.Authorize(ctx, ActionView, actorID, globalRole, projectID); err != nil {
		if apperror.KindOf(err) == apperror.KindForbidden {
			return nil, domain.ErrIssueNotFound
		}
		return nil, err
	}
	links, err := s.deps.Repo.ListLinks(ctx, issueID)
	if err != nil {
		return nil, err
	}
	if links == nil {
		links = []port.Link{}
	}
	return links, nil
}

// ReceiveInput is one delivery as it arrived at the public endpoint.
type ReceiveInput struct {
	ConnectionID uuid.UUID
	// Headers are the request headers of the delivery. Only the names the domain assigns to the provider of the
	// connection are read, so the receiver can load the connection before it knows the provider.
	Headers map[string]string
	Body    []byte
}

// ReceiveResult tells what a verified delivery did.
type ReceiveResult struct {
	Status string
	Links  int
}

// Receive verifies a delivery and links the issues whose keys appear in it. The secret of an unknown connection
// fails the same way as a wrong signature. A delivery id already recorded is acknowledged without changes, so a
// redelivery does not link twice.
func (s *Service) Receive(ctx context.Context, in ReceiveInput) (ReceiveResult, error) {
	stored, err := s.deps.Repo.StoredConnection(ctx, in.ConnectionID)
	if errors.Is(err, domain.ErrConnectionNotFound) {
		return ReceiveResult{}, domain.ErrInvalidSignature
	}
	if err != nil {
		return ReceiveResult{}, err
	}
	secret, err := s.deps.Box.Open(stored.SecretEncrypted)
	if err != nil {
		return ReceiveResult{}, apperror.Wrap(apperror.KindInternal, "no se pudo leer el secreto", err)
	}
	if !domain.Verify(stored.Provider, secret, in.Headers[domain.CredentialHeader(stored.Provider)], in.Body) {
		return ReceiveResult{}, domain.ErrInvalidSignature
	}
	deliveryID, err := domain.ValidateDelivery(in.Headers[domain.DeliveryHeader(stored.Provider)])
	if err != nil {
		return ReceiveResult{}, err
	}
	refs, handled, err := domain.ParseEvent(stored.Provider, in.Headers[domain.EventHeader(stored.Provider)], in.Body)
	if err != nil {
		return ReceiveResult{}, err
	}
	if !handled {
		return ReceiveResult{Status: StatusIgnored}, nil
	}

	result := ReceiveResult{Status: StatusProcessed}
	err = s.deps.Tx.InTx(ctx, func(ctx context.Context) error {
		fresh, err := s.deps.Repo.InsertDelivery(ctx, stored.ID, deliveryID, s.deps.Clock.Now())
		if err != nil {
			return err
		}
		if !fresh {
			result = ReceiveResult{Status: StatusDuplicate}
			return nil
		}
		for _, ref := range refs {
			n, err := s.linkReference(ctx, stored, ref)
			if err != nil {
				return err
			}
			result.Links += n
		}
		return nil
	})
	if err != nil {
		return ReceiveResult{}, err
	}
	return result, nil
}

// linkReference links the reference to every issue of the connection's project whose key it mentions.
func (s *Service) linkReference(ctx context.Context, conn port.StoredConnection, ref domain.Reference) (int, error) {
	linked := 0
	for _, key := range domain.IssueKeys(ref.Text) {
		issueID, found, err := s.deps.Repo.FindIssueByKey(ctx, conn.ProjectID, key)
		if err != nil {
			return linked, err
		}
		if !found {
			continue
		}
		link := port.Link{
			IssueID: issueID, ConnectionID: conn.ID, Provider: conn.Provider, Kind: ref.Kind, Ref: ref.Ref,
			Title: ref.Title, URL: ref.URL,
		}
		if err := s.deps.Repo.InsertLink(ctx, link); err != nil {
			return linked, err
		}
		linked++
	}
	return linked, nil
}
