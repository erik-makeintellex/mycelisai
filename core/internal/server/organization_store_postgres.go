package server

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/mycelis/core/internal/memory"
	"github.com/mycelis/core/internal/runs"
)

const defaultOrganizationTenantID = "default"

const (
	organizationUpsertSQL = `INSERT INTO organizations (id, tenant_id, name, purpose, template_id, document, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6::jsonb, NOW(), NOW())
ON CONFLICT (id) DO UPDATE SET
    name = EXCLUDED.name,
    purpose = EXCLUDED.purpose,
    template_id = EXCLUDED.template_id,
    document = EXCLUDED.document,
    updated_at = NOW()
WHERE organizations.tenant_id = EXCLUDED.tenant_id`
	organizationGetSQL       = `SELECT document FROM organizations WHERE id = $1 AND tenant_id = $2`
	organizationListSQL      = `SELECT document FROM organizations WHERE tenant_id = $1 ORDER BY name ASC, id ASC`
	organizationLockSQL      = `SELECT document FROM organizations WHERE id = $1 AND tenant_id = $2 FOR UPDATE`
	organizationWriteBackSQL = `UPDATE organizations
SET name = $3, purpose = $4, template_id = $5, document = $6::jsonb, updated_at = NOW()
WHERE id = $1 AND tenant_id = $2`
)

// PostgresOrganizationRepository persists organization homes in the
// `organizations` table (migration 040). The whole OrganizationHomePayload is
// stored in `document`; id/name/purpose/template_id are promoted columns.
type PostgresOrganizationRepository struct {
	db       *sql.DB
	tenantID string
}

func NewPostgresOrganizationRepository(db *sql.DB, tenantID string) *PostgresOrganizationRepository {
	tenantID = strings.TrimSpace(tenantID)
	if tenantID == "" {
		tenantID = defaultOrganizationTenantID
	}
	return &PostgresOrganizationRepository{db: db, tenantID: tenantID}
}

func (p *PostgresOrganizationRepository) Backend() string { return "postgres" }

func (p *PostgresOrganizationRepository) tenantForContext(ctx context.Context) string {
	if ctxTenant := runs.TenantIDFromContext(ctx); ctxTenant != "" && ctxTenant != defaultOrganizationTenantID {
		return ctxTenant
	}
	return p.tenantID
}

type orgDBQueryer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func (p *PostgresOrganizationRepository) withTenantQueryer(ctx context.Context, fn func(q orgDBQueryer, tenantID string) error) error {
	tenantID := p.tenantForContext(ctx)
	if tenantID == defaultOrganizationTenantID {
		return fn(p.db, tenantID)
	}
	tx, err := p.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin organization tenant tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := memory.ApplySessionTenantTx(ctx, tx, tenantID); err != nil {
		return err
	}
	if err := fn(tx, tenantID); err != nil {
		return err
	}
	return tx.Commit()
}

