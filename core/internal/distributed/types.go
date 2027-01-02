// Package distributed implements the V8.2 Slice D6 Distributed Execution Layer
// (Control Plane -> Task Event -> Execution Node -> Result Event -> Control Plane)
// over NATS while honoring tenant isolation, deny-by-default capabilities,
// idempotent execution, outbound data boundaries, and economic budget guards.
package distributed

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	TrustLocalTrusted    = "local_trusted"
	TrustEdgeGoverned    = "edge_governed"
	TrustRemoteUntrusted = "remote_untrusted"

	BoundaryLocalOnly = "local_only"
	BoundaryLeavesOrg = "leaves_org"

	NodeStatusOnline   = "online"
	NodeStatusDegraded = "degraded"
	NodeStatusOffline  = "offline"

	ResultCompleted = "completed"
	ResultFailed    = "failed"
	ResultRejected  = "rejected"
)

var (
	ErrInvalidRequest     = errors.New("invalid distributed execution request")
	ErrNodeNotFound       = errors.New("execution node not found")
	ErrNodeOffline        = errors.New("execution node is offline")
	ErrCrossTenantNode    = errors.New("cross-tenant execution node access denied")
	ErrCapabilityDenied   = errors.New("capability not authorized on target execution node")
	ErrBoundaryBlocked    = errors.New("restricted payload cannot cross leaves_org execution node boundary without authorization")
	ErrBudgetBlocked      = errors.New("execution run budget exhausted")
	ErrTransportOffline   = errors.New("distributed execution transport offline")
	ErrDispatchTimedOut   = errors.New("execution node dispatch timed out")
)

// NodeResources captures advertised compute capabilities of an Execution Node.
type NodeResources struct {
	GPU            string `json:"gpu,omitempty"`
	OS             string `json:"os,omitempty"`
	Arch           string `json:"arch,omitempty"`
	MaxConcurrency int    `json:"max_concurrency,omitempty"`
}

// ExecutionNode represents a registered remote or edge worker node.
type ExecutionNode struct {
	ID            string        `json:"id"`
	Name          string        `json:"name"`
	TenantID      string        `json:"tenant_id"`
	Capabilities  []string      `json:"capabilities"`
	Resources     NodeResources `json:"resources,omitempty"`
	TrustClass    string        `json:"trust_class"`
	DataBoundary  string        `json:"data_boundary"`
	Status        string        `json:"status"`
	ActiveTasks   int           `json:"active_tasks"`
	RegisteredAt  time.Time     `json:"registered_at"`
	LastHeartbeat time.Time     `json:"last_heartbeat"`
}

// RegisterNodeInput configures node registration on the Control Plane.
type RegisterNodeInput struct {
	ID           string        `json:"id"`
	Name         string        `json:"name"`
	TenantID     string        `json:"tenant_id,omitempty"`
	Capabilities []string      `json:"capabilities"`
	Resources    NodeResources `json:"resources,omitempty"`
	TrustClass   string        `json:"trust_class,omitempty"`
	DataBoundary string        `json:"data_boundary,omitempty"`
}

// DispatchRequest is the Control Plane -> Execution Node task envelope.
type DispatchRequest struct {
	TaskID             string         `json:"task_id,omitempty"`
	IdempotencyKey     string         `json:"idempotency_key"`
	RunID              string         `json:"run_id,omitempty"`
	TenantID           string         `json:"tenant_id,omitempty"`
	OrganizationID     string         `json:"organization_id,omitempty"`
	ProjectID          string         `json:"project_id,omitempty"`
	TargetNodeID       string         `json:"target_node_id,omitempty"`
	RoleID             string         `json:"role_id"`
	Capability         string         `json:"capability"`
	Payload            map[string]any `json:"payload,omitempty"`
	DataClassification string         `json:"data_classification,omitempty"`
	AuthorizedExternal bool           `json:"authorized_external,omitempty"`
	TimeoutSeconds     int            `json:"timeout_seconds,omitempty"`
	EstimatedTokens    int64          `json:"estimated_tokens,omitempty"`
}

// ExecutionResult is the Execution Node -> Control Plane structured result envelope.
type ExecutionResult struct {
	TaskID         string         `json:"task_id"`
	IdempotencyKey string         `json:"idempotency_key"`
	RunID          string         `json:"run_id,omitempty"`
	TenantID       string         `json:"tenant_id"`
	NodeID         string         `json:"node_id"`
	Status         string         `json:"status"` // completed | failed | rejected
	Output         map[string]any `json:"output,omitempty"`
	Error          string         `json:"error,omitempty"`
	TokensUsed     int64          `json:"tokens_used,omitempty"`
	DurationMS     int64          `json:"duration_ms,omitempty"`
	LearningSignal map[string]any `json:"learning_signal,omitempty"`
	CompletedAt    time.Time      `json:"completed_at"`
	Deduplicated   bool           `json:"deduplicated,omitempty"`
}

// ValidateTrustClass validates and defaults node trust classification.
func ValidateTrustClass(raw string) (string, error) {
	norm := strings.ToLower(strings.TrimSpace(raw))
	if norm == "" {
		return TrustEdgeGoverned, nil
	}
	switch norm {
	case TrustLocalTrusted, TrustEdgeGoverned, TrustRemoteUntrusted:
		return norm, nil
	default:
		return "", fmt.Errorf("%w: unsupported trust_class %q", ErrInvalidRequest, raw)
	}
}

// ValidateDataBoundary validates and defaults execution node data boundary.
func ValidateDataBoundary(raw string) (string, error) {
	norm := strings.ToLower(strings.TrimSpace(raw))
	if norm == "" {
		return BoundaryLocalOnly, nil
	}
	switch norm {
	case BoundaryLocalOnly, BoundaryLeavesOrg:
		return norm, nil
	default:
		return "", fmt.Errorf("%w: unsupported data_boundary %q", ErrInvalidRequest, raw)
	}
}
