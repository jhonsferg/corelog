package app

import (
	"context"

	"github.com/google/uuid"

	authport "github.com/jhonsferg/corelog/modules/authorization/application/port"
	authusecase "github.com/jhonsferg/corelog/modules/authorization/application/usecase"
	boardport "github.com/jhonsferg/corelog/modules/board/application/port"
	issueport "github.com/jhonsferg/corelog/modules/issue/application/port"
	projectport "github.com/jhonsferg/corelog/modules/project/application/port"
)

// projectAuthorizerAdapter adapts the authorization use case to the ProjectAuthorizer port declared
// by the issue and project modules. It lives in the composition root, the only place that knows both hexagons.
type projectAuthorizerAdapter struct {
	authorizer *authusecase.Authorizer
}

var (
	_ issueport.ProjectAuthorizer   = projectAuthorizerAdapter{}
	_ projectport.ProjectAuthorizer = projectAuthorizerAdapter{}
	_ boardport.Authorizer          = projectAuthorizerAdapter{}
)

func (a projectAuthorizerAdapter) Authorize(ctx context.Context, action string, actorID uuid.UUID, globalRole string, projectID uuid.UUID) error {
	return a.authorizer.Authorize(ctx, authport.Action(action), actorID, globalRole, projectID)
}
