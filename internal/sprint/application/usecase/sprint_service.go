package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/internal/platform/clock"
	"github.com/jhonsferg/corelog/internal/platform/database"
	"github.com/jhonsferg/corelog/internal/platform/events"
	"github.com/jhonsferg/corelog/internal/sprint/application/port"
	"github.com/jhonsferg/corelog/internal/sprint/domain"
)

const (
	defaultVelocityLimit = 5
	maxVelocityLimit     = 20
	reportVelocityLimit  = 5
)

// Event types published by the sprint lifecycle. The notification, webhook, audit and automation modules consume them.
const (
	EventSprintStarted   = "sprint.started"
	EventSprintCompleted = "sprint.completed"
)

// SprintService implements the sprint use cases. Permissions are asked to the project
// authorizer: view the project to read and the sprint permission (or move cards) to change.
type SprintService struct {
	repo       port.Repository
	authorizer port.Authorizer
	tx         database.TxManager
	clock      clock.Clock
	pub        events.Publisher
}

func NewSprintService(repo port.Repository, authorizer port.Authorizer, tx database.TxManager, clk clock.Clock) *SprintService {
	return &SprintService{repo: repo, authorizer: authorizer, tx: tx, clock: clk}
}

// WithEvents connects the publisher of sprint events. Events are written in the transaction of the change.
// Without a publisher the service publishes nothing.
func (s *SprintService) WithEvents(pub events.Publisher) *SprintService {
	s.pub = pub
	return s
}

// publishSprint records a sprint lifecycle event with the project as scope and the sprint as aggregate.
func (s *SprintService) publishSprint(ctx context.Context, eventType string, sprint *domain.Sprint, actorID uuid.UUID, now time.Time) error {
	if s.pub == nil {
		return nil
	}
	projectID, sprintID, actor := sprint.ProjectID, sprint.ID, actorID
	return s.pub.Publish(ctx, events.Event{
		ProjectID:  &projectID,
		EntityID:   &sprintID,
		ActorID:    &actor,
		Type:       eventType,
		EntityType: "sprint",
		Payload:    map[string]any{"sprint_id": sprint.ID.String(), "name": sprint.Name},
		CreatedAt:  now,
	})
}

var _ port.Service = (*SprintService)(nil)

func (s *SprintService) Create(ctx context.Context, actorID uuid.UUID, globalRole string, projectID uuid.UUID, name, goal string, start, end *time.Time) (*domain.Sprint, error) {
	if err := s.authorizer.Authorize(ctx, port.ActionManageSprints, actorID, globalRole, projectID); err != nil {
		return nil, err
	}
	sprint, err := domain.NewSprint(s.clock.Now(), projectID, name, goal, start, end)
	if err != nil {
		return nil, err
	}
	if err := s.repo.Save(ctx, sprint); err != nil {
		return nil, err
	}
	return sprint, nil
}

func (s *SprintService) List(ctx context.Context, actorID uuid.UUID, globalRole string, projectID uuid.UUID) ([]*domain.Sprint, error) {
	if err := s.authorizer.Authorize(ctx, port.ActionViewProject, actorID, globalRole, projectID); err != nil {
		return nil, err
	}
	return s.repo.ListByProject(ctx, projectID)
}

func (s *SprintService) Get(ctx context.Context, actorID uuid.UUID, globalRole string, projectID, sprintID uuid.UUID) (*domain.Sprint, error) {
	if err := s.authorizer.Authorize(ctx, port.ActionViewProject, actorID, globalRole, projectID); err != nil {
		return nil, err
	}
	return s.findInProject(ctx, projectID, sprintID)
}

func (s *SprintService) ResolveSprintProject(ctx context.Context, sprintID uuid.UUID) (uuid.UUID, error) {
	sprint, err := s.repo.FindByID(ctx, sprintID)
	if err != nil {
		return uuid.Nil, err
	}
	return sprint.ProjectID, nil
}

// Update edits name, goal and dates. A closed sprint does not change.
func (s *SprintService) Update(ctx context.Context, actorID uuid.UUID, globalRole string, projectID, sprintID uuid.UUID, patch domain.Patch) (*domain.Sprint, error) {
	if err := s.authorizer.Authorize(ctx, port.ActionManageSprints, actorID, globalRole, projectID); err != nil {
		return nil, err
	}
	var result *domain.Sprint
	err := s.tx.InTx(ctx, func(ctx context.Context) error {
		sprint, err := s.lockInProject(ctx, projectID, sprintID)
		if err != nil {
			return err
		}
		if err := sprint.Edit(s.clock.Now(), patch); err != nil {
			return err
		}
		result = sprint
		return s.repo.Update(ctx, sprint)
	})
	return result, err
}

