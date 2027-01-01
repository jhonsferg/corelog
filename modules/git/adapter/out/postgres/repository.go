// Package postgres stores git connections, accepted deliveries and issue links.
package postgres

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/jhonsferg/corelog/modules/git/application/port"
	"github.com/jhonsferg/corelog/modules/git/domain"
	"github.com/jhonsferg/corelog/platform/apperror"
	"github.com/jhonsferg/corelog/platform/database"
)

// Repository is the PostgreSQL adapter of port.Repository.
type Repository struct{ db *sqlx.DB }

var _ port.Repository = (*Repository)(nil)

// NewRepository returns a repository bound to db; it joins the transaction of the context when there is one.
func NewRepository(db *sqlx.DB) *Repository { return &Repository{db: db} }

func (r *Repository) ext(ctx context.Context) sqlx.ExtContext { return database.Executor(ctx, r.db) }

func internal(msg string, err error) error { return apperror.Wrap(apperror.KindInternal, msg, err) }

type connectionRow struct {
	ID        uuid.UUID  `db:"id"`
	ProjectID uuid.UUID  `db:"project_id"`
	Provider  string     `db:"provider"`
	Name      string     `db:"name"`
	CreatedBy *uuid.UUID `db:"created_by"`
	CreatedAt time.Time  `db:"created_at"`
	Secret    []byte     `db:"secret_encrypted"`
}

func (c connectionRow) stored() port.StoredConnection {
	return port.StoredConnection{SecretEncrypted: c.Secret, Connection: domain.Connection{
		ID: c.ID, ProjectID: c.ProjectID, Provider: domain.Provider(c.Provider), Name: c.Name,
		CreatedBy: c.CreatedBy, CreatedAt: c.CreatedAt,
	}}
}

// CreateConnection inserts a connection and fills its id.
func (r *Repository) CreateConnection(ctx context.Context, c *port.StoredConnection) error {
	err := sqlx.GetContext(ctx, r.ext(ctx), &c.ID, `
		INSERT INTO git_connections (project_id, provider, name, secret_encrypted, created_by, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id`,
		c.ProjectID, string(c.Provider), c.Name, c.SecretEncrypted, c.CreatedBy, c.CreatedAt)
	if err != nil {
		return internal("no se pudo guardar la conexion", err)
	}
	return nil
}

// ListConnections returns the connections of a project, oldest first. Secrets are not read.
func (r *Repository) ListConnections(ctx context.Context, projectID uuid.UUID) ([]domain.Connection, error) {
	var rows []connectionRow
	err := sqlx.SelectContext(ctx, r.ext(ctx), &rows, `
		SELECT id, project_id, provider, name, created_by, created_at
		FROM git_connections WHERE project_id = $1 ORDER BY created_at, id`, projectID)
	if err != nil {
		return nil, internal("no se pudieron listar las conexiones", err)
	}
	out := make([]domain.Connection, 0, len(rows))
	for _, row := range rows {
		out = append(out, domain.Connection{
			ID: row.ID, ProjectID: row.ProjectID, Provider: domain.Provider(row.Provider), Name: row.Name,
			CreatedBy: row.CreatedBy, CreatedAt: row.CreatedAt,
		})
	}
	return out, nil
}

