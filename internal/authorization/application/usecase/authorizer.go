package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/internal/authorization/application/port"
	"github.com/jhonsferg/corelog/internal/authorization/domain"
	"github.com/jhonsferg/corelog/internal/platform/apperror"
)

// Authorizer decides whether a user can run an action on a project. The decision uses the
// permission scheme of the project (the stored one or, if none, the default) applied to the effective
// context of the user. It is the only place where an action is translated into a permission.
//
// Archived projects: only read operations and those of the list of actions
// allowed on archived ones are permitted (see domain.ArchivedAllowed). Any other write, even if the user
// has the permission, answers domain.ErrProjectArchived (409).
type Authorizer struct {
	roles   port.RoleLookup
	access  port.AccessLookup // nil when the lookup only knows explicit project roles
	schemes port.SchemeRepository
}

// NewAuthorizer uses the full context when the port implements it (AccessLookup) and, otherwise,
// only project membership (FindRole), without organization, visibility or archiving rules.
// Without schemes wired, all projects use the default scheme.
func NewAuthorizer(roles port.RoleLookup) *Authorizer {
	access, _ := roles.(port.AccessLookup)
	return &Authorizer{roles: roles, access: access}
}

// WithSchemes wires the repository of schemes edited per project.
func (a *Authorizer) WithSchemes(schemes port.SchemeRepository) *Authorizer {
	a.schemes = schemes
	return a
}

// Authorize returns nil if the action is allowed, a forbidden error if the user lacks the
// permission, or domain.ErrProjectArchived if they have it but the project is archived and the action is
// a write. globalRole is the authenticated platform role: "admin" or "user". Any other
// value is treated as "user".
func (a *Authorizer) Authorize(ctx context.Context, action port.Action, actorID uuid.UUID, globalRole string, projectID uuid.UUID) error {
	permission, ok := domain.PermissionForAction(string(action))
	if !ok {
		return forbidden()
	}
	return a.requireWith(ctx, string(action), actorID, globalRole, projectID, permission)
}

// Require is like Authorize for whoever knows the permission and not a named action. Writes
// on an archived project answer domain.ErrProjectArchived, except read ones.
func (a *Authorizer) Require(ctx context.Context, actorID uuid.UUID, globalRole string, projectID uuid.UUID, permission domain.Permission, holders ...domain.Holder) error {
	return a.requireWith(ctx, "", actorID, globalRole, projectID, permission, holders...)
}

// Can decides whether the user has the permission on the project. holders are the special holders
// of the object that the caller knows (reporter, assignee, watcher); roles and org_admin are derived
// from the user context. A write on an archived project returns false without error.
func (a *Authorizer) Can(ctx context.Context, actorID uuid.UUID, globalRole string, projectID uuid.UUID, permission domain.Permission, holders ...domain.Holder) (bool, error) {
	access, err := a.lookup(ctx, actorID, globalRole, projectID)
	if err != nil {
		return false, err
	}
	scheme, err := a.scheme(ctx, projectID)
	if err != nil {
		return false, err
	}
	specials := append(domain.SpecialHolders(access), holders...)
	allowed := domain.Allowed(scheme, permission, domain.EffectiveRole(access), specials...)
	return allowed && !domain.ArchiveBlocks(access, "", permission), nil
}

// Effective returns the effective role of the user in the project (nil if none) and the catalogue
// permissions obtained without special holders, in catalogue order. On an archived project only
// read permissions and those allowed on archived ones appear.
func (a *Authorizer) Effective(ctx context.Context, actorID uuid.UUID, globalRole string, projectID uuid.UUID) (*domain.ProjectRole, []domain.Permission, error) {
	access, err := a.lookup(ctx, actorID, globalRole, projectID)
	if err != nil {
		return nil, nil, err
	}
	scheme, err := a.scheme(ctx, projectID)
	if err != nil {
		return nil, nil, err
	}
	role := domain.EffectiveRole(access)
	specials := domain.SpecialHolders(access)
	granted := []domain.Permission{}
	for _, p := range domain.Permissions {
		if domain.Allowed(scheme, p, role, specials...) && !domain.ArchiveBlocks(access, "", p) {
			granted = append(granted, p)
		}
	}
	return role, granted, nil
}

// requireWith evaluates the decision and maps the outcome to the error contract: forbidden when the
// permission is missing, ErrProjectArchived when it is held but the archive rules block it.
func (a *Authorizer) requireWith(ctx context.Context, action string, actorID uuid.UUID, globalRole string, projectID uuid.UUID, permission domain.Permission, holders ...domain.Holder) error {
	access, err := a.lookup(ctx, actorID, globalRole, projectID)
	if err != nil {
		return err
	}
	scheme, err := a.scheme(ctx, projectID)
	if err != nil {
		return err
	}
	specials := append(domain.SpecialHolders(access), holders...)
	if !domain.Allowed(scheme, permission, domain.EffectiveRole(access), specials...) {
		return forbidden()
	}
	if domain.ArchiveBlocks(access, action, permission) {
		return domain.ErrProjectArchived
	}
	return nil
}

// scheme returns the stored scheme of the project or the default scheme if it has no rows.
func (a *Authorizer) scheme(ctx context.Context, projectID uuid.UUID) (domain.Scheme, error) {
	if a.schemes == nil {
		return domain.DefaultScheme(), nil
	}
	stored, err := a.schemes.Load(ctx, projectID)
	if err != nil {
		return domain.Scheme{}, err
	}
	if stored == nil {
		return domain.DefaultScheme(), nil
	}
	return *stored, nil
}

func (a *Authorizer) lookup(ctx context.Context, actorID uuid.UUID, globalRole string, projectID uuid.UUID) (domain.Access, error) {
	platformRole := domain.PlatformRoleUser
	if globalRole == domain.PlatformRoleAdmin {
		platformRole = domain.PlatformRoleAdmin
	}
	if a.access != nil {
		found, err := a.access.FindAccess(ctx, projectID, actorID)
		if err != nil {
			return domain.Access{}, err
		}
		found.PlatformRole = platformRole
		return found, nil
	}
	role, err := a.roles.FindRole(ctx, projectID, actorID)
	if err != nil {
		return domain.Access{}, err
	}
	return domain.Access{PlatformRole: platformRole, OrgRole: domain.OrgRoleNone, ProjectRole: role}, nil
}

func forbidden() error {
	return apperror.New(apperror.KindForbidden, "forbidden project operation")
}
