package triggers

import (
	"context"
	"errors"
	"time"

	"github.com/mycelis/core/internal/runs"
)

// ErrBudgetPausedInputRequired indicates a run hit its shared root economic
// ceiling and has been paused cleanly to INPUT_REQUIRED rather than spending more.
var ErrBudgetPausedInputRequired = errors.New("run economic budget ceiling reached; paused for operator approval (INPUT_REQUIRED)")

// BudgetStatus represents the lifecycle state of a root run budget ledger.
type BudgetStatus string

const (
	BudgetStatusActive              BudgetStatus = "active"
	BudgetStatusPausedInputRequired BudgetStatus = "paused_input_required"
	BudgetStatusExhausted           BudgetStatus = "exhausted"
	BudgetStatusCompleted           BudgetStatus = "completed"
)

// BudgetLimits defines kernel-enforced ceilings attached to a root run_id.
// Zero values mean unlimited for that dimension.
type BudgetLimits struct {
	MaxTokens   int64         `json:"max_tokens,omitempty"`
	MaxCostUSD  float64       `json:"max_cost_usd,omitempty"`
	MaxWallTime time.Duration `json:"max_wall_time,omitempty"`
}

// BudgetLedger tracks cumulative consumption shared across a root run and all
// child runs spawned via delegate_task or Trigger Rules.
type BudgetLedger struct {
	RootRunID   string       `json:"root_run_id"`
	TenantID    string       `json:"tenant_id"`
	Limits      BudgetLimits `json:"limits"`
	UsedTokens  int64        `json:"used_tokens"`
	UsedCostUSD float64      `json:"used_cost_usd"`
	StartedAt   time.Time    `json:"started_at"`
	Status      BudgetStatus `json:"status"`
	PausedAt    *time.Time   `json:"paused_at,omitempty"`
	PauseReason string       `json:"pause_reason,omitempty"`
}

// BudgetCharge records incremental consumption by a root or child run.
type BudgetCharge struct {
	RunID       string  `json:"run_id"`
	RootRunID   string  `json:"root_run_id,omitempty"`
	SourceAgent string  `json:"source_agent,omitempty"`
	Tokens      int64   `json:"tokens"`
	CostUSD     float64 `json:"cost_usd"`
}

// BudgetDecision is the outcome of evaluating or charging a run's shared ledger.
type BudgetDecision struct {
	Allowed bool         `json:"allowed"`
	Paused  bool         `json:"paused"`
	Reason  string       `json:"reason,omitempty"`
	Ledger  BudgetLedger `json:"ledger"`
}

// RunHierarchyLookup resolves parent_run_id chains to find the root run_id.
type RunHierarchyLookup interface {
	GetRun(ctx context.Context, runID string) (*runs.MissionRun, error)
	UpdateRunStatus(ctx context.Context, runID string, status string) error
}
