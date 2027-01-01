package usecase

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/modules/issue/application/port"
	"github.com/jhonsferg/corelog/modules/issue/domain"
	"github.com/jhonsferg/corelog/platform/apperror"
	"github.com/jhonsferg/corelog/platform/clock"
	"github.com/jhonsferg/corelog/platform/database"
	"github.com/jhonsferg/corelog/platform/events"
)

// noTxManager runs fn without a transaction. It is the default of the service; the composition root
// injects the real TxManager with WithTxManager.
type noTxManager struct{}

func (noTxManager) InTx(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}

type IssueService struct {
	tx            database.TxManager
	backlog       port.BacklogRepository
	notifier      port.Notifier
	repo          port.Repository
	directory     port.UserDirectory
	collaboration port.CollaborationRepository
	issueLinks    port.IssueLinkRepository
	projectRoles  port.ProjectRoleResolver
	watchers      port.IssueWatcherRepository
	assigneeWatch port.AssigneeWatcherRepository
	claims        port.AssigneeClaimRepository
	savedFilters  port.SavedFilterRepository
	authorizer    port.ProjectAuthorizer
	catalog       port.IssueCatalog
	customScope   port.CustomFieldScopeReader
	browse        port.ProjectBrowseChecker

	clock          clock.Clock
	events         events.Publisher
	perms          port.IssuePermissionChecker
	transitions    port.TransitionProvider
	requiredFields port.RequiredFieldReader
	defaults       port.ProjectDefaults
	viewReader     port.ViewReader
	hierarchy      port.HierarchyReader
	lifecycle      port.IssueLifecycle
	activityBatch  port.ActivityBatchWriter
	votes          port.VoteRepository
	children       port.ChildReader
	ops            *operationDeps
	feed           port.ActivityFeedReader
	labels         port.IssueLabelRepository
	engine         port.WorkflowEngine
	versionLinks   port.VersionLinkRepository
	transitionRepo port.TransitionRepository
}

func NewIssueService(repo port.Repository, directory port.UserDirectory, repositories ...any) *IssueService {
	var collaboration port.CollaborationRepository
	var issueLinks port.IssueLinkRepository
	var projectRoles port.ProjectRoleResolver
	var authorizer port.ProjectAuthorizer
	var watchers port.IssueWatcherRepository
	var assigneeWatch port.AssigneeWatcherRepository
	var savedFilters port.SavedFilterRepository
	var backlog port.BacklogRepository
	for _, repository := range repositories {
		if typed, ok := repository.(port.ProjectAuthorizer); ok {
			authorizer = typed
		}
		// The backlog goes outside the switch: a repository can satisfy an earlier case and the switch stops.
		if typed, ok := repository.(port.BacklogRepository); ok {
			backlog = typed
		}
		switch typed := repository.(type) {
		case port.CollaborationRepository:
			collaboration = typed
		case port.IssueLinkRepository:
			issueLinks = typed
		case port.ProjectRoleResolver:
			projectRoles = typed
		case port.IssueWatcherRepository:
			watchers = typed
		case port.AssigneeWatcherRepository:
			assigneeWatch = typed
		case port.SavedFilterRepository:
			savedFilters = typed
		}
	}
	service := &IssueService{tx: noTxManager{}, clock: clock.RealClock{}, repo: repo, directory: directory, collaboration: collaboration, issueLinks: issueLinks, projectRoles: projectRoles, authorizer: authorizer, watchers: watchers, assigneeWatch: assigneeWatch, savedFilters: savedFilters, backlog: backlog}
	// The optional ports may be implemented by the repository or by any of the other adapters.
	for _, candidate := range append([]any{repo}, repositories...) {
		if typed, ok := candidate.(port.ViewReader); ok {
			service.viewReader = typed
		}
		if typed, ok := candidate.(port.HierarchyReader); ok {
			service.hierarchy = typed
		}
		if typed, ok := candidate.(port.IssueLifecycle); ok {
			service.lifecycle = typed
		}
		if typed, ok := candidate.(port.ProjectDefaults); ok {
			service.defaults = typed
		}
		if typed, ok := candidate.(port.ActivityBatchWriter); ok {
			service.activityBatch = typed
		}
		if typed, ok := candidate.(port.VoteRepository); ok {
			service.votes = typed
		}
		if typed, ok := candidate.(port.ChildReader); ok {
			service.children = typed
		}
		if typed, ok := candidate.(port.AssigneeClaimRepository); ok {
			service.claims = typed
		}
	}
	return service
}

