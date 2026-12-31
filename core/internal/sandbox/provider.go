// Package sandbox provides ephemeral per-run execution isolation scoped to
// (run_id, agent_id) so concurrent sub-agents never collide in a shared workspace.
//
// Tier 1 (WorktreeProvider): zero-ops local Git worktree branched from workspace HEAD.
// Tier 2 (ContainerProvider): rootless container / gVisor micro-sandbox bound to
// CPU/memory/disk caps and LOCAL vs LEAVES_ORG network egress rules.
package sandbox

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"
)

// Tier identifies the isolation backend of a SandboxProvider.
type Tier string

const (
	TierWorktree  Tier = "worktree"
	TierContainer Tier = "container"
)

// BoundaryPolicy governs outbound network egress for sandboxed execution.
type BoundaryPolicy string

const (
	BoundaryLocal     BoundaryPolicy = "LOCAL"
	BoundaryLeavesOrg BoundaryPolicy = "LEAVES_ORG"
)

var (
	// ErrInvalidSandboxSpec is returned when CreateSpec fails validation.
	ErrInvalidSandboxSpec = errors.New("invalid sandbox specification")
	// ErrApprovalRequired enforces the Artifact Promotion Contract: sandbox outputs
	// cannot become durable files until explicit governance approval is recorded.
	ErrApprovalRequired = errors.New("governance approval is required before promoting sandbox artifacts")
	// ErrBoundaryViolation is returned when egress or filesystem policy is violated.
	ErrBoundaryViolation = errors.New("sandbox boundary policy violation")
)

// ResourceLimits constrains compute and network egress for Tier 2 sandboxes.
type ResourceLimits struct {
	CPUQuotaCores float64        `json:"cpu_quota_cores,omitempty"`
	MemoryLimitMB int            `json:"memory_limit_mb,omitempty"`
	DiskLimitMB   int            `json:"disk_limit_mb,omitempty"`
	PidsLimit     int            `json:"pids_limit,omitempty"`
	EgressPolicy  BoundaryPolicy `json:"egress_policy,omitempty"`
	AllowEgress   bool           `json:"allow_egress,omitempty"`
}

// CreateSpec defines the scope and policy for a new ephemeral sandbox.
type CreateSpec struct {
	RunID        string         `json:"run_id"`
	AgentID      string         `json:"agent_id"`
	WorkspaceDir string         `json:"workspace_dir"`
	BaseRef      string         `json:"base_ref,omitempty"`
	Limits       ResourceLimits `json:"limits,omitempty"`
}

// Handle identifies a provisioned ephemeral sandbox scoped to (run_id, agent_id).
type Handle struct {
	ID           string    `json:"id"`
	RunID        string    `json:"run_id"`
	AgentID      string    `json:"agent_id"`
	Tier         Tier      `json:"tier"`
	WorkspaceDir string    `json:"workspace_dir"`
	RootPath     string    `json:"root_path"`
	BranchName   string    `json:"branch_name,omitempty"`
	ContainerID  string    `json:"container_id,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	Promoted     bool      `json:"promoted"`
}

// DiffSummary captures operator-readable changes produced inside an ephemeral sandbox.
type DiffSummary struct {
	HandleID     string   `json:"handle_id"`
	RunID        string   `json:"run_id"`
	AgentID      string   `json:"agent_id"`
	FilesChanged []string `json:"files_changed"`
	UnifiedDiff  string   `json:"unified_diff"`
	HasChanges   bool     `json:"has_changes"`
}

// PromotionManifest records the audited promotion of sandbox outputs into durable workspace.
type PromotionManifest struct {
	HandleID      string    `json:"handle_id"`
	RunID         string    `json:"run_id"`
	AgentID       string    `json:"agent_id"`
	ApprovedBy    string    `json:"approved_by"`
	TargetDir     string    `json:"target_dir"`
	PromotedFiles []string  `json:"promoted_files"`
	PromotedAt    time.Time `json:"promoted_at"`
}

// Provider is the pluggable Wave 2 ephemeral execution sandbox contract.
type Provider interface {
	Tier() Tier
	Create(ctx context.Context, spec CreateSpec) (*Handle, error)
	Diff(ctx context.Context, handle *Handle) (*DiffSummary, error)
	Promote(ctx context.Context, handle *Handle, approvedBy string) (*PromotionManifest, error)
	Destroy(ctx context.Context, handle *Handle) error
}

// ValidateScopeID rejects empty strings, path separators, traversal segments,
// and unsafe characters in run_id or agent_id.
func ValidateScopeID(field, raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || len(trimmed) > 96 {
		return "", fmt.Errorf("%w: %s must be 1..96 characters", ErrInvalidSandboxSpec, field)
	}
	if strings.Contains(trimmed, "..") {
		return "", fmt.Errorf("%w: %s cannot contain traversal sequences", ErrInvalidSandboxSpec, field)
	}
	for _, r := range trimmed {
		ok := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9') || r == '-' || r == '_' || r == '.'
		if !ok {
			return "", fmt.Errorf("%w: %s contains disallowed character %q", ErrInvalidSandboxSpec, field, r)
		}
	}
	return trimmed, nil
}

// NormalizeCreateSpec validates run/agent scope and workspace paths.
func NormalizeCreateSpec(spec CreateSpec) (CreateSpec, error) {
	runID, err := ValidateScopeID("run_id", spec.RunID)
	if err != nil {
		return CreateSpec{}, err
	}
	agentID, err := ValidateScopeID("agent_id", spec.AgentID)
	if err != nil {
		return CreateSpec{}, err
	}
	ws := strings.TrimSpace(spec.WorkspaceDir)
	if ws == "" {
		return CreateSpec{}, fmt.Errorf("%w: workspace_dir is required", ErrInvalidSandboxSpec)
	}
	absWS, err := filepath.Abs(filepath.Clean(ws))
	if err != nil {
		return CreateSpec{}, fmt.Errorf("%w: resolve workspace_dir: %v", ErrInvalidSandboxSpec, err)
	}
	spec.RunID = runID
	spec.AgentID = agentID
	spec.WorkspaceDir = absWS
	if strings.TrimSpace(spec.BaseRef) == "" {
		spec.BaseRef = "HEAD"
	}
	if spec.Limits.EgressPolicy == "" {
		spec.Limits.EgressPolicy = BoundaryLocal
	}
	return spec, nil
}
