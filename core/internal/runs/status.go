package runs

import (
	"context"
	"strings"
)

// RunStatus classifies the lifecycle state of a mission run.
// Aligned 1-to-1 with canonical A2A v1.0 task lifecycle states.
type RunStatus = string

const (
	StatusPending       RunStatus = "pending"
	StatusRunning       RunStatus = "running"
	StatusInputRequired RunStatus = "input_required"
	StatusAuthRequired  RunStatus = "auth_required"
	StatusCompleted     RunStatus = "completed"
	StatusFailed        RunStatus = "failed"
	StatusCanceled      RunStatus = "canceled"
	StatusRejected      RunStatus = "rejected"
)

type tenantContextKey struct{}

// WithTenantID attaches a tenant identifier to ctx for run persistence.
func WithTenantID(ctx context.Context, tenantID string) context.Context {
	trimmed := strings.TrimSpace(tenantID)
	if trimmed == "" {
		return ctx
	}
	return context.WithValue(ctx, tenantContextKey{}, trimmed)
}

// TenantIDFromContext returns the scoped tenant ID or "default" when unset.
func TenantIDFromContext(ctx context.Context) string {
	if ctx != nil {
		if tenantID, ok := ctx.Value(tenantContextKey{}).(string); ok && strings.TrimSpace(tenantID) != "" {
			return strings.TrimSpace(tenantID)
		}
	}
	return "default"
}

// IsValidRunStatus reports whether status is a canonical mission_runs state.
func IsValidRunStatus(status string) bool {
	switch status {
	case StatusPending,
		StatusRunning,
		StatusInputRequired,
		StatusAuthRequired,
		StatusCompleted,
		StatusFailed,
		StatusCanceled,
		StatusRejected:
		return true
	default:
		return false
	}
}

// IsTerminalRunStatus reports whether status is an immutable terminal state.
func IsTerminalRunStatus(status string) bool {
	switch status {
	case StatusCompleted, StatusFailed, StatusCanceled, StatusRejected:
		return true
	default:
		return false
	}
}

// A2AStateForRunStatus maps a Mycelis RunStatus to its canonical A2A v1.0 state.
func A2AStateForRunStatus(status string) string {
	switch status {
	case StatusPending:
		return "SUBMITTED"
	case StatusRunning:
		return "WORKING"
	case StatusInputRequired:
		return "INPUT_REQUIRED"
	case StatusAuthRequired:
		return "AUTH_REQUIRED"
	case StatusCompleted:
		return "COMPLETED"
	case StatusFailed:
		return "FAILED"
	case StatusCanceled:
		return "CANCELED"
	case StatusRejected:
		return "REJECTED"
	default:
		return "FAILED"
	}
}