var _ port.Service = (*IssueService)(nil)

// WithTxManager sets the transaction manager of the multiple writes (assign and unassign).
// Without it, the writes run without a transaction.
func (s *IssueService) WithTxManager(tx database.TxManager) *IssueService {
	if tx == nil {
		tx = noTxManager{}
	}
	s.tx = tx
	return s
}

// WithCatalog sets the catalogue reader. Without it, issues use only the legacy values.
func (s *IssueService) WithCatalog(catalog port.IssueCatalog) *IssueService {
	s.catalog = catalog
	return s
}

func (s *IssueService) Create(ctx context.Context, in port.CreateInput) (*domain.Issue, error) {
	priority := in.Priority
	if priority == "" {
		// The catalog default replaces this placeholder below; without a catalog it is the legacy default.
		priority = domain.PriorityMedium
	}
	issue, err := domain.NewIssue(in.Summary, in.Description, priority, in.ReporterID)
	if err != nil {
		return nil, err
	}
	if issue.Summary, err = domain.NormalizeSummary(issue.Summary); err != nil {
		return nil, err
	}
	if issue.Description, err = domain.NormalizeDescription(issue.Description); err != nil {
		return nil, err
	}
	issue.ProjectID = domain.DefaultProjectID
	if in.ProjectID != nil {
		issue.ProjectID = *in.ProjectID
	}
	if err := s.requireIssueCreate(ctx, issue.ProjectID, in.ReporterID, in.GlobalRole); err != nil {
		return nil, err
	}
	if s.catalog != nil {
		if err := s.applyCreateCatalog(ctx, issue, in); err != nil {
			return nil, err
		}
	} else if in.IssueType != "" {
		if err := issue.UpdateMetadata(in.IssueType, in.ParentID, in.DueDate, in.StoryPoints); err != nil {
			return nil, err
		}
	}
	if err := s.applyCustom(ctx, issue, true, uuid.Nil, in.Custom); err != nil {
		return nil, err
	}
	return s.finishCreate(ctx, issue, in)
}

// ResolveKey resolves a human key among the issues the actor can see. One visible candidate is returned,
// none is not found and several are ambiguous. A project the actor cannot view counts as missing.
func (s *IssueService) ResolveKey(ctx context.Context, actorID uuid.UUID, globalRole string, orgID uuid.UUID, ref string) (uuid.UUID, error) {
	projectKey, number, ok := domain.ParseKey(ref)
	if !ok {
		return uuid.Nil, domain.ErrInvalidIssueRef
	}
	candidates, err := s.repo.FindKeyCandidates(ctx, projectKey, number, orgID, actorID, globalRole == "admin")
	if err != nil {
		return uuid.Nil, err
	}
	if len(candidates) == 0 {
		candidates, err = s.aliasCandidates(ctx, projectKey, number, orgID)
		if err != nil {
			return uuid.Nil, err
		}
	}
	var visible []*domain.Issue
	for _, candidate := range candidates {
		err := s.requireIssueView(ctx, candidate.ProjectID, actorID, globalRole)
		switch {
		case err == nil:
			visible = append(visible, candidate)
		case apperror.KindOf(err) == apperror.KindInternal:
			return uuid.Nil, err
		}
	}
	switch len(visible) {
	case 0:
		return uuid.Nil, domain.ErrIssueNotFound
	case 1:
		return visible[0].ID, nil
	default:
		return uuid.Nil, domain.ErrKeyAmbiguous
	}
}

func (s *IssueService) Get(ctx context.Context, id, actorID uuid.UUID, globalRole string) (*domain.Issue, error) {
	issue, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := s.requireIssueView(ctx, issue.ProjectID, actorID, globalRole); err != nil {
		return nil, err
	}
	if err := s.attachLinks(ctx, issue); err != nil {
		return nil, err
	}
	return issue, nil
}

func (s *IssueService) AuthorizeIssueEdit(ctx context.Context, id, actorID uuid.UUID, globalRole string) error {
	issue, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	return s.requireIssueEdit(ctx, issue.ProjectID, actorID, globalRole)
}

func (s *IssueService) GetWatcherState(ctx context.Context, issueID, actorID uuid.UUID, globalRole string) (port.WatcherState, error) {
	if s.watchers == nil {
		return port.WatcherState{}, apperror.New(apperror.KindInternal, "watcher repository is unavailable")
	}
	issue, err := s.repo.FindByID(ctx, issueID)
	if err != nil {
		return port.WatcherState{}, err
	}
	if err := s.requireIssueView(ctx, issue.ProjectID, actorID, globalRole); err != nil {
		return port.WatcherState{}, err
	}
	return s.watchers.State(ctx, issueID, actorID)
}

