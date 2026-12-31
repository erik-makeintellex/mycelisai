package exchange

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/mycelis/core/internal/memory"
	"github.com/mycelis/core/internal/runs"
)

// dbQueryer abstracts *sql.DB and *sql.Tx so exchange queries execute identically
// whether running in default single-tenant mode or inside an RLS-pinned tenant transaction.
type dbQueryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// EffectiveTenantID resolves and validates the caller's tenant scope from
// Actor.TenantID, falling back to runs.TenantIDFromContext(ctx), then "default".
func EffectiveTenantID(ctx context.Context) (string, error) {
	actor := ActorFromContext(ctx)
	raw := strings.TrimSpace(actor.TenantID)
	if raw == "" {
		raw = runs.TenantIDFromContext(ctx)
	}
	return memory.ValidateTenantID(raw)
}

// withTenantQueryer executes fn against a tenant-scoped queryer.
// For non-default tenants, it opens a transaction and pins PostgreSQL's
// transaction-local `app.current_tenant` via ApplySessionTenantTx so
// FORCE ROW LEVEL SECURITY enforces database-level tenant isolation.
func (s *Service) withTenantQueryer(ctx context.Context, fn func(q dbQueryer, tenantID string) error) error {
	if s == nil || s.DB == nil {
		return fmt.Errorf("exchange database not initialized")
	}
	tenantID, err := EffectiveTenantID(ctx)
	if err != nil {
		return err
	}
	if tenantID == "default" {
		return fn(s.DB, tenantID)
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("exchange: begin tenant tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := memory.ApplySessionTenantTx(ctx, tx, tenantID); err != nil {
		return err
	}
	if err := fn(tx, tenantID); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("exchange: commit tenant tx: %w", err)
	}
	return nil
}
