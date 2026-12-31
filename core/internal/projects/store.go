package projects

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/mycelis/core/internal/memory"
)

// Store provides tenant-scoped, RLS-enforced CRUD and non-destructive archival.
type Store struct {
	db *sql.DB
}

// NewStore creates a PostgreSQL-backed projects store.
func NewStore(db *sql.DB) *Store {
	if db == nil {
		return nil
	}
	return &Store{db: db}
}

const selectProjectCols = `SELECT id, tenant_id, COALESCE(organization_id::text, ''), name, purpose, instructions, status, created_by, created_at, updated_at`

func (s *Store) beginTenantTx(ctx context.Context, tenantID string) (*sql.Tx, string, error) {
	if s == nil || s.db == nil {
		return nil, "", ErrStoreUnavailable
	}
	validatedTenant, err := memory.ValidateTenantID(tenantID)
	if err != nil {
		return nil, "", fmt.Errorf("%w: %v", ErrInvalidInput, err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, "", fmt.Errorf("projects: begin tx: %w", err)
	}
	if err := memory.ApplySessionTenantTx(ctx, tx, validatedTenant); err != nil {
		_ = tx.Rollback()
		return nil, "", err
	}
	return tx, validatedTenant, nil
}

// verifySameTenantOrganization enforces same-tenant referential integrity for
// optional organization associations before write operations succeed.
func verifySameTenantOrganization(ctx context.Context, tx *sql.Tx, tenantID, orgID string) (sql.NullString, error) {
	trimmed := strings.TrimSpace(orgID)
	if trimmed == "" {
		return sql.NullString{}, nil
	}
	if _, err := uuid.Parse(trimmed); err != nil {
		return sql.NullString{}, fmt.Errorf("%w: organization_id must be a valid UUID", ErrInvalidInput)
	}
	var orgTenant string
	err := tx.QueryRowContext(ctx, `SELECT tenant_id FROM organizations WHERE id = $1`, trimmed).Scan(&orgTenant)
	if errors.Is(err, sql.ErrNoRows) {
		return sql.NullString{}, ErrUnauthorizedOrg
	}
	if err != nil {
		return sql.NullString{}, fmt.Errorf("projects: verify organization: %w", err)
	}
	if strings.TrimSpace(orgTenant) != tenantID {
		return sql.NullString{}, ErrUnauthorizedOrg
	}
	return sql.NullString{String: trimmed, Valid: true}, nil
}

// List returns projects owned by tenantID ordered by most recently updated.
func (s *Store) List(ctx context.Context, tenantID string, filter ListFilter) ([]Project, error) {
	tx, validatedTenant, err := s.beginTenantTx(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	limit := filter.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}

	clauses := []string{"tenant_id = $1"}
	args := []any{validatedTenant}
	nextArg := 2

	statusFilter := strings.ToLower(strings.TrimSpace(filter.Status))
	switch statusFilter {
	case "", "default":
		if !filter.IncludeArchived {
			clauses = append(clauses, "status <> 'archived'")
		}
	case "all":
		// Include all statuses within caller tenant.
	default:
		validatedStatus, sErr := ValidateStatus(Status(statusFilter))
		if sErr != nil {
			return nil, sErr
		}
		clauses = append(clauses, fmt.Sprintf("status = $%d", nextArg))
		args = append(args, string(validatedStatus))
		nextArg++
	}

	if orgID := strings.TrimSpace(filter.OrganizationID); orgID != "" {
		if _, pErr := uuid.Parse(orgID); pErr != nil {
			return nil, fmt.Errorf("%w: organization_id must be a valid UUID", ErrInvalidInput)
		}
		clauses = append(clauses, fmt.Sprintf("organization_id = $%d", nextArg))
		args = append(args, orgID)
		nextArg++
	}

	query := selectProjectCols + ` FROM projects WHERE ` + strings.Join(clauses, " AND ") + ` ORDER BY updated_at DESC, created_at DESC LIMIT $` + fmt.Sprintf("%d", nextArg)
	args = append(args, limit)

	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("projects: list query: %w", err)
	}
	defer rows.Close()

	out := make([]Project, 0)
	for rows.Next() {
		var p Project
		var statusStr string
		if scanErr := rows.Scan(
			&p.ID, &p.TenantID, &p.OrganizationID, &p.Name, &p.Purpose, &p.Instructions,
			&statusStr, &p.CreatedBy, &p.CreatedAt, &p.UpdatedAt,
		); scanErr != nil {
			return nil, fmt.Errorf("projects: scan row: %w", scanErr)
		}
		p.Status = Status(statusStr)
		out = append(out, p)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("projects: commit list tx: %w", err)
	}
	return out, nil
}

