package triggers

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/mycelis/core/internal/runs"
	"github.com/mycelis/core/pkg/protocol"
)

// BudgetManager enforces hierarchical parent-to-child economic circuit breakers.
type BudgetManager struct {
	db      *sql.DB
	runs    RunHierarchyLookup
	events  protocol.EventEmitter
	nowFn   func() time.Time
	mu      sync.Mutex
	ledgers map[string]*BudgetLedger
}

// NewBudgetManager constructs a hierarchical economic circuit breaker manager.
// db, runsMgr, and events may be nil in unit tests or degraded mode.
func NewBudgetManager(db *sql.DB, runsMgr RunHierarchyLookup, events protocol.EventEmitter) *BudgetManager {
	return &BudgetManager{
		db:      db,
		runs:    runsMgr,
		events:  events,
		nowFn:   func() time.Time { return time.Now().UTC() },
		ledgers: make(map[string]*BudgetLedger),
	}
}

// RegisterRootBudget attaches economic ceilings to a root run_id.
func (m *BudgetManager) RegisterRootBudget(ctx context.Context, rootRunID string, limits BudgetLimits) (*BudgetLedger, error) {
	id := strings.TrimSpace(rootRunID)
	if id == "" {
		return nil, fmt.Errorf("budget: root_run_id is required")
	}
	if limits.MaxTokens < 0 || limits.MaxCostUSD < 0 || limits.MaxWallTime < 0 {
		return nil, fmt.Errorf("budget: limits cannot be negative")
	}
	now := m.nowFn()
	tenantID := runs.TenantIDFromContext(ctx)
	ledger := &BudgetLedger{
		RootRunID: id,
		TenantID:  tenantID,
		Limits:    limits,
		StartedAt: now,
		Status:    BudgetStatusActive,
	}

	m.mu.Lock()
	m.ledgers[id] = ledger
	copyVal := *ledger
	m.mu.Unlock()

	if m.db != nil {
		wallSec := int(limits.MaxWallTime / time.Second)
		_, err := m.db.ExecContext(ctx, `
			INSERT INTO run_budget_ledgers
				(root_run_id, tenant_id, max_tokens, max_cost_usd, max_wall_seconds, started_at, status, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $6)
			ON CONFLICT (root_run_id) DO UPDATE SET
				max_tokens = EXCLUDED.max_tokens,
				max_cost_usd = EXCLUDED.max_cost_usd,
				max_wall_seconds = EXCLUDED.max_wall_seconds,
				updated_at = EXCLUDED.updated_at
		`, id, tenantID, limits.MaxTokens, limits.MaxCostUSD, wallSec, now, string(BudgetStatusActive))
		if err != nil {
			return nil, fmt.Errorf("budget: persist ledger failed: %w", err)
		}
	}
	return &copyVal, nil
}

// ResolveRootRunID walks parent_run_id links (bounded to 32 hops) to find the root run.
func (m *BudgetManager) ResolveRootRunID(ctx context.Context, runID string) string {
	current := strings.TrimSpace(runID)
	if current == "" || m.runs == nil {
		return current
	}
	seen := map[string]struct{}{current: {}}
	for depth := 0; depth < 32; depth++ {
		run, err := m.runs.GetRun(ctx, current)
		if err != nil || run == nil || strings.TrimSpace(run.ParentRunID) == "" {
			return current
		}
		parent := strings.TrimSpace(run.ParentRunID)
		if _, cycle := seen[parent]; cycle {
			return current
		}
		seen[parent] = struct{}{}
		current = parent
	}
	return current
}

