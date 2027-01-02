package projects

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// ErrProjectArchived is returned when a caller attempts to start or continue
// active chat threads inside an archived project.
var ErrProjectArchived = errors.New("project is archived; unarchive before starting new threads")

// Thread represents a durable conversational thread scoped to a Project.
type Thread struct {
	ID        string    `json:"id"`
	ProjectID string    `json:"project_id"`
	TenantID  string    `json:"tenant_id"`
	SessionID string    `json:"session_id"`
	Title     string    `json:"title"`
	Status    string    `json:"status"`
	CreatedBy string    `json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CreateThreadInput configures a new durable thread within a Project.
type CreateThreadInput struct {
	Title     string `json:"title,omitempty"`
	SessionID string `json:"session_id,omitempty"`
}

const selectThreadCols = `SELECT id, project_id, tenant_id, session_id, title, status, created_by, created_at, updated_at`

func normalizeThreadTitle(raw string) string {
	trimmed := strings.Join(strings.Fields(strings.TrimSpace(raw)), " ")
	if trimmed == "" {
		return "New thread"
	}
	if len(trimmed) > 180 {
		return trimmed[:180]
	}
	return trimmed
}

// ListThreads returns durable threads for a tenant-owned project, newest first.
func (s *Store) ListThreads(ctx context.Context, tenantID, projectID string, limit int) ([]Thread, error) {
	if _, err := uuid.Parse(strings.TrimSpace(projectID)); err != nil {
		return nil, fmt.Errorf("%w: project id must be a valid UUID", ErrInvalidInput)
	}
	tx, validatedTenant, err := s.beginTenantTx(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	// Verify caller owns the parent project before exposing thread list.
	if _, err := scanProjectRow(tx.QueryRowContext(ctx, selectProjectCols+` FROM projects WHERE id = $1 AND tenant_id = $2`, strings.TrimSpace(projectID), validatedTenant)); err != nil {
		return nil, err
	}

	if limit <= 0 || limit > 100 {
		limit = 30
	}
	rows, err := tx.QueryContext(ctx, selectThreadCols+`
		FROM project_threads
		WHERE project_id = $1 AND tenant_id = $2 AND status <> 'archived'
		ORDER BY updated_at DESC, created_at DESC
		LIMIT $3
	`, strings.TrimSpace(projectID), validatedTenant, limit)
	if err != nil {
		return nil, fmt.Errorf("projects: list threads: %w", err)
	}
	defer rows.Close()

	out := make([]Thread, 0)
	for rows.Next() {
		var th Thread
		if scanErr := rows.Scan(
			&th.ID, &th.ProjectID, &th.TenantID, &th.SessionID, &th.Title,
			&th.Status, &th.CreatedBy, &th.CreatedAt, &th.UpdatedAt,
		); scanErr != nil {
			return nil, fmt.Errorf("projects: scan thread: %w", scanErr)
		}
		out = append(out, th)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("projects: commit list threads tx: %w", err)
	}
	return out, nil
}

// EnsureThread creates or touches a durable project thread for (project_id, session_id).
// Fails closed if the project does not belong to tenantID or is archived.
func (s *Store) EnsureThread(ctx context.Context, tenantID, projectID, createdBy string, input CreateThreadInput) (*Thread, error) {
	if _, err := uuid.Parse(strings.TrimSpace(projectID)); err != nil {
		return nil, fmt.Errorf("%w: project id must be a valid UUID", ErrInvalidInput)
	}
	sessionID := strings.TrimSpace(input.SessionID)
	if sessionID == "" {
		sessionID = uuid.New().String()
	} else if _, err := uuid.Parse(sessionID); err != nil {
		return nil, fmt.Errorf("%w: session_id must be a valid UUID", ErrInvalidInput)
	}
	title := normalizeThreadTitle(input.Title)

	tx, validatedTenant, err := s.beginTenantTx(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	proj, err := scanProjectRow(tx.QueryRowContext(ctx, selectProjectCols+` FROM projects WHERE id = $1 AND tenant_id = $2`, strings.TrimSpace(projectID), validatedTenant))
	if err != nil {
		return nil, err
	}
	if proj.Status == StatusArchived {
		return nil, ErrProjectArchived
	}

	now := time.Now().UTC()
	var th Thread
	err = tx.QueryRowContext(ctx, `
		INSERT INTO project_threads (project_id, tenant_id, session_id, title, status, created_by, created_at, updated_at)
		VALUES ($1, $2, $3::uuid, $4, 'active', $5, $6, $6)
		ON CONFLICT (tenant_id, project_id, session_id) DO UPDATE SET
			updated_at = EXCLUDED.updated_at
		RETURNING id, project_id, tenant_id, session_id, title, status, created_by, created_at, updated_at
	`, strings.TrimSpace(projectID), validatedTenant, sessionID, title, strings.TrimSpace(createdBy), now).Scan(
		&th.ID, &th.ProjectID, &th.TenantID, &th.SessionID, &th.Title,
		&th.Status, &th.CreatedBy, &th.CreatedAt, &th.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("projects: upsert thread: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("projects: commit thread tx: %w", err)
	}
	return &th, nil
}
