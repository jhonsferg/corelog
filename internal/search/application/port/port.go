package port

import (
	"context"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/internal/search/domain"
)

// Index looks up projects and issues visible to the actor. A global administrator sees everything;
// the rest only the projects they are members of (ADR-009: LIKE behind this port).
type Index interface {
	Search(ctx context.Context, actorID uuid.UUID, admin bool, query string, limit int) ([]domain.Hit, error)
}

// Service is the global search use case.
type Service interface {
	Search(ctx context.Context, actorID uuid.UUID, globalRole string, query string, limit int) ([]domain.Hit, error)
}