// CheckBudget verifies whether runID (and its root ancestor) remains within budget.
// Exceeding any ceiling pauses the ledger + run cleanly to INPUT_REQUIRED.
func (m *BudgetManager) CheckBudget(ctx context.Context, runID string) (BudgetDecision, error) {
	rootID := m.ResolveRootRunID(ctx, runID)
	if rootID == "" {
		return BudgetDecision{Allowed: true}, nil
	}

	m.mu.Lock()
	ledger, ok := m.ledgers[rootID]
	if !ok {
		m.mu.Unlock()
		return BudgetDecision{Allowed: true}, nil
	}
	reason := m.checkViolationLocked(ledger)
	if reason == "" && ledger.Status == BudgetStatusActive {
		copyVal := *ledger
		m.mu.Unlock()
		return BudgetDecision{Allowed: true, Ledger: copyVal}, nil
	}
	if reason == "" {
		reason = ledger.PauseReason
	}
	newlyPaused := m.pauseLocked(ledger, reason)
	copyVal := *ledger
	m.mu.Unlock()

	if newlyPaused {
		m.notifyBudgetPaused(ctx, runID, copyVal)
	}
	return BudgetDecision{
		Allowed: false,
		Paused:  true,
		Reason:  copyVal.PauseReason,
		Ledger:  copyVal,
	}, ErrBudgetPausedInputRequired
}

// RecordUsage decrements the shared root budget for a root or child run and pauses
// cleanly to INPUT_REQUIRED if a ceiling is reached.
func (m *BudgetManager) RecordUsage(ctx context.Context, charge BudgetCharge) (BudgetDecision, error) {
	if charge.Tokens < 0 || charge.CostUSD < 0 {
		return BudgetDecision{}, fmt.Errorf("budget: charge amounts cannot be negative")
	}
	rootID := strings.TrimSpace(charge.RootRunID)
	if rootID == "" {
		rootID = m.ResolveRootRunID(ctx, charge.RunID)
	}
	if rootID == "" {
		return BudgetDecision{Allowed: true}, nil
	}

	m.mu.Lock()
	ledger, ok := m.ledgers[rootID]
	if !ok {
		m.mu.Unlock()
		return BudgetDecision{Allowed: true}, nil
	}
	ledger.UsedTokens += charge.Tokens
	ledger.UsedCostUSD += charge.CostUSD
	reason := m.checkViolationLocked(ledger)
	newlyPaused := false
	if reason != "" {
		newlyPaused = m.pauseLocked(ledger, reason)
	}
	copyVal := *ledger
	m.mu.Unlock()

	if m.db != nil && strings.TrimSpace(charge.RunID) != "" {
		_, _ = m.db.ExecContext(ctx, `
			INSERT INTO run_budget_charges (root_run_id, run_id, tenant_id, source_agent, tokens, cost_usd)
			VALUES ($1, $2, $3, $4, $5, $6)
		`, rootID, charge.RunID, copyVal.TenantID, charge.SourceAgent, charge.Tokens, charge.CostUSD)
		_, _ = m.db.ExecContext(ctx, `
			UPDATE run_budget_ledgers
			SET used_tokens = $2, used_cost_usd = $3, status = $4, pause_reason = $5,
			    paused_at = COALESCE(paused_at, $6), updated_at = NOW()
			WHERE root_run_id = $1
		`, rootID, copyVal.UsedTokens, copyVal.UsedCostUSD, string(copyVal.Status), copyVal.PauseReason, copyVal.PausedAt)
	}
	if m.events != nil && strings.TrimSpace(charge.RunID) != "" {
		_, _ = m.events.Emit(ctx, charge.RunID, protocol.EventBudgetConsumed, protocol.SeverityInfo,
			charge.SourceAgent, "", map[string]any{
				"root_run_id":   rootID,
				"tokens":        charge.Tokens,
				"cost_usd":      charge.CostUSD,
				"used_tokens":   copyVal.UsedTokens,
				"used_cost_usd": copyVal.UsedCostUSD,
			})
	}
	if newlyPaused || copyVal.Status == BudgetStatusPausedInputRequired {
		if newlyPaused {
			m.notifyBudgetPaused(ctx, charge.RunID, copyVal)
		}
		return BudgetDecision{Allowed: false, Paused: true, Reason: copyVal.PauseReason, Ledger: copyVal}, ErrBudgetPausedInputRequired
	}
	return BudgetDecision{Allowed: true, Ledger: copyVal}, nil
}