func (s *IssueService) WatchIssue(ctx context.Context, issueID, actorID uuid.UUID, globalRole string) (port.WatcherState, error) {
	if s.watchers == nil {
		return port.WatcherState{}, apperror.New(apperror.KindInternal, "watcher repository is unavailable")
	}
	issue, err := s.repo.FindByID(ctx, issueID)
	if err != nil {
		return port.WatcherState{}, err
	}
	if err := s.requireIssueView(ctx, issue.ProjectID, actorID, globalRole); err != nil {
		return port.WatcherState{}, err
	}
	if err := s.watchers.Add(ctx, issueID, actorID); err != nil {
		return port.WatcherState{}, err
	}
	return s.watchers.State(ctx, issueID, actorID)
}

func (s *IssueService) UnwatchIssue(ctx context.Context, issueID, actorID uuid.UUID, globalRole string) (port.WatcherState, error) {
	if s.watchers == nil {
		return port.WatcherState{}, apperror.New(apperror.KindInternal, "watcher repository is unavailable")
	}
	issue, err := s.repo.FindByID(ctx, issueID)
	if err != nil {
		return port.WatcherState{}, err
	}
	if err := s.requireIssueView(ctx, issue.ProjectID, actorID, globalRole); err != nil {
		return port.WatcherState{}, err
	}
	if err := s.watchers.Remove(ctx, issueID, actorID); err != nil {
		return port.WatcherState{}, err
	}
	return s.watchers.State(ctx, issueID, actorID)
}

func (s *IssueService) CreateSavedFilter(ctx context.Context, ownerID uuid.UUID, name string, criteria domain.SavedFilterCriteria) (*domain.SavedFilter, error) {
	if s.savedFilters == nil {
		return nil, apperror.New(apperror.KindInternal, "saved filter repository is unavailable")
	}
	filter, err := domain.NewSavedFilter(ownerID, name, criteria)
	if err != nil {
		return nil, err
	}
	if err := s.savedFilters.SaveSavedFilter(ctx, filter); err != nil {
		return nil, err
	}
	return filter, nil
}

func (s *IssueService) ListSavedFilters(ctx context.Context, ownerID uuid.UUID) ([]*domain.SavedFilter, error) {
	if s.savedFilters == nil {
		return nil, apperror.New(apperror.KindInternal, "saved filter repository is unavailable")
	}
	return s.savedFilters.ListSavedFilters(ctx, ownerID)
}

func (s *IssueService) DeleteSavedFilter(ctx context.Context, ownerID, filterID uuid.UUID) error {
	if s.savedFilters == nil {
		return apperror.New(apperror.KindInternal, "saved filter repository is unavailable")
	}
	return s.savedFilters.DeleteSavedFilter(ctx, ownerID, filterID)
}

func (s *IssueService) List(ctx context.Context, actorID uuid.UUID, globalRole string, filter port.ListFilter) (port.ListResult, error) {
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.PageSize <= 0 || filter.PageSize > 100 {
		filter.PageSize = 20
	}
	empty := port.ListResult{Items: []*domain.Issue{}, Page: filter.Page, PageSize: filter.PageSize}
	if globalRole != "admin" {
		if s.projectRoles == nil {
			return empty, nil
		}
		projectIDs, err := s.projectRoles.ListProjectIDs(ctx, actorID)
		if err != nil {
			return port.ListResult{}, err
		}
		if len(projectIDs) == 0 {
			return empty, nil
		}
		filter.ProjectIDs = projectIDs
	}
	items, err := s.repo.FindAll(ctx, filter)
	if err != nil {
		return port.ListResult{}, err
	}
	if err := s.attachLinks(ctx, items...); err != nil {
		return port.ListResult{}, err
	}
	total, err := s.repo.Count(ctx, filter)
	if err != nil {
		return port.ListResult{}, err
	}
	return port.ListResult{Items: items, Total: total, Page: filter.Page, PageSize: filter.PageSize}, nil
}

// UserNames returns the visible name of each given user.
func (s *IssueService) UserNames(ctx context.Context, userIDs []uuid.UUID) (map[uuid.UUID]string, error) {
	if len(userIDs) == 0 {
		return map[uuid.UUID]string{}, nil
	}
	return s.directory.NamesOf(ctx, userIDs)
}

