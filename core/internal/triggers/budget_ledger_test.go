package triggers

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/mycelis/core/internal/runs"
	"github.com/mycelis/core/pkg/protocol"
)

type stubRunHierarchy struct {
	runs    map[string]*runs.MissionRun
	updates map[string]string
}

func (s *stubRunHierarchy) GetRun(_ context.Context, runID string) (*runs.MissionRun, error) {
	if r, ok := s.runs[runID]; ok {
		return r, nil
	}
	return nil, errors.New("not found")
}

func (s *stubRunHierarchy) UpdateRunStatus(_ context.Context, runID string, status string) error {
	if s.updates == nil {
		s.updates = make(map[string]string)
	}
	s.updates[runID] = status
	return nil
}

type stubBudgetEmitter struct {
	events []protocol.EventType
}

func (s *stubBudgetEmitter) Emit(_ context.Context, _ string, eventType protocol.EventType, _ protocol.EventSeverity, _, _ string, _ map[string]interface{}) (string, error) {
	s.events = append(s.events, eventType)
	return "evt-1", nil
}

func TestBudgetManager_ParentChildSharedAccountingAndPause(t *testing.T) {
	ctx := context.Background()
	hier := &stubRunHierarchy{
		runs: map[string]*runs.MissionRun{
			"root-1":  {ID: "root-1", Status: runs.StatusRunning},
			"child-1": {ID: "child-1", ParentRunID: "root-1", RunDepth: 1, Status: runs.StatusRunning},
			"child-2": {ID: "child-2", ParentRunID: "child-1", RunDepth: 2, Status: runs.StatusRunning},
		},
	}
	emitter := &stubBudgetEmitter{}
	bm := NewBudgetManager(nil, hier, emitter)

	if _, err := bm.RegisterRootBudget(ctx, "root-1", BudgetLimits{
		MaxTokens:  1000,
		MaxCostUSD: 0.50,
	}); err != nil {
		t.Fatalf("RegisterRootBudget: %v", err)
	}

	// Child-1 consumes 600 tokens — still allowed.
	dec1, err := bm.RecordUsage(ctx, BudgetCharge{
		RunID:       "child-1",
		SourceAgent: "scout",
		Tokens:      600,
		CostUSD:     0.20,
	})
	if err != nil || !dec1.Allowed {
		t.Fatalf("expected child-1 charge allowed, got dec=%+v err=%v", dec1, err)
	}

	// Grandchild child-2 consumes 450 tokens — hits shared root 1000 token ceiling and pauses to INPUT_REQUIRED.
	dec2, err := bm.RecordUsage(ctx, BudgetCharge{
		RunID:       "child-2",
		SourceAgent: "analyst",
		Tokens:      450,
		CostUSD:     0.15,
	})
	if !errors.Is(err, ErrBudgetPausedInputRequired) || dec2.Allowed || !dec2.Paused {
		t.Fatalf("expected ErrBudgetPausedInputRequired, got dec=%+v err=%v", dec2, err)
	}
	if hier.updates["root-1"] != runs.StatusInputRequired || hier.updates["child-2"] != runs.StatusInputRequired {
		t.Fatalf("expected INPUT_REQUIRED status on root & child runs, got %+v", hier.updates)
	}

	// Verify budget.paused event was emitted.
	sawPaused := false
	for _, ev := range emitter.events {
		if ev == protocol.EventBudgetPaused {
			sawPaused = true
		}
	}
	if !sawPaused {
		t.Fatalf("expected EventBudgetPaused in %+v", emitter.events)
	}

	// Operator approval extends budget and resumes execution.
	if _, err := bm.ApproveBudgetExtension(ctx, "root-1", 1000, 0.50, 0, "operator-erik"); err != nil {
		t.Fatalf("ApproveBudgetExtension: %v", err)
	}
	dec3, err := bm.CheckBudget(ctx, "child-2")
	if err != nil || !dec3.Allowed {
		t.Fatalf("expected budget resumed after operator extension, got dec=%+v err=%v", dec3, err)
	}
}

func TestBudgetManager_WallTimeCeilingPausesRun(t *testing.T) {
	ctx := context.Background()
	bm := NewBudgetManager(nil, nil, nil)
	start := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	bm.nowFn = func() time.Time { return start }

	if _, err := bm.RegisterRootBudget(ctx, "root-wall", BudgetLimits{MaxWallTime: 2 * time.Minute}); err != nil {
		t.Fatalf("RegisterRootBudget: %v", err)
	}
	bm.nowFn = func() time.Time { return start.Add(3 * time.Minute) }

	dec, err := bm.CheckBudget(ctx, "root-wall")
	if !errors.Is(err, ErrBudgetPausedInputRequired) || dec.Allowed || !dec.Paused {
		t.Fatalf("expected wall-time pause, got dec=%+v err=%v", dec, err)
	}
}

func TestEngine_BudgetGuardBlocksExhaustedParentRun(t *testing.T) {
	ctx := context.Background()
	bm := NewBudgetManager(nil, nil, nil)
	_, _ = bm.RegisterRootBudget(ctx, "root-99", BudgetLimits{MaxCostUSD: 0.10})
	_, _ = bm.RecordUsage(ctx, BudgetCharge{RunID: "root-99", CostUSD: 0.15})

	engine := NewEngine(NewStore(nil), nil, nil, nil)
	engine.SetBudgetManager(bm)

	rule := &TriggerRule{ID: "rule-1", Name: "Auto-followup"}
	if engine.checkBudgetGuard(ctx, rule, "evt-1", "root-99") {
		t.Fatalf("expected Trigger Engine Guard 5 to block exhausted root budget")
	}
}
