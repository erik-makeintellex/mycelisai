package runs

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

type dbQueryer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// withTenantQueryer runs fn directly on db for the default tenant (matching
// PostgreSQL's mycelis_current_tenant() default) and wraps non-default tenants
// in a transaction with `SELECT set_config('app.current_tenant', $1, true)` so
// forced PostgreSQL RLS authorizes tenant-scoped rows cleanly.
func withTenantQueryer(ctx context.Context, db *sql.DB, tenantID string, fn func(q dbQueryer) error) error {
	if db == nil {
		return fmt.Errorf("runs: database not available")
	}
	tenant := strings.TrimSpace(tenantID)
	if tenant == "" {
		tenant = TenantIDFromContext(ctx)
	}
	if tenant == "default" {
		return fn(db)
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("runs: begin tenant tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, "SELECT set_config('app.current_tenant', $1, true)", tenant); err != nil {
		return fmt.Errorf("runs: apply session tenant %q: %w", tenant, err)
	}
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}