// Delete removes a planned sprint; its issues return to the backlog.
func (s *SprintService) Delete(ctx context.Context, actorID uuid.UUID, globalRole string, projectID, sprintID uuid.UUID) error {
	if err := s.authorizer.Authorize(ctx, port.ActionManageSprints, actorID, globalRole, projectID); err != nil {
		return err
	}
	return s.tx.InTx(ctx, func(ctx context.Context) error {
		sprint, err := s.lockInProject(ctx, projectID, sprintID)
		if err != nil {
			return err
		}
		if err := sprint.CheckDeletable(); err != nil {
			return err
		}
		return s.repo.Delete(ctx, sprint.ID)
	})
}

// Start activates a planned sprint and freezes the committed scope. A project can only have one
// active sprint: the check and the unique index of the repository make one of two concurrent starts
// win and the other receive 409.
func (s *SprintService) Start(ctx context.Context, actorID uuid.UUID, globalRole string, projectID, sprintID uuid.UUID, input port.StartInput) (*domain.Sprint, error) {
	if err := s.authorizer.Authorize(ctx, port.ActionManageSprints, actorID, globalRole, projectID); err != nil {
		return nil, err
	}
	var result *domain.Sprint
	err := s.tx.InTx(ctx, func(ctx context.Context) error {
		sprint, err := s.lockInProject(ctx, projectID, sprintID)
		if err != nil {
			return err
		}
		if sprint.Status != domain.StatusPlanned {
			return domain.ErrSprintNotPlanned
		}
		active, err := s.repo.HasActive(ctx, projectID, sprint.ID)
		if err != nil {
			return err
		}
		if active {
			return domain.ErrActiveSprintExists
		}
		members, err := s.repo.LockMembers(ctx, sprint.ID)
		if err != nil {
			return err
		}
		if len(members) == 0 && !input.Force {
			return domain.ErrSprintEmpty
		}
		now := s.clock.Now()
		if err := sprint.Start(now, domain.StartParams{Name: input.Name, Goal: input.Goal, StartDate: input.StartDate, EndDate: input.EndDate}); err != nil {
			return err
		}
		snapshot, committed := domain.Snapshot(sprint.ID, &actorID, now, members)
		sprint.CommittedPoints = &committed
		if err := s.repo.Update(ctx, sprint); err != nil {
			return err
		}
		if err := s.repo.AddEvents(ctx, snapshot); err != nil {
			return err
		}
		if err := s.publishSprint(ctx, EventSprintStarted, sprint, actorID, now); err != nil {
			return err
		}
		result = sprint
		return nil
	})
	return result, err
}