func (s *IssueService) Assign(ctx context.Context, id, assignerID, assigneeID uuid.UUID, globalRole string) (*domain.Issue, error) {
	issue, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := s.requireIssueEdit(ctx, issue.ProjectID, assignerID, globalRole); err != nil {
		return nil, err
	}

	sameTeam, err := s.directory.SharesTeam(ctx, assignerID, assigneeID)
	if err != nil {
		return nil, err
	}
	if !sameTeam {
		return nil, domain.ErrCrossTeamAssignment
	}

	previous := issue.AssigneeID
	if err := issue.AssignTo(assigneeID); err != nil {
		return nil, err
	}

	// Assignment, watching and history are one unit: if the history fails, the assignment is rolled back.
	err = s.tx.InTx(ctx, func(ctx context.Context) error {
		if s.assigneeWatch != nil {
			if err := s.assigneeWatch.UpdateAndWatchAssignee(ctx, issue, assigneeID); err != nil {
				return err
			}
		} else {
			if err := s.repo.Update(ctx, issue); err != nil {
				return err
			}
			if s.watchers != nil {
				if err := s.watchers.Add(ctx, id, assigneeID); err != nil {
					return err
				}
			}
		}
		return s.recordAssigneeChange(ctx, id, assignerID, previous, &assigneeID)
	})
	if err != nil {
		return nil, err
	}

	s.notifyAssignment(ctx, issue, assignerID, assigneeID)
	return issue, nil
}

// Unassign removes the assignee with the same permission as assigning (edit_issue). If the issue no
// longer has an assignee, it returns the current state without writing anything: the operation is idempotent.
// The unassignment and its history entry are written in one transaction.
func (s *IssueService) Unassign(ctx context.Context, id, actorID uuid.UUID, globalRole string) (*domain.Issue, error) {
	issue, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := s.requireIssueEdit(ctx, issue.ProjectID, actorID, globalRole); err != nil {
		return nil, err
	}
	if issue.AssigneeID == nil {
		return issue, nil
	}

	previous := *issue.AssigneeID
	issue.ClearAssignee()
	err = s.tx.InTx(ctx, func(ctx context.Context) error {
		if err := s.repo.Update(ctx, issue); err != nil {
			return err
		}
		return s.recordAssigneeChange(ctx, id, actorID, &previous, nil)
	})
	if err != nil {
		return nil, err
	}
	return issue, nil
}

// Claim assigns the issue to the actor if nobody is assigned yet. It needs the same permission as assigning
// (edit_issue). Claiming an issue the actor already holds returns it unchanged; an issue held by someone else
// is a conflict. The assignment is one conditional write: the history entry and the watch share its transaction.
// Assign notifies the assignee only when someone else assigns, so a claim never notifies anyone.
func (s *IssueService) Claim(ctx context.Context, id, actorID uuid.UUID, globalRole string) (*domain.Issue, error) {
	issue, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := s.requireIssueEdit(ctx, issue.ProjectID, actorID, globalRole); err != nil {
		return nil, err
	}
	if s.claims == nil {
		return nil, apperror.New(apperror.KindInternal, "claiming issues is not configured")
	}
	if issue.AssigneeID != nil {
		return s.claimOutcome(ctx, id, actorID, issue)
	}

	claimed := false
	err = s.tx.InTx(ctx, func(ctx context.Context) error {
		ok, err := s.claims.ClaimIssue(ctx, id, actorID)
		if err != nil || !ok {
			return err
		}
		claimed = true
		if s.watchers != nil {
			if err := s.watchers.Add(ctx, id, actorID); err != nil {
				return err
			}
		}
		return s.recordAssigneeChange(ctx, id, actorID, nil, &actorID)
	})
	if err != nil {
		return nil, err
	}
	if !claimed {
		// Someone else won the race between the read and the write: report the state they left.
		return s.claimOutcome(ctx, id, actorID, nil)
	}
	if err := issue.AssignTo(actorID); err != nil {
		return nil, err
	}
	return issue, nil
}

// claimOutcome answers a claim that did not write: the actor already holds the issue (idempotent success),
// or it is held by someone else (conflict). A nil issue means it must be read again.
func (s *IssueService) claimOutcome(ctx context.Context, id, actorID uuid.UUID, issue *domain.Issue) (*domain.Issue, error) {
	if issue == nil {
		current, err := s.repo.FindByID(ctx, id)
		if err != nil {
			return nil, err
		}
		issue = current
	}
	if issue.AssigneeID != nil && *issue.AssigneeID == actorID {
		return issue, nil
	}
	return nil, domain.ErrAlreadyAssigned
}