// DeleteConnection removes a connection of the project; its deliveries and links go with it.
func (r *Repository) DeleteConnection(ctx context.Context, projectID, id uuid.UUID) error {
	res, err := r.ext(ctx).ExecContext(ctx, `DELETE FROM git_connections WHERE id = $1 AND project_id = $2`, id, projectID)
	if err != nil {
		return internal("no se pudo borrar la conexion", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return internal("no se pudo borrar la conexion", err)
	}
	if n == 0 {
		return domain.ErrConnectionNotFound
	}
	return nil
}

// StoredConnection returns a connection with its encrypted secret.
func (r *Repository) StoredConnection(ctx context.Context, id uuid.UUID) (port.StoredConnection, error) {
	var row connectionRow
	err := sqlx.GetContext(ctx, r.ext(ctx), &row, `
		SELECT id, project_id, provider, name, created_by, created_at, secret_encrypted
		FROM git_connections WHERE id = $1`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return port.StoredConnection{}, domain.ErrConnectionNotFound
	}
	if err != nil {
		return port.StoredConnection{}, internal("no se pudo leer la conexion", err)
	}
	return row.stored(), nil
}

// IssueProject returns the project of a live issue whose project is live too.
func (r *Repository) IssueProject(ctx context.Context, issueID uuid.UUID) (uuid.UUID, bool, error) {
	var projectID uuid.UUID
	err := sqlx.GetContext(ctx, r.ext(ctx), &projectID, `
		SELECT i.project_id FROM issues i JOIN projects p ON p.id = i.project_id
		WHERE i.id = $1 AND i.deleted_at IS NULL AND p.deleted_at IS NULL`, issueID)
	if errors.Is(err, sql.ErrNoRows) {
		return uuid.Nil, false, nil
	}
	if err != nil {
		return uuid.Nil, false, internal("no se pudo leer la incidencia", err)
	}
	return projectID, true, nil
}

// FindIssueByKey looks the key up inside one project only, so a key of another project never matches.
func (r *Repository) FindIssueByKey(ctx context.Context, projectID uuid.UUID, key domain.IssueKey) (uuid.UUID, bool, error) {
	var id uuid.UUID
	err := sqlx.GetContext(ctx, r.ext(ctx), &id, `
		SELECT i.id FROM issues i JOIN projects p ON p.id = i.project_id
		WHERE i.project_id = $1 AND p.key = $2 AND i.key_number = $3
		  AND i.deleted_at IS NULL AND p.deleted_at IS NULL`, projectID, key.ProjectKey, key.Number)
	if errors.Is(err, sql.ErrNoRows) {
		return uuid.Nil, false, nil
	}
	if err != nil {
		return uuid.Nil, false, internal("no se pudo buscar la incidencia", err)
	}
	return id, true, nil
}

// InsertDelivery records a delivery; the primary key rejects a second copy of the same delivery id.
func (r *Repository) InsertDelivery(ctx context.Context, connectionID uuid.UUID, deliveryID string, at time.Time) (bool, error) {
	res, err := r.ext(ctx).ExecContext(ctx, `
		INSERT INTO git_deliveries (connection_id, delivery_id, received_at) VALUES ($1, $2, $3)
		ON CONFLICT DO NOTHING`, connectionID, deliveryID, at)
	if err != nil {
		return false, internal("no se pudo registrar la entrega", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, internal("no se pudo registrar la entrega", err)
	}
	return n == 1, nil
}

// InsertLink stores a link; the unique key keeps one link per issue, connection, kind and reference.
func (r *Repository) InsertLink(ctx context.Context, link port.Link) error {
	_, err := r.ext(ctx).ExecContext(ctx, `
		INSERT INTO git_issue_links (issue_id, connection_id, kind, ref, title, url)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (issue_id, connection_id, kind, ref) DO NOTHING`,
		link.IssueID, link.ConnectionID, string(link.Kind), link.Ref, link.Title, link.URL)
	if err != nil {
		return internal("no se pudo guardar el enlace", err)
	}
	return nil
}

type linkRow struct {
	ID           uuid.UUID `db:"id"`
	IssueID      uuid.UUID `db:"issue_id"`
	ConnectionID uuid.UUID `db:"connection_id"`
	Provider     string    `db:"provider"`
	Kind         string    `db:"kind"`
	Ref          string    `db:"ref"`
	Title        string    `db:"title"`
	URL          string    `db:"url"`
	CreatedAt    time.Time `db:"created_at"`
}

// ListLinks returns the links of an issue, oldest first.
func (r *Repository) ListLinks(ctx context.Context, issueID uuid.UUID) ([]port.Link, error) {
	var rows []linkRow
	err := sqlx.SelectContext(ctx, r.ext(ctx), &rows, `
		SELECT l.id, l.issue_id, l.connection_id, c.provider, l.kind, l.ref, l.title, l.url, l.created_at
		FROM git_issue_links l JOIN git_connections c ON c.id = l.connection_id
		WHERE l.issue_id = $1
		ORDER BY l.created_at, l.id`, issueID)
	if err != nil {
		return nil, internal("no se pudieron listar los enlaces", err)
	}
	out := make([]port.Link, 0, len(rows))
	for _, row := range rows {
		out = append(out, port.Link{
			ID: row.ID, IssueID: row.IssueID, ConnectionID: row.ConnectionID, Provider: domain.Provider(row.Provider),
			Kind: domain.LinkKind(row.Kind), Ref: row.Ref, Title: row.Title, URL: row.URL, CreatedAt: row.CreatedAt,
		})
	}
	return out, nil
}
