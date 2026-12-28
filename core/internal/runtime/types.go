// Package runtime implements Mycelis V8.3 durable step journaling and
// Hibernate/Hydrate execution recovery over PostgreSQL (Migration 042).
package runtime

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// StepKind classifies a deterministic step recorded in run_steps.
type StepKind string

const (
	StepLLMCall      StepKind = "llm_call"
	StepToolCall     StepKind = "tool_call"
	StepProposalGate StepKind = "proposal_gate"
	StepDelegation   StepKind = "delegation"
)

// StepStatus classifies the outcome state of a recorded step.
type StepStatus string

const (
	StepPending   StepStatus = "pending"
	StepCompleted StepStatus = "completed"
	StepSuspended StepStatus = "suspended"
	StepFailed    StepStatus = "failed"
)

// PauseReason classifies why a run hibernated cleanly to run_checkpoints.
type PauseReason string

const (
	PauseProposalGate  PauseReason = "proposal_gate"
	PauseBudgetCeiling PauseReason = "budget_ceiling"
	PauseAuthRequired  PauseReason = "auth_required"
	PauseRestart       PauseReason = "restart"
)

var (
	// ErrStepJournalUnavailable is returned fail-closed when the DB store is nil.
	ErrStepJournalUnavailable = errors.New("runtime: step journal database unavailable")
	// ErrReplayDivergence is returned when a replayed step's input_hash or kind
	// disagrees with the persisted journal record.
	ErrReplayDivergence = errors.New("runtime: replay divergence detected")
)

// StepRecord mirrors a single deterministic row in run_steps (Migration 042).
type StepRecord struct {
	ID              string                 `json:"id"`
	RunID           string                 `json:"run_id"`
	TenantID        string                 `json:"tenant_id"`
	StepIndex       int                    `json:"step_index"`
	IdempotencyKey  string                 `json:"idempotency_key"`
	StepKind        StepKind               `json:"step_kind"`
	ActorAgent      string                 `json:"actor_agent,omitempty"`
	InputHash       string                 `json:"input_hash"`
	OutputPayload   map[string]interface{} `json:"output_payload"`
	Status          StepStatus             `json:"status"`
	InputTokens     int                    `json:"input_tokens,omitempty"`
	OutputTokens    int                    `json:"output_tokens,omitempty"`
	ReasoningTokens int                    `json:"reasoning_tokens,omitempty"`
	CostUSD         float64                `json:"cost_usd,omitempty"`
	MissionEventID  string                 `json:"mission_event_id,omitempty"`
	CreatedAt       time.Time              `json:"created_at"`
	CompletedAt     *time.Time             `json:"completed_at,omitempty"`
}

// StepResult carries output payload and optional usage metadata returned by a live step function.
type StepResult struct {
	OutputPayload   map[string]interface{}
	InputTokens     int
	OutputTokens    int
	ReasoningTokens int
	CostUSD         float64
}

// Checkpoint mirrors a row in run_checkpoints (Migration 042).
type Checkpoint struct {
	RunID         string                 `json:"run_id"`
	TenantID      string                 `json:"tenant_id"`
	LastStepIndex int                    `json:"last_step_index"`
	PauseReason   PauseReason            `json:"pause_reason"`
	ResumeState   map[string]interface{} `json:"resume_state"`
	UpdatedAt     time.Time              `json:"updated_at"`
}

// ComputeInputHash returns a deterministic 64-char SHA-256 hex digest of input.
// Go's encoding/json sorts map keys lexicographically, yielding canonical bytes.
func ComputeInputHash(input any) (string, error) {
	raw, err := json.Marshal(input)
	if err != nil {
		return "", fmt.Errorf("runtime: marshal step input: %w", err)
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

// ComputeIdempotencyKey computes the canonical uniqueness key for run_steps.
func ComputeIdempotencyKey(runID string, stepIndex int, kind StepKind, inputHash string) string {
	material := fmt.Sprintf("%s|%d|%s|%s", runID, stepIndex, string(kind), inputHash)
	sum := sha256.Sum256([]byte(material))
	return hex.EncodeToString(sum[:])
}