// Get retrieves a single project strictly scoped to tenantID.
func (s *Store) Get(ctx context.Context, tenantID, id string) (*Project, error) {
	if _, err := uuid.Parse(strings.TrimSpace(id)); err != nil {
		return nil, fmt.Errorf("%w: project id must be a valid UUID", ErrInvalidInput)
	}
	tx, validatedTenant, err := s.beginTenantTx(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	p, err := scanProjectRow(tx.QueryRowContext(ctx, selectProjectCols+` FROM projects WHERE id = $1 AND tenant_id = $2`, strings.TrimSpace(id), validatedTenant))
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("projects: commit get tx: %w", err)
	}
	return p, nil
}

// Create persists a new durable Project after validating same-tenant org ownership.
func (s *Store) Create(ctx context.Context, tenantID, createdBy string, input CreateInput) (*Project, error) {
	name, err := ValidateName(input.Name)
	if err != nil {
		return nil, err
	}
	status, err := ValidateStatus(input.Status)
	if err != nil {
		return nil, err
	}

	tx, validatedTenant, err := s.beginTenantTx(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	orgNull, err := verifySameTenantOrganization(ctx, tx, validatedTenant, input.OrganizationID)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	p, err := scanProjectRow(tx.QueryRowContext(ctx, `
		INSERT INTO projects (tenant_id, organization_id, name, purpose, instructions, status, created_by, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $8)
		RETURNING id, tenant_id, COALESCE(organization_id::text, ''), name, purpose, instructions,
		          status, created_by, created_at, updated_at
	`, validatedTenant, orgNull, name, strings.TrimSpace(input.Purpose), strings.TrimSpace(input.Instructions),
		string(status), strings.TrimSpace(createdBy), now))
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("projects: commit create tx: %w", err)
	}
	return p, nil
}

// Update modifies mutable fields on an existing project owned by tenantID.
func (s *Store) Update(ctx context.Context, tenantID, id string, input UpdateInput) (*Project, error) {
	if _, err := uuid.Parse(strings.TrimSpace(id)); err != nil {
		return nil, fmt.Errorf("%w: project id must be a valid UUID", ErrInvalidInput)
	}
	tx, validatedTenant, err := s.beginTenantTx(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	current, err := scanProjectRow(tx.QueryRowContext(ctx, selectProjectCols+` FROM projects WHERE id = $1 AND tenant_id = $2`, strings.TrimSpace(id), validatedTenant))
	if err != nil {
		return nil, err
	}

	name := current.Name
	if input.Name != nil {
		if name, err = ValidateName(*input.Name); err != nil {
			return nil, err
		}
	}
	purpose := current.Purpose
	if input.Purpose != nil {
		purpose = strings.TrimSpace(*input.Purpose)
	}
	instructions := current.Instructions
	if input.Instructions != nil {
		instructions = strings.TrimSpace(*input.Instructions)
	}
	status := current.Status
	if input.Status != nil {
		if status, err = ValidateStatus(*input.Status); err != nil {
			return nil, err
		}
	}
	orgIDStr := current.OrganizationID
	if input.OrganizationID != nil {
		orgIDStr = strings.TrimSpace(*input.OrganizationID)
	}
	orgNull, err := verifySameTenantOrganization(ctx, tx, validatedTenant, orgIDStr)
	if err != nil {
		return nil, err
	}

	updated, err := scanProjectRow(tx.QueryRowContext(ctx, `
		UPDATE projects
		SET organization_id = $3, name = $4, purpose = $5, instructions = $6, status = $7, updated_at = NOW()
		WHERE id = $1 AND tenant_id = $2
		RETURNING id, tenant_id, COALESCE(organization_id::text, ''), name, purpose, instructions,
		          status, created_by, created_at, updated_at
	`, strings.TrimSpace(id), validatedTenant, orgNull, name, purpose, instructions, string(status)))
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("projects: commit update tx: %w", err)
	}
	return updated, nil
}

// Archive transitions a project to status='archived' non-destructively.
func (s *Store) Archive(ctx context.Context, tenantID, id string) (*Project, error) {
	archived := StatusArchived
	return s.Update(ctx, tenantID, id, UpdateInput{Status: &archived})
}

func scanProjectRow(row *sql.Row) (*Project, error) {
	var p Project
	var statusStr string
	err := row.Scan(
		&p.ID, &p.TenantID, &p.OrganizationID, &p.Name, &p.Purpose, &p.Instructions,
		&statusStr, &p.CreatedBy, &p.CreatedAt, &p.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("projects: query failed: %w", err)
	}
	p.Status = Status(statusStr)
	return &p, nil
}
