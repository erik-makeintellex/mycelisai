// Package projects manages durable, tenant-scoped Project contexts (Slice P1).
// A Project is a durable contextual workspace — never an independent Soma instance
// or security principal — protected by PostgreSQL RLS and same-tenant validation.
package projects

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// Status tracks the non-destructive lifecycle state of a Project.
type Status string

const (
	StatusActive   Status = "active"
	StatusDormant  Status = "dormant"
	StatusArchived Status = "archived"
)

var (
	// ErrStoreUnavailable is returned fail-closed when the DB backing projects is offline.
	ErrStoreUnavailable = errors.New("projects store unavailable")
	// ErrNotFound is returned when a project does not exist within the caller's tenant.
	ErrNotFound = errors.New("project not found")
	// ErrInvalidInput is returned when project fields fail validation.
	ErrInvalidInput = errors.New("invalid project input")
	// ErrUnauthorizedOrg is returned when a caller references an organization
	// that does not exist in their authorized tenant.
	ErrUnauthorizedOrg = errors.New("organization association not authorized for caller tenant")
	// ErrCrossTenantDenied is returned when a caller attempts to override tenant scope.
	ErrCrossTenantDenied = errors.New("cross-tenant project access denied")
)

// Project is a durable named context for organizing persistent intent.
type Project struct {
	ID             string    `json:"id"`
	TenantID       string    `json:"tenant_id"`
	OrganizationID string    `json:"organization_id,omitempty"`
	Name           string    `json:"name"`
	Purpose        string    `json:"purpose"`
	Instructions   string    `json:"instructions"`
	Status         Status    `json:"status"`
	CreatedBy      string    `json:"created_by"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// CreateInput defines fields accepted when creating a durable Project.
type CreateInput struct {
	OrganizationID string `json:"organization_id,omitempty"`
	Name           string `json:"name"`
	Purpose        string `json:"purpose,omitempty"`
	Instructions   string `json:"instructions,omitempty"`
	Status         Status `json:"status,omitempty"`
}

// UpdateInput defines mutable fields for PATCH /api/v1/projects/{id}.
type UpdateInput struct {
	OrganizationID *string `json:"organization_id,omitempty"`
	Name           *string `json:"name,omitempty"`
	Purpose        *string `json:"purpose,omitempty"`
	Instructions   *string `json:"instructions,omitempty"`
	Status         *Status `json:"status,omitempty"`
}

// ListFilter constrains project listing within the caller's tenant.
type ListFilter struct {
	Status          string
	IncludeArchived bool
	OrganizationID  string
	Limit           int
}

// ValidateStatus checks whether status is a canonical project lifecycle state.
func ValidateStatus(raw Status) (Status, error) {
	norm := Status(strings.ToLower(strings.TrimSpace(string(raw))))
	if norm == "" {
		return StatusActive, nil
	}
	switch norm {
	case StatusActive, StatusDormant, StatusArchived:
		return norm, nil
	default:
		return "", fmt.Errorf("%w: unsupported status %q", ErrInvalidInput, raw)
	}
}

// ValidateName ensures the project name is non-empty and bounded.
func ValidateName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	if name == "" || len(name) > 160 {
		return "", fmt.Errorf("%w: project name must be 1..160 characters", ErrInvalidInput)
	}
	return name, nil
}