// Complete closes the sprint in one transaction: records completed and incomplete with the points of that
// moment, moves the incomplete ones to the destination and fixes the committed and completed points.
func (s *SprintService) Complete(ctx context.Context, actorID uuid.UUID, globalRole string, projectID, sprintID uuid.UUID, input port.CompleteInput) (*port.CompleteResult, error) {
	if err := s.authorizer.Authorize(ctx, port.ActionManageSprints, actorID, globalRole, projectID); err != nil {
		return nil, err
	}
	raw := input.Destination
	if raw == "" && input.Unfinished == port.UnfinishedToSprint {
		if input.TargetSprintID == nil {
			return nil, domain.ErrInvalidCloseOption
		}
		raw = "sprint:" + input.TargetSprintID.String()
	} else if raw == "" && input.Unfinished != "" && input.Unfinished != port.UnfinishedToBacklog {
		return nil, domain.ErrInvalidCloseOption
	}
	dest, err := domain.ParseDestination(raw)
	if err != nil {
		return nil, err
	}

	var result *port.CompleteResult
	err = s.tx.InTx(ctx, func(ctx context.Context) error {
		sprint, err := s.lockInProject(ctx, projectID, sprintID)
		if err != nil {
			return err
		}
		if sprint.Status != domain.StatusActive {
			return domain.ErrSprintNotActive
		}
		now := s.clock.Now()

		var target *domain.Sprint
		switch dest.Kind {
		case domain.DestinationSprint:
			if dest.SprintID == sprint.ID {
				return domain.ErrInvalidCloseOption
			}
			target, err = s.repo.FindByIDForUpdate(ctx, dest.SprintID)
			if errors.Is(err, domain.ErrSprintNotFound) || (err == nil && (target.ProjectID != projectID || target.Status != domain.StatusPlanned)) {
				return domain.ErrInvalidTargetSprint
			}
			if err != nil {
				return err
			}
		case domain.DestinationNew:
			name := input.NewSprintName
			if name == "" {
				name = domain.NextSprintName(sprint.Name)
			}
			target, err = domain.NewSprint(now, projectID, name, "", nil, nil)
			if err != nil {
				return err
			}
			if err := s.repo.Save(ctx, target); err != nil {
				return err
			}
		}

		members, err := s.repo.LockMembers(ctx, sprint.ID)
		if err != nil {
			return err
		}
		plan := domain.PlanCompletion(sprint.ID, &actorID, now, members)
		if err := sprint.Complete(now, plan.CompletedPoints); err != nil {
			return err
		}
		if err := s.repo.Update(ctx, sprint); err != nil {
			return err
		}
		if err := s.repo.AddEvents(ctx, plan.Events); err != nil {
			return err
		}
		var targetID *uuid.UUID
		if target != nil {
			targetID = &target.ID
		}
		if len(plan.Incomplete) > 0 {
			if err := s.repo.MoveIssues(ctx, plan.Incomplete, targetID); err != nil {
				return err
			}
		}
		if err := s.publishSprint(ctx, EventSprintCompleted, sprint, actorID, now); err != nil {
			return err
		}
		committed := 0.0
		if sprint.CommittedPoints != nil {
			committed = *sprint.CommittedPoints
		}
		result = &port.CompleteResult{
			Sprint: sprint, NextSprint: target, CompletedIssues: plan.Completed, MovedIssues: len(plan.Incomplete),
			CompletedPoints: plan.CompletedPoints, CommittedPoints: committed,
		}
		return nil
	})
	return result, err
}

// Report computes the sprint report from its scope history.
func (s *SprintService) Report(ctx context.Context, actorID uuid.UUID, globalRole string, projectID, sprintID uuid.UUID) (*port.SprintReport, error) {
	if err := s.authorizer.Authorize(ctx, port.ActionViewProject, actorID, globalRole, projectID); err != nil {
		return nil, err
	}
	sprint, err := s.findInProject(ctx, projectID, sprintID)
	if err != nil {
		return nil, err
	}
	report, err := s.buildReport(ctx, sprint)
	if err != nil {
		return nil, err
	}
	velocity, err := s.repo.Velocity(ctx, projectID, reportVelocityLimit)
	if err != nil {
		return nil, err
	}
	return &port.SprintReport{Report: report, Velocity: velocity}, nil
}

func (s *SprintService) buildReport(ctx context.Context, sprint *domain.Sprint) (*domain.Report, error) {
	events, err := s.repo.Events(ctx, sprint.ID)
	if err != nil {
		return nil, err
	}
	domain.SortEvents(events)
	seen := map[uuid.UUID]bool{}
	var ids []uuid.UUID
	for _, e := range events {
		if !seen[e.IssueID] {
			seen[e.IssueID] = true
			ids = append(ids, e.IssueID)
		}
	}
	categories, err := s.repo.LiveCategories(ctx, ids)
	if err != nil {
		return nil, err
	}
	timelines, err := s.repo.DoneTimelines(ctx, ids)
	if err != nil {
		return nil, err
	}
	return domain.BuildReport(sprint, events, categories, timelines, s.clock.Now()), nil
}

func (s *SprintService) ListIssues(ctx context.Context, actorID uuid.UUID, globalRole string, projectID, sprintID uuid.UUID) ([]port.IssueRef, error) {
	if err := s.authorizer.Authorize(ctx, port.ActionViewProject, actorID, globalRole, projectID); err != nil {
		return nil, err
	}
	if _, err := s.findInProject(ctx, projectID, sprintID); err != nil {
		return nil, err
	}
	return s.repo.ListIssues(ctx, sprintID)
}