// recordAssigneeChange stores the history entry of an assignee change. It writes nothing if
// the person does not change or there is no collaboration repository.
func (s *IssueService) recordAssigneeChange(ctx context.Context, issueID, actorID uuid.UUID, previous, next *uuid.UUID) error {
	if s.collaboration == nil || sameAssignee(previous, next) {
		return nil
	}
	return s.collaboration.SaveActivity(ctx, domain.NewAssigneeActivity(issueID, actorID, previous, next))
}

func sameAssignee(a, b *uuid.UUID) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

// UpdateMetadata is the legacy full-replace of type, parent, due date and story points. It runs through Patch,
// so it gets hierarchy rules, change tracking and the stale-free write of every other update.
func (s *IssueService) UpdateMetadata(ctx context.Context, id, actorID uuid.UUID, globalRole string, input port.UpdateMetadataInput) (*domain.Issue, error) {
	patch := port.PatchInput{
		ParentID:    optionalField(input.ParentID),
		DueDate:     optionalField(input.DueDate),
		StoryPoints: optionalField(input.StoryPoints),
	}
	setLegacyType(&patch, input.IssueType, input.IssueTypeID)
	result, err := s.Patch(ctx, id, actorID, globalRole, patch)
	if err != nil {
		return nil, err
	}
	return result.Issue, nil
}

// UpdateDetails is the legacy full-replace of the editable fields. It runs through Patch.
func (s *IssueService) UpdateDetails(ctx context.Context, id, actorID uuid.UUID, globalRole string, input port.UpdateDetailsInput) (*domain.Issue, error) {
	patch := port.PatchInput{
		Summary:     port.Some(input.Summary),
		Description: port.Some(input.Description),
		ParentID:    optionalField(input.ParentID),
		DueDate:     optionalField(input.DueDate),
		StoryPoints: optionalField(input.StoryPoints),
		Custom:      input.Custom,
	}
	if input.PriorityID != nil {
		patch.PriorityID = port.Some(*input.PriorityID)
	} else if input.Priority != "" {
		patch.Priority = port.Some(input.Priority)
	}
	setLegacyType(&patch, input.IssueType, input.IssueTypeID)
	result, err := s.Patch(ctx, id, actorID, globalRole, patch)
	if err != nil {
		return nil, err
	}
	return result.Issue, nil
}

// optionalField turns a legacy optional value into a set field: an absent value clears the field.
func optionalField[T any](v *T) port.Field[T] {
	return port.Field[T]{Set: true, Value: v}
}

func setLegacyType(patch *port.PatchInput, legacy domain.IssueType, id *uuid.UUID) {
	switch {
	case id != nil:
		patch.IssueTypeID = port.Some(*id)
	case legacy != "":
		patch.IssueType = port.Some(legacy)
	}
}

func (s *IssueService) ListActivities(ctx context.Context, issueID, actorID uuid.UUID, globalRole string) ([]*domain.Activity, error) {
	issue, err := s.repo.FindByID(ctx, issueID)
	if err != nil {
		return nil, err
	}
	if err := s.requireIssueView(ctx, issue.ProjectID, actorID, globalRole); err != nil {
		return nil, err
	}
	if s.collaboration == nil {
		return []*domain.Activity{}, nil
	}
	return s.collaboration.FindActivities(ctx, issueID)
}

func (s *IssueService) UpdateRank(ctx context.Context, id, actorID uuid.UUID, globalRole, rank string) (*domain.Issue, error) {
	issue, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := s.requireIssueEdit(ctx, issue.ProjectID, actorID, globalRole); err != nil {
		return nil, err
	}
	if err := issue.UpdateRank(rank); err != nil {
		return nil, err
	}
	if err := s.repo.Update(ctx, issue); err != nil {
		return nil, err
	}
	return issue, nil
}

func (s *IssueService) requireIssueEdit(ctx context.Context, projectID, actorID uuid.UUID, globalRole string) error {
	return s.authorize(ctx, "edit_issue", projectID, actorID, globalRole)
}

func (s *IssueService) requireIssueView(ctx context.Context, projectID, actorID uuid.UUID, globalRole string) error {
	return s.authorize(ctx, "view_project", projectID, actorID, globalRole)
}

