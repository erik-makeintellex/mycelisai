package artifacts

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/mycelis/core/internal/memory"
	"github.com/mycelis/core/internal/runs"
)

type artifactQueryer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func effectiveArtifactTenant(ctx context.Context, explicit string) (string, error) {
	raw := strings.TrimSpace(explicit)
	if raw == "" {
		raw = runs.TenantIDFromContext(ctx)
	}
	return memory.ValidateTenantID(raw)
}

// withTenantQueryer runs directly on s.DB for the default tenant (preserving
// PostgreSQL's default mycelis_current_tenant() and existing tests) and pins
// `app.current_tenant` via ApplySessionTenantTx for every non-default tenant.
func (s *Service) withTenantQueryer(ctx context.Context, explicitTenant string, fn func(q artifactQueryer, tenantID string) error) error {
	if s == nil || s.DB == nil {
		return fmt.Errorf("artifact store unavailable")
	}
	tenantID, err := effectiveArtifactTenant(ctx, explicitTenant)
	if err != nil {
		return err
	}
	if tenantID == "default" {
		return fn(s.DB, tenantID)
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("artifacts: begin tenant tx: %w", err)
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