// AssignIssue puts a project issue in the sprint. A closed sprint no longer changes.
func (s *SprintService) AssignIssue(ctx context.Context, actorID uuid.UUID, globalRole string, projectID, sprintID, issueID uuid.UUID) error {
	if err := s.authorizer.Authorize(ctx, port.ActionManageSprints, actorID, globalRole, projectID); err != nil {
		return err
	}
	return s.tx.InTx(ctx, func(ctx context.Context) error {
		sprint, err := s.findInProject(ctx, projectID, sprintID)
		if err != nil {
			return err
		}
		if sprint.Status == domain.StatusClosed {
			return domain.ErrSprintClosed
		}
		states, err := s.repo.LockIssues(ctx, projectID, []uuid.UUID{issueID})
		if err != nil {
			return err
		}
		if len(states) != 1 {
			return domain.ErrIssueNotInProject
		}
		return s.relocate(ctx, projectID, actorID, states, sprint)
	})
}

// RemoveIssue takes an issue out of the sprint, leaving it without sprint (backlog).
func (s *SprintService) RemoveIssue(ctx context.Context, actorID uuid.UUID, globalRole string, projectID, sprintID, issueID uuid.UUID) error {
	if err := s.authorizer.Authorize(ctx, port.ActionManageSprints, actorID, globalRole, projectID); err != nil {
		return err
	}
	return s.tx.InTx(ctx, func(ctx context.Context) error {
		sprint, err := s.findInProject(ctx, projectID, sprintID)
		if err != nil {
			return err
		}
		if sprint.Status == domain.StatusClosed {
			return domain.ErrSprintClosed
		}
		states, err := s.repo.LockIssues(ctx, projectID, []uuid.UUID{issueID})
		if err != nil {
			return err
		}
		if len(states) != 1 || states[0].SprintID == nil || *states[0].SprintID != sprintID {
			return domain.ErrIssueNotInProject
		}
		return s.relocate(ctx, projectID, actorID, states, nil)
	})
}

// relocate puts the issues in the destination sprint (nil = backlog) and records the scope events
// of the active sprints involved. Those already in the destination do not change.
func (s *SprintService) relocate(ctx context.Context, projectID, actorID uuid.UUID, states []port.IssueState, target *domain.Sprint) error {
	var targetID *uuid.UUID
	if target != nil {
		targetID = &target.ID
	}
	now := s.clock.Now()
	cache := map[uuid.UUID]*domain.Sprint{}
	var events []domain.Event
	for _, st := range states {
		if sameSprint(st.SprintID, targetID) {
			continue
		}
		var fromActive, toActive *uuid.UUID
		if st.SprintID != nil {
			from, err := s.cachedSprint(ctx, cache, *st.SprintID)
			if err != nil {
				return err
			}
			if from.Status == domain.StatusClosed {
				return domain.ErrSprintClosed
			}
			if from.Status == domain.StatusActive {
				fromActive = &from.ID
			}
		}
		if target != nil && target.Status == domain.StatusActive {
			toActive = &target.ID
		}
		leaving := domain.EventRemoved
		if target != nil {
			leaving = domain.EventMovedOut
		}
		events = append(events, domain.MoveEvents(st.ID, st.Points, st.Category, &actorID, now, fromActive, toActive, leaving)...)
		if err := s.repo.SetIssueSprint(ctx, projectID, st.ID, targetID); err != nil {
			return err
		}
	}
	return s.repo.AddEvents(ctx, events)
}

// Burndown computes, day by day, the remaining work against the ideal line that goes down to zero, from
// the scope history. In an active sprint the series reaches today.
func (s *SprintService) Burndown(ctx context.Context, actorID uuid.UUID, globalRole string, projectID, sprintID uuid.UUID) ([]port.BurndownPoint, error) {
	if err := s.authorizer.Authorize(ctx, port.ActionViewProject, actorID, globalRole, projectID); err != nil {
		return nil, err
	}
	sprint, err := s.findInProject(ctx, projectID, sprintID)
	if err != nil {
		return nil, err
	}
	if sprint.StartDate == nil || sprint.EndDate == nil {
		return nil, domain.ErrSprintWithoutDates
	}
	report, err := s.buildReport(ctx, sprint)
	if err != nil {
		return nil, err
	}
	points := make([]port.BurndownPoint, 0, len(report.Burndown))
	for _, d := range report.Burndown {
		ideal := 0.0
		if d.Ideal != nil {
			ideal = *d.Ideal
		}
		points = append(points, port.BurndownPoint{Date: d.Date, Ideal: ideal, Remaining: d.Remaining})
	}
	return points, nil
}