func (s *IssueService) requireIssueCreate(ctx context.Context, projectID, actorID uuid.UUID, globalRole string) error {
	return s.authorize(ctx, "create_issue", projectID, actorID, globalRole)
}

// authorize delegates the access decision to the project authorizer. Without an authorizer it denies.
func (s *IssueService) authorize(ctx context.Context, action string, projectID, actorID uuid.UUID, globalRole string) error {
	if s.authorizer == nil {
		return apperror.New(apperror.KindForbidden, "forbidden project operation")
	}
	return s.authorizer.Authorize(ctx, action, actorID, globalRole, projectID)
}

// transitionRole returns the role with which the workflow evaluates a transition: global admin, or the role
// of the actor in the project (ADR-003). A non-member gets an empty string, which the workflow never allows.
func (s *IssueService) transitionRole(ctx context.Context, projectID, actorID uuid.UUID, globalRole string) (string, error) {
	if globalRole == "admin" {
		return "admin", nil
	}
	if s.projectRoles == nil {
		return "", nil
	}
	role, err := s.projectRoles.FindRole(ctx, projectID, actorID)
	if err != nil {
		return "", err
	}
	if role == nil {
		return "", nil
	}
	return *role, nil
}

// Backlog returns the project issues in rank order. Whoever can see the project can read it.
func (s *IssueService) Backlog(ctx context.Context, actorID uuid.UUID, globalRole string, projectID uuid.UUID) ([]*domain.Issue, error) {
	if err := s.requireIssueView(ctx, projectID, actorID, globalRole); err != nil {
		return nil, err
	}
	if s.backlog == nil {
		return nil, apperror.New(apperror.KindInternal, "backlog is not available")
	}
	return s.backlog.ListBacklog(ctx, projectID)
}

// MoveInBacklog places an issue at a backlog position (move_cards permission). It renumbers the rank of
// all project issues with the list order, so the order stays explicit and stable.
func (s *IssueService) MoveInBacklog(ctx context.Context, actorID uuid.UUID, globalRole string, projectID, issueID uuid.UUID, position int) ([]*domain.Issue, error) {
	if err := s.authorize(ctx, port.ActionMoveCards, projectID, actorID, globalRole); err != nil {
		return nil, err
	}
	if s.backlog == nil {
		return nil, apperror.New(apperror.KindInternal, "backlog is not available")
	}
	items, err := s.backlog.ListBacklog(ctx, projectID)
	if err != nil {
		return nil, err
	}
	from := -1
	for i, item := range items {
		if item.ID == issueID {
			from = i
		}
	}
	if from < 0 {
		return nil, domain.ErrIssueNotFound
	}
	if position < 0 || position >= len(items) {
		return nil, apperror.New(apperror.KindValidation, "invalid backlog position")
	}

	moved := items[from]
	rest := make([]*domain.Issue, 0, len(items)-1)
	for i, item := range items {
		if i != from {
			rest = append(rest, item)
		}
	}
	reordered := make([]*domain.Issue, 0, len(items))
	reordered = append(reordered, rest[:position]...)
	reordered = append(reordered, moved)
	reordered = append(reordered, rest[position:]...)

	ranks := make(map[uuid.UUID]string)
	for i, item := range reordered {
		rank := fmt.Sprintf("%06d", i+1)
		if item.Rank != rank {
			ranks[item.ID] = rank
		}
	}
	if len(ranks) > 0 {
		if err := s.backlog.SaveRanks(ctx, projectID, ranks); err != nil {
			return nil, err
		}
	}
	for _, item := range reordered {
		if rank, ok := ranks[item.ID]; ok {
			if err := item.UpdateRank(rank); err != nil {
				return nil, err
			}
		}
	}
	return reordered, nil
}

// WithNotifier wires the in-app notice on assignment. Without a notifier, assigning does not notify.
func (s *IssueService) WithNotifier(notifier port.Notifier) *IssueService {
	s.notifier = notifier
	return s
}

// notifyAssignment notifies the assignee. It is best effort: a notification failure does not undo the assignment.
func (s *IssueService) notifyAssignment(ctx context.Context, issue *domain.Issue, assignerID, assigneeID uuid.UUID) {
	if s.notifier == nil || assignerID == assigneeID {
		return
	}
	_ = s.notifier.Notify(ctx, assigneeID, "issue_assigned", "Te asignaron la incidencia: "+issue.Summary, "/issues/"+issue.ID.String())
}