// ApproveBudgetExtension raises ceilings on a paused root ledger and resumes it.
func (m *BudgetManager) ApproveBudgetExtension(ctx context.Context, rootRunID string, addTokens int64, addCostUSD float64, addWall time.Duration, approvedBy string) (*BudgetLedger, error) {
	if strings.TrimSpace(approvedBy) == "" {
		return nil, fmt.Errorf("budget: approver identity is required")
	}
	m.mu.Lock()
	ledger, ok := m.ledgers[strings.TrimSpace(rootRunID)]
	if !ok {
		m.mu.Unlock()
		return nil, fmt.Errorf("budget: root ledger not found for %s", rootRunID)
	}
	if addTokens > 0 {
		ledger.Limits.MaxTokens += addTokens
	}
	if addCostUSD > 0 {
		ledger.Limits.MaxCostUSD += addCostUSD
	}
	if addWall > 0 {
		ledger.Limits.MaxWallTime += addWall
	}
	ledger.Status = BudgetStatusActive
	ledger.PausedAt = nil
	ledger.PauseReason = ""
	copyVal := *ledger
	m.mu.Unlock()

	if m.runs != nil {
		_ = m.runs.UpdateRunStatus(ctx, copyVal.RootRunID, runs.StatusRunning)
	}
	return &copyVal, nil
}

func (m *BudgetManager) checkViolationLocked(l *BudgetLedger) string {
	if l.Limits.MaxTokens > 0 && l.UsedTokens >= l.Limits.MaxTokens {
		return fmt.Sprintf("max_tokens reached (%d/%d)", l.UsedTokens, l.Limits.MaxTokens)
	}
	if l.Limits.MaxCostUSD > 0 && l.UsedCostUSD >= l.Limits.MaxCostUSD {
		return fmt.Sprintf("max_cost_usd reached ($%.4f/$%.4f)", l.UsedCostUSD, l.Limits.MaxCostUSD)
	}
	if l.Limits.MaxWallTime > 0 && m.nowFn().Sub(l.StartedAt) >= l.Limits.MaxWallTime {
		return fmt.Sprintf("max_wall_time exceeded (%s)", l.Limits.MaxWallTime)
	}
	return ""
}

func (m *BudgetManager) pauseLocked(l *BudgetLedger, reason string) bool {
	if l.Status == BudgetStatusPausedInputRequired {
		return false
	}
	now := m.nowFn()
	l.Status = BudgetStatusPausedInputRequired
	l.PausedAt = &now
	l.PauseReason = reason
	return true
}

func (m *BudgetManager) notifyBudgetPaused(ctx context.Context, runID string, ledger BudgetLedger) {
	if m.runs != nil {
		_ = m.runs.UpdateRunStatus(ctx, ledger.RootRunID, runs.StatusInputRequired)
		if runID != "" && runID != ledger.RootRunID {
			_ = m.runs.UpdateRunStatus(ctx, runID, runs.StatusInputRequired)
		}
	}
	if m.events != nil {
		targetRun := runID
		if targetRun == "" {
			targetRun = ledger.RootRunID
		}
		_, _ = m.events.Emit(ctx, targetRun, protocol.EventBudgetPaused, protocol.SeverityWarn,
			"budget-circuit-breaker", "", map[string]any{
				"root_run_id":   ledger.RootRunID,
				"status":        runs.StatusInputRequired,
				"a2a_state":     runs.A2AStateForRunStatus(runs.StatusInputRequired),
				"reason":        ledger.PauseReason,
				"used_tokens":   ledger.UsedTokens,
				"max_tokens":    ledger.Limits.MaxTokens,
				"used_cost_usd": ledger.UsedCostUSD,
				"max_cost_usd":  ledger.Limits.MaxCostUSD,
			})
	}
}