// Velocity returns the completed points of the project's last closed sprints.
func (s *SprintService) Velocity(ctx context.Context, actorID uuid.UUID, globalRole string, projectID uuid.UUID, limit int) ([]port.VelocityPoint, error) {
	if err := s.authorizer.Authorize(ctx, port.ActionViewProject, actorID, globalRole, projectID); err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = defaultVelocityLimit
	}
	if limit > maxVelocityLimit {
		limit = maxVelocityLimit
	}
	return s.repo.Velocity(ctx, projectID, limit)
}

// Backlog returns the project sections (active sprint, planned and backlog) with totals and epics.
func (s *SprintService) Backlog(ctx context.Context, actorID uuid.UUID, globalRole string, projectID uuid.UUID, filter port.BacklogFilter) (*port.Backlog, error) {
	if err := s.authorizer.Authorize(ctx, port.ActionViewProject, actorID, globalRole, projectID); err != nil {
		return nil, err
	}
	data, err := s.repo.Backlog(ctx, projectID, filter)
	if err != nil {
		return nil, err
	}
	bySprint := map[uuid.UUID]*port.BacklogSection{}
	var active, planned []*port.BacklogSection
	for _, sp := range data.Sprints {
		section := &port.BacklogSection{Sprint: sp, Kind: string(sp.Status), Issues: []port.BacklogIssue{}}
		bySprint[sp.ID] = section
		if sp.Status == domain.StatusActive {
			active = append(active, section)
		} else {
			planned = append(planned, section)
		}
	}
	backlog := &port.BacklogSection{Kind: "backlog", Issues: []port.BacklogIssue{}}
	for _, issue := range data.Issues {
		section := backlog
		if issue.SprintID != nil {
			if found, ok := bySprint[*issue.SprintID]; ok {
				section = found
			}
		}
		section.Issues = append(section.Issues, issue)
	}
	out := &port.Backlog{ProjectID: projectID, Epics: data.Epics, Truncated: data.Truncated}
	for _, group := range [][]*port.BacklogSection{active, planned, {backlog}} {
		for _, section := range group {
			section.Totals = totalsOf(section.Issues)
			out.Sections = append(out.Sections, *section)
		}
	}
	out.CanManageSprint = s.authorizer.Authorize(ctx, port.ActionManageSprints, actorID, globalRole, projectID) == nil
	out.CanMoveCards = s.authorizer.Authorize(ctx, port.ActionMoveCards, actorID, globalRole, projectID) == nil
	return out, nil
}

func totalsOf(issues []port.BacklogIssue) port.SectionTotals {
	t := port.SectionTotals{ByCategory: map[string]port.CategoryTotals{
		domain.CategoryTodo: {}, domain.CategoryInProgress: {}, domain.CategoryDone: {},
	}}
	for _, i := range issues {
		points := 0.0
		if i.StoryPoints != nil {
			points = *i.StoryPoints
		}
		var estimate int64
		if i.OriginalEstimateSeconds != nil {
			estimate = *i.OriginalEstimateSeconds
		}
		t.Issues++
		t.Points += points
		t.EstimateSeconds += estimate
		c := t.ByCategory[i.StatusCategory]
		c.Issues++
		c.Points += points
		c.EstimateSeconds += estimate
		t.ByCategory[i.StatusCategory] = c
	}
	return t
}

