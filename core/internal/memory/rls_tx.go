package memory

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

type vectorQueryer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func (s *Service) withTenantVectorQueryer(ctx context.Context, tenantID string, fn func(q vectorQueryer) error) error {
	if s == nil || s.db == nil {
		return fmt.Errorf("memory: database not available")
	}
	validated, err := ValidateTenantID(tenantID)
	if err != nil {
		return err
	}
	if validated == "default" {
		return fn(s.db)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("memory: begin tenant tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := ApplySessionTenantTx(ctx, tx, validated); err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

func metadataTenantID(meta map[string]any) string {
	if meta == nil {
		return "default"
	}
	if raw, ok := meta["tenant_id"].(string); ok && strings.TrimSpace(raw) != "" {
		return strings.TrimSpace(raw)
	}
	return "default"
}
