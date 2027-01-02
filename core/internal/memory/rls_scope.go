package memory

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

var (
	// ErrCrossTenantAccessDenied is returned when a caller requests memory outside
	// their authorized tenant, project, channel, or privacy boundary.
	ErrCrossTenantAccessDenied = errors.New("cross-tenant or unauthorized memory retrieval denied")

	// ErrInvalidTenantScope is returned when a tenant identifier fails validation.
	ErrInvalidTenantScope = errors.New("invalid tenant scope identifier")
)

// RetrievalScope represents the server-verified caller principal and context
// boundaries enforced BEFORE semantic retrieval executes against PostgreSQL.
type RetrievalScope struct {
	TenantID          string
	CallerUserID      string
	CallerRole        string
	TeamID            string
	AgentID           string
	ProjectID         string
	AllowedChannelIDs []string
	AllowGlobal       bool
	AllowPrivate      bool
}

// NormalizeTenantID trims a raw tenant identifier and falls back to "default".
func NormalizeTenantID(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "default"
	}
	return trimmed
}

// ValidateTenantID verifies that a tenant identifier is safe for PostgreSQL
// session configuration (`app.current_tenant`) and query scoping.
func ValidateTenantID(raw string) (string, error) {
	tenantID := NormalizeTenantID(raw)
	if len(tenantID) > 128 {
		return "", fmt.Errorf("%w: length exceeds 128 characters", ErrInvalidTenantScope)
	}
	for _, r := range tenantID {
		isAlpha := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
		isDigit := r >= '0' && r <= '9'
		isAllowedPunct := r == '-' || r == '_' || r == '.' || r == ':'
		if !isAlpha && !isDigit && !isAllowedPunct {
			return "", fmt.Errorf("%w: unsupported character %q", ErrInvalidTenantScope, r)
		}
	}
	return tenantID, nil
}

// AuthorizeRetrievalOptions enforces caller-principal boundaries before memory
// retrieval runs. Any attempt to cross tenant, project, channel, or private
// visibility boundaries fails closed with ErrCrossTenantAccessDenied.
func AuthorizeRetrievalOptions(scope RetrievalScope, opts SemanticSearchOptions) (SemanticSearchOptions, error) {
	callerTenant, err := ValidateTenantID(scope.TenantID)
	if err != nil {
		return SemanticSearchOptions{}, err
	}

	if requestedTenant := strings.TrimSpace(opts.TenantID); requestedTenant != "" && requestedTenant != callerTenant {
		return SemanticSearchOptions{}, fmt.Errorf(
			"%w: requested tenant %q outside caller tenant %q",
			ErrCrossTenantAccessDenied,
			requestedTenant,
			callerTenant,
		)
	}
	opts.TenantID = callerTenant

	if scopeProject := strings.TrimSpace(scope.ProjectID); scopeProject != "" {
		if reqProject := strings.TrimSpace(opts.ProjectID); reqProject != "" && reqProject != scopeProject {
			return SemanticSearchOptions{}, fmt.Errorf(
				"%w: requested project %q outside caller project %q",
				ErrCrossTenantAccessDenied,
				reqProject,
				scopeProject,
			)
		}
		opts.ProjectID = scopeProject
	} else {
		opts.ProjectID = strings.TrimSpace(opts.ProjectID)
	}

	if len(scope.AllowedChannelIDs) > 0 {
		allowedSet := make(map[string]struct{}, len(scope.AllowedChannelIDs))
		normalizedAllowed := make([]string, 0, len(scope.AllowedChannelIDs))
		for _, raw := range scope.AllowedChannelIDs {
			if id := strings.TrimSpace(raw); id != "" {
				if _, exists := allowedSet[id]; !exists {
					allowedSet[id] = struct{}{}
					normalizedAllowed = append(normalizedAllowed, id)
				}
			}
		}
		if len(opts.AllowedChannelIDs) == 0 {
			opts.AllowedChannelIDs = normalizedAllowed
		} else {
			filtered := make([]string, 0, len(opts.AllowedChannelIDs))
			for _, raw := range opts.AllowedChannelIDs {
				id := strings.TrimSpace(raw)
				if id == "" {
					continue
				}
				if _, ok := allowedSet[id]; !ok {
					return SemanticSearchOptions{}, fmt.Errorf(
						"%w: requested channel %q is not authorized for caller",
						ErrCrossTenantAccessDenied,
						id,
					)
				}
				filtered = append(filtered, id)
			}
			opts.AllowedChannelIDs = filtered
		}
	}

	if !scope.AllowGlobal {
		opts.AllowGlobal = false
	}

	if !scope.AllowPrivate {
		if strings.EqualFold(strings.TrimSpace(opts.Visibility), "private") {
			return SemanticSearchOptions{}, fmt.Errorf(
				"%w: caller role %q cannot query private visibility",
				ErrCrossTenantAccessDenied,
				strings.TrimSpace(scope.CallerRole),
			)
		}
		opts.ExcludeRestricted = true
		if len(opts.Types) > 0 {
			sanitized := make([]string, 0, len(opts.Types))
			for _, t := range opts.Types {
				norm := strings.ToLower(strings.TrimSpace(t))
				if norm == "" || norm == "user_private_context" || norm == "private" {
					continue
				}
				sanitized = append(sanitized, strings.TrimSpace(t))
			}
			opts.Types = sanitized
		}
	}

	return opts, nil
}

// ApplySessionTenantTx pins PostgreSQL transaction-local RLS context
// (`app.current_tenant`) so database RLS policies enforce tenant isolation.
func ApplySessionTenantTx(ctx context.Context, tx *sql.Tx, tenantID string) error {
	if tx == nil {
		return fmt.Errorf("apply session tenant: transaction is required")
	}
	validated, err := ValidateTenantID(tenantID)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "SELECT set_config('app.current_tenant', $1, true)", validated); err != nil {
		return fmt.Errorf("apply session tenant %q: %w", validated, err)
	}
	return nil
}