// Rank moves a set of issues to a section (sprint or backlog) before or after an anchor, in a
// single transaction that updates sprint, rank and the history of the active sprints. Reordering or moving from
// backlog to active sprint (and back) only requires moving cards; touching a planned sprint also requires
// gestionar sprints.
func (s *SprintService) Rank(ctx context.Context, actorID uuid.UUID, globalRole string, input port.RankInput) (uuid.UUID, error) {
	ids := dedupe(input.IssueIDs)
	if len(ids) == 0 {
		return uuid.Nil, domain.ErrNoIssues
	}
	if len(ids) > domain.MaxMoveIssues {
		return uuid.Nil, domain.ErrTooManyIssues
	}
	projectID := uuid.Nil
	if input.ProjectID != nil {
		projectID = *input.ProjectID
	} else {
		owners, err := s.repo.IssueProjects(ctx, ids)
		if err != nil {
			return uuid.Nil, err
		}
		for _, id := range ids {
			p, ok := owners[id]
			if !ok || (projectID != uuid.Nil && p != projectID) {
				return uuid.Nil, domain.ErrIssueNotInProject
			}
			projectID = p
		}
	}
	if err := s.authorizer.Authorize(ctx, port.ActionMoveCards, actorID, globalRole, projectID); err != nil {
		return uuid.Nil, err
	}

	err := s.tx.InTx(ctx, func(ctx context.Context) error {
		states, err := s.repo.LockIssues(ctx, projectID, ids)
		if err != nil {
			return err
		}
		if len(states) != len(ids) {
			return domain.ErrIssueNotInProject
		}
		cache := map[uuid.UUID]*domain.Sprint{}
		var target *domain.Sprint
		if input.TargetSprintID != nil {
			target, err = s.cachedSprint(ctx, cache, *input.TargetSprintID)
			if err != nil {
				return err
			}
			if target.ProjectID != projectID {
				return domain.ErrSprintNotFound
			}
			if target.Status == domain.StatusClosed {
				return domain.ErrSprintClosed
			}
		}
		needsManage := false
		for _, st := range states {
			if sameSprint(st.SprintID, input.TargetSprintID) {
				continue
			}
			if st.SprintID != nil {
				from, err := s.cachedSprint(ctx, cache, *st.SprintID)
				if err != nil {
					return err
				}
				if from.Status == domain.StatusClosed {
					return domain.ErrSprintClosed
				}
				needsManage = needsManage || from.Status == domain.StatusPlanned
			}
			needsManage = needsManage || (target != nil && target.Status == domain.StatusPlanned)
		}
		if needsManage {
			if err := s.authorizer.Authorize(ctx, port.ActionManageSprints, actorID, globalRole, projectID); err != nil {
				return err
			}
		}

		existing, err := s.repo.SectionRanks(ctx, projectID, input.TargetSprintID, ids)
		if err != nil {
			return err
		}
		pos, err := domain.PositionFor(existing, input.BeforeIssueID, input.AfterIssueID)
		if err != nil {
			return err
		}
		ranks, _ := domain.PlanSection(existing, ids, pos)

		now := s.clock.Now()
		var events []domain.Event
		byID := map[uuid.UUID]port.IssueState{}
		for _, st := range states {
			byID[st.ID] = st
		}
		for _, id := range ids {
			st := byID[id]
			if sameSprint(st.SprintID, input.TargetSprintID) {
				continue
			}
			var fromActive, toActive *uuid.UUID
			if st.SprintID != nil && cache[*st.SprintID].Status == domain.StatusActive {
				fromActive = st.SprintID
			}
			if target != nil && target.Status == domain.StatusActive {
				toActive = &target.ID
			}
			leaving := domain.EventRemoved
			if target != nil {
				leaving = domain.EventMovedOut
			}
			events = append(events, domain.MoveEvents(st.ID, st.Points, st.Category, &actorID, now, fromActive, toActive, leaving)...)
		}
		if err := s.repo.PlaceIssues(ctx, projectID, input.TargetSprintID, ranks); err != nil {
			return err
		}
		return s.repo.AddEvents(ctx, events)
	})
	return projectID, err
}

func (s *SprintService) cachedSprint(ctx context.Context, cache map[uuid.UUID]*domain.Sprint, id uuid.UUID) (*domain.Sprint, error) {
	if sp, ok := cache[id]; ok {
		return sp, nil
	}
	sp, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	cache[id] = sp
	return sp, nil
}

func sameSprint(a, b *uuid.UUID) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func dedupe(ids []uuid.UUID) []uuid.UUID {
	seen := make(map[uuid.UUID]bool, len(ids))
	out := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

// findInProject loads a sprint and checks it belongs to the project; otherwise it does not exist for the caller.
func (s *SprintService) findInProject(ctx context.Context, projectID, sprintID uuid.UUID) (*domain.Sprint, error) {
	sprint, err := s.repo.FindByID(ctx, sprintID)
	if err != nil {
		return nil, err
	}
	if sprint.ProjectID != projectID {
		return nil, domain.ErrSprintNotFound
	}
	return sprint, nil
}

func (s *SprintService) lockInProject(ctx context.Context, projectID, sprintID uuid.UUID) (*domain.Sprint, error) {
	sprint, err := s.repo.FindByIDForUpdate(ctx, sprintID)
	if err != nil {
		return nil, err
	}
	if sprint.ProjectID != projectID {
		return nil, domain.ErrSprintNotFound
	}
	return sprint, nil
}
