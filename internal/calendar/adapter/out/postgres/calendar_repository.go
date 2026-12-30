package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/jhonsferg/corelog/internal/calendar/application/port"
	"github.com/jhonsferg/corelog/internal/platform/apperror"
)

// CalendarRepository reads sprint and issue milestones. It is read only: it keeps no state of its own.
// querier is what the repository needs of the database handle; *sqlx.DB satisfies it.
type querier interface {
	GetContext(ctx context.Context, dest any, query string, args ...any) error
	SelectContext(ctx context.Context, dest any, query string, args ...any) error
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	BeginTxx(ctx context.Context, opts *sql.TxOptions) (*sqlx.Tx, error)
}

type CalendarRepository struct {
	db querier
}

func NewCalendarRepository(db *sqlx.DB) *CalendarRepository {
	return &CalendarRepository{db: db}
}

var _ port.Repository = (*CalendarRepository)(nil)

type eventRow struct {
	Kind     string    `db:"kind"`
	SourceID uuid.UUID `db:"source_id"`
	Title    string    `db:"title"`
	Day      time.Time `db:"day"`
}

// Events combines sprint start and end with issue due dates. Dates are compared
// as date so that the server time zone does not move an event to another day.
func (r *CalendarRepository) Events(ctx context.Context, projectID uuid.UUID, from, to time.Time) ([]port.Event, error) {
	const query = `
		SELECT 'sprint_start' AS kind, id AS source_id, name AS title, start_date AS day
		FROM sprints
		WHERE project_id = $1 AND deleted_at IS NULL AND start_date BETWEEN $2::date AND $3::date
		  AND EXISTS (SELECT 1 FROM projects p WHERE p.id = $1 AND p.deleted_at IS NULL)
		UNION ALL
		SELECT 'sprint_end', id, name, end_date
		FROM sprints
		WHERE project_id = $1 AND deleted_at IS NULL AND end_date BETWEEN $2::date AND $3::date
		  AND EXISTS (SELECT 1 FROM projects p WHERE p.id = $1 AND p.deleted_at IS NULL)
		UNION ALL
		SELECT 'issue_due', id, summary, (due_date)::date
		FROM issues
		WHERE project_id = $1 AND (due_date)::date BETWEEN $2::date AND $3::date AND deleted_at IS NULL
		  AND EXISTS (SELECT 1 FROM projects p WHERE p.id = $1 AND p.deleted_at IS NULL)
		ORDER BY day, kind, title`

	var rows []eventRow
	if err := r.db.SelectContext(ctx, &rows, query, projectID, from.Format("2006-01-02"), to.Format("2006-01-02")); err != nil {
		return nil, apperror.Wrap(apperror.KindInternal, "failed to read calendar events", err)
	}
	events := make([]port.Event, 0, len(rows))
	for _, row := range rows {
		events = append(events, port.Event{
			Kind: row.Kind, Date: row.Day, Title: row.Title, SourceID: row.SourceID,
			Link: linkFor(row.Kind, projectID, row.SourceID),
		})
	}
	return events, nil
}

// linkFor returns the screen where the milestone is shown.
func linkFor(kind string, projectID, sourceID uuid.UUID) string {
	if kind == "issue_due" {
		return fmt.Sprintf("/issues/%s", sourceID)
	}
	return fmt.Sprintf("/projects/%s/sprints", projectID)
}