func (p *PostgresOrganizationRepository) ListOrganizations(ctx context.Context) ([]OrganizationSummary, error) {
	summaries := make([]OrganizationSummary, 0)
	err := p.withTenantQueryer(ctx, func(q orgDBQueryer, tenantID string) error {
		rows, qErr := q.QueryContext(ctx, organizationListSQL, tenantID)
		if qErr != nil {
			return qErr
		}
		defer rows.Close()
		for rows.Next() {
			var raw []byte
			if err := rows.Scan(&raw); err != nil {
				return fmt.Errorf("scan organization: %w", err)
			}
			home, err := decodeOrganizationDocument(raw)
			if err != nil {
				return err
			}
			summaries = append(summaries, home.OrganizationSummary)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("list organizations: %w", err)
	}
	sortOrganizationSummaries(summaries)
	return summaries, nil
}

func (p *PostgresOrganizationRepository) SaveOrganization(ctx context.Context, home OrganizationHomePayload) (OrganizationHomePayload, error) {
	if strings.TrimSpace(home.ID) == "" {
		return OrganizationHomePayload{}, ErrOrganizationIDRequired
	}
	doc, err := json.Marshal(home)
	if err != nil {
		return OrganizationHomePayload{}, fmt.Errorf("encode organization %s: %w", home.ID, err)
	}
	err = p.withTenantQueryer(ctx, func(q orgDBQueryer, tenantID string) error {
		result, execErr := q.ExecContext(ctx, organizationUpsertSQL,
			home.ID, tenantID, home.Name, home.Purpose, home.TemplateID, string(doc))
		if execErr != nil {
			return fmt.Errorf("save organization %s: %w", home.ID, execErr)
		}
		if affected, aErr := result.RowsAffected(); aErr == nil && affected == 0 {
			return fmt.Errorf("save organization %s: id belongs to another tenant", home.ID)
		}
		return nil
	})
	if err != nil {
		return OrganizationHomePayload{}, err
	}
	return home, nil
}

func (p *PostgresOrganizationRepository) GetOrganization(ctx context.Context, id string) (OrganizationHomePayload, bool, error) {
	var raw []byte
	err := p.withTenantQueryer(ctx, func(q orgDBQueryer, tenantID string) error {
		return q.QueryRowContext(ctx, organizationGetSQL, id, tenantID).Scan(&raw)
	})
	if errors.Is(err, sql.ErrNoRows) {
		return OrganizationHomePayload{}, false, nil
	}
	if err != nil {
		return OrganizationHomePayload{}, false, fmt.Errorf("get organization %s: %w", id, err)
	}
	home, err := decodeOrganizationDocument(raw)
	if err != nil {
		return OrganizationHomePayload{}, false, err
	}
	return home, true, nil
}

// UpdateOrganization locks the row (SELECT ... FOR UPDATE), applies update,
// and writes the new document back inside one transaction.
func (p *PostgresOrganizationRepository) UpdateOrganization(ctx context.Context, id string, update OrganizationUpdateFunc) (OrganizationHomePayload, bool, error) {
	tenantID := p.tenantForContext(ctx)
	tx, err := p.db.BeginTx(ctx, nil)
	if err != nil {
		return OrganizationHomePayload{}, false, fmt.Errorf("begin organization update %s: %w", id, err)
	}
	defer tx.Rollback() //nolint:errcheck // no-op after commit

	if tenantID != defaultOrganizationTenantID {
		if err := memory.ApplySessionTenantTx(ctx, tx, tenantID); err != nil {
			return OrganizationHomePayload{}, false, err
		}
	}

	var raw []byte
	err = tx.QueryRowContext(ctx, organizationLockSQL, id, tenantID).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return OrganizationHomePayload{}, false, nil
	}
	if err != nil {
		return OrganizationHomePayload{}, false, fmt.Errorf("lock organization %s: %w", id, err)
	}
	current, err := decodeOrganizationDocument(raw)
	if err != nil {
		return OrganizationHomePayload{}, false, err
	}

	updated := update(current)
	updated.ID = id
	doc, err := json.Marshal(updated)
	if err != nil {
		return OrganizationHomePayload{}, false, fmt.Errorf("encode organization %s: %w", id, err)
	}
	if _, err := tx.ExecContext(ctx, organizationWriteBackSQL,
		id, tenantID, updated.Name, updated.Purpose, updated.TemplateID, string(doc)); err != nil {
		return OrganizationHomePayload{}, false, fmt.Errorf("write organization %s: %w", id, err)
	}
	if err := tx.Commit(); err != nil {
		return OrganizationHomePayload{}, false, fmt.Errorf("commit organization %s: %w", id, err)
	}
	return updated, true, nil
}

func decodeOrganizationDocument(raw []byte) (OrganizationHomePayload, error) {
	var home OrganizationHomePayload
	if err := json.Unmarshal(raw, &home); err != nil {
		return OrganizationHomePayload{}, fmt.Errorf("decode organization document: %w", err)
	}
	return home, nil
}
