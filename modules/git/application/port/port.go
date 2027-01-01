// Package port declares the git integration repository and the ports it needs from the rest of the platform.
package port

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/git/domain"
)

// StoredConnection is a connection with its encrypted signing secret.
type StoredConnection struct {
	domain.Connection
	SecretEncrypted []byte
}

// Link ties an issue to a commit, branch or request of a connection.
type Link struct {
	ID           uuid.UUID
	IssueID      uuid.UUID
	ConnectionID uuid.UUID
	Provider     domain.Provider
	Kind         domain.LinkKind
	Ref          string
	Title        string
	URL          string
	CreatedAt    time.Time
}

// Repository stores connections, accepted deliveries and issue links.
type Repository interface {
	CreateConnection(ctx context.Context, c *StoredConnection) error
	ListConnections(ctx context.Context, projectID uuid.UUID) ([]domain.Connection, error)
	// DeleteConnection removes a connection of the project with its deliveries and links. Not found when the
	// connection belongs to another project or does not exist.
	DeleteConnection(ctx context.Context, projectID, id uuid.UUID) error
	// StoredConnection returns a connection by id for the webhook receiver, with its encrypted secret.
	StoredConnection(ctx context.Context, id uuid.UUID) (StoredConnection, error)
	// IssueProject returns the project of a live issue. found is false when the issue is missing or deleted.
	IssueProject(ctx context.Context, issueID uuid.UUID) (projectID uuid.UUID, found bool, err error)
	// FindIssueByKey returns the live issue with the key inside the project. Keys of other projects do not match.
	FindIssueByKey(ctx context.Context, projectID uuid.UUID, key domain.IssueKey) (issueID uuid.UUID, found bool, err error)
	// InsertDelivery records an accepted delivery. ok is false when the delivery was already recorded.
	InsertDelivery(ctx context.Context, connectionID uuid.UUID, deliveryID string, at time.Time) (ok bool, err error)
	// InsertLink stores a link. A link that already exists is left as it is.
	InsertLink(ctx context.Context, link Link) error
	// ListLinks returns the links of an issue, oldest first.
	ListLinks(ctx context.Context, issueID uuid.UUID) ([]Link, error)
}

// SecretBox seals and opens the signing secrets of connections.
type SecretBox interface {
	Seal(plain string) ([]byte, error)
	Open(sealed []byte) (string, error)
}

// Authorizer is the project permission check of the platform.
type Authorizer interface {
	Authorize(ctx context.Context, action string, actorID uuid.UUID, globalRole string, projectID uuid.UUID) error
}
