package triggers

import (
	"context"
)

// SetBudgetManager wires the Wave 2 hierarchical economic circuit breaker
// (Guard 5) into the Trigger Engine.
func (e *Engine) SetBudgetManager(bm *BudgetManager) {
	if e == nil {
		return
	}
	e.mu.Lock()
	e.budgets = bm
	e.mu.Unlock()
}

// checkBudgetGuard evaluates Guard 5 (root run economic ceilings) before a
// trigger rule fires or proposes a child run. Returns false and records a
// clean skip when the parent budget has triggered an INPUT_REQUIRED pause.
func (e *Engine) checkBudgetGuard(ctx context.Context, rule *TriggerRule, eventID, sourceRunID string) bool {
	if e == nil || sourceRunID == "" {
		return true
	}
	e.mu.Lock()
	bm := e.budgets
	e.mu.Unlock()
	if bm == nil {
		return true
	}

	decision, err := bm.CheckBudget(ctx, sourceRunID)
	if err != nil || !decision.Allowed {
		reason := decision.Reason
		if reason == "" && err != nil {
			reason = err.Error()
		}
		e.logSkip(ctx, rule.ID, eventID, "budget_exhausted_input_required", "%s", reason)
		return false
	}
	return true
}
