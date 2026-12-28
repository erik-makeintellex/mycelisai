package runtime

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/mycelis/core/internal/runs"
	"github.com/mycelis/core/pkg/protocol"
)

type memoryJournalStore struct {
	mu          sync.Mutex
	steps       map[string][]StepRecord
	checkpoints map[string]Checkpoint
}

func newMemoryJournalStore() *memoryJournalStore {
	return &memoryJournalStore{
		steps:       make(map[string][]StepRecord),
		checkpoints: make(map[string]Checkpoint),
	}
}

func (m *memoryJournalStore) RecordStep(_ context.Context, step StepRecord) (*StepRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if step.IdempotencyKey == "" {
		step.IdempotencyKey = ComputeIdempotencyKey(step.RunID, step.StepIndex, step.StepKind, step.InputHash)
	}
	m.steps[step.RunID] = append(m.steps[step.RunID], step)
	return &step, nil
}

func (m *memoryJournalStore) ListSteps(_ context.Context, runID string) ([]StepRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]StepRecord, len(m.steps[runID]))
	copy(out, m.steps[runID])
	return out, nil
}

func (m *memoryJournalStore) SaveCheckpoint(_ context.Context, cp Checkpoint) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.checkpoints[cp.RunID] = cp
	return nil
}

func (m *memoryJournalStore) LoadCheckpoint(_ context.Context, runID string) (*Checkpoint, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	cp, ok := m.checkpoints[runID]
	if !ok {
		return nil, nil
	}
	copyCP := cp
	return &copyCP, nil
}

func (m *memoryJournalStore) ClearCheckpoint(_ context.Context, runID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.checkpoints, runID)
	return nil
}

type stubRunsManager struct {
	statuses []string
}

func (r *stubRunsManager) CreateRun(_ context.Context, _ string) (string, error) { return "run-new", nil }
func (r *stubRunsManager) UpdateRunStatus(_ context.Context, _ string, status string) error {
	r.statuses = append(r.statuses, status)
	return nil
}

func TestHydrator_HibernateAndHydrateZeroDuplicateSideEffects(t *testing.T) {
	journal := newMemoryJournalStore()
	runsMgr := &stubRunsManager{}
	emitter := &stubEventEmitter{}
	hydrator := NewHydrator(journal, runsMgr, emitter)
	ctx := context.Background()

	// Run 1: Execute 2 live steps then hibernate on CE-1 proposal gate.
	sess1, err := hydrator.BeginSession(ctx, "run-42", "soma")
	if err != nil {
		t.Fatalf("BeginSession #1: %v", err)
	}
	if sess1.Resumed() {
		t.Fatal("first run should not report resumed=true")
	}

	llmCalls := 0
	toolCalls := 0
	out0, replayed0, err := sess1.ExecuteStep(ctx, StepLLMCall, "soma", map[string]any{"prompt": "audit"}, func(context.Context) (*StepResult, error) {
		llmCalls++
		return &StepResult{OutputPayload: map[string]interface{}{"text": "calling read_file"}, OutputTokens: 12}, nil
	})
	if err != nil || replayed0 || out0["text"] != "calling read_file" {
		t.Fatalf("step 0 failed: out=%v replayed=%v err=%v", out0, replayed0, err)
	}

	out1, replayed1, err := sess1.ExecuteStep(ctx, StepToolCall, "soma", map[string]any{"tool": "read_file"}, func(context.Context) (*StepResult, error) {
		toolCalls++
		return &StepResult{OutputPayload: map[string]interface{}{"output": "file-contents"}}, nil
	})
	if err != nil || replayed1 || out1["output"] != "file-contents" {
		t.Fatalf("step 1 failed: out=%v replayed=%v err=%v", out1, replayed1, err)
	}

	if err := sess1.Hibernate(ctx, PauseProposalGate, map[string]interface{}{"pending_tool": "write_file"}); err != nil {
		t.Fatalf("Hibernate: %v", err)
	}
	if len(runsMgr.statuses) == 0 || runsMgr.statuses[len(runsMgr.statuses)-1] != runs.StatusInputRequired {
		t.Fatalf("expected input_required status, got %v", runsMgr.statuses)
	}

	// Run 2 (post-restart / post-approval): hydrate steps 0 & 1 with 0 live calls, then run step 2 live.
	sess2, err := hydrator.BeginSession(ctx, "run-42", "soma")
	if err != nil {
		t.Fatalf("BeginSession #2: %v", err)
	}
	if !sess2.Resumed() || sess2.Checkpoint() == nil || sess2.Checkpoint().PauseReason != PauseProposalGate {
		t.Fatalf("expected resumed session with proposal checkpoint, got resumed=%v cp=%+v", sess2.Resumed(), sess2.Checkpoint())
	}

	out0R, rep0, err := sess2.ExecuteStep(ctx, StepLLMCall, "soma", map[string]any{"prompt": "audit"}, func(context.Context) (*StepResult, error) {
		llmCalls++
		return nil, errors.New("must not re-invoke LLM on replay")
	})
	if err != nil || !rep0 || out0R["text"] != "calling read_file" {
		t.Fatalf("replay step 0 failed: out=%v replayed=%v err=%v", out0R, rep0, err)
	}

	out1R, rep1, err := sess2.ExecuteStep(ctx, StepToolCall, "soma", map[string]any{"tool": "read_file"}, func(context.Context) (*StepResult, error) {
		toolCalls++
		return nil, errors.New("must not re-invoke tool on replay")
	})
	if err != nil || !rep1 || out1R["output"] != "file-contents" {
		t.Fatalf("replay step 1 failed: out=%v replayed=%v err=%v", out1R, rep1, err)
	}

	out2, rep2, err := sess2.ExecuteStep(ctx, StepLLMCall, "soma", map[string]any{"prompt": "finalize"}, func(context.Context) (*StepResult, error) {
		llmCalls++
		return &StepResult{OutputPayload: map[string]interface{}{"text": "done"}}, nil
	})
	if err != nil || rep2 || out2["text"] != "done" {
		t.Fatalf("live step 2 failed: out=%v replayed=%v err=%v", out2, rep2, err)
	}

	if llmCalls != 2 || toolCalls != 1 {
		t.Fatalf("expected llmCalls=2 toolCalls=1 (zero duplicates), got llm=%d tool=%d", llmCalls, toolCalls)
	}
	if emitter.events[0] != protocol.EventRunHibernated || emitter.events[1] != protocol.EventRunHydrated {
		t.Fatalf("expected hibernated -> hydrated events, got %v", emitter.events)
	}
}

func TestHydrator_InputHashDivergenceFailsClosed(t *testing.T) {
	journal := newMemoryJournalStore()
	runsMgr := &stubRunsManager{}
	hydrator := NewHydrator(journal, runsMgr, nil)
	ctx := context.Background()

	sess1, _ := hydrator.BeginSession(ctx, "run-div", "soma")
	_, _, err := sess1.ExecuteStep(ctx, StepLLMCall, "soma", map[string]any{"prompt": "original"}, func(context.Context) (*StepResult, error) {
		return &StepResult{OutputPayload: map[string]interface{}{"text": "ok"}}, nil
	})
	if err != nil {
		t.Fatalf("step 0 live: %v", err)
	}

	// Replaying step 0 with modified prompt MUST fail closed with ErrReplayDivergence.
	sess2, _ := hydrator.BeginSession(ctx, "run-div", "soma")
	liveCalled := false
	_, _, err = sess2.ExecuteStep(ctx, StepLLMCall, "soma", map[string]any{"prompt": "mutated"}, func(context.Context) (*StepResult, error) {
		liveCalled = true
		return &StepResult{}, nil
	})
	if !errors.Is(err, ErrReplayDivergence) {
		t.Fatalf("expected ErrReplayDivergence, got %v", err)
	}
	if liveCalled {
		t.Fatal("liveFn must never run when replay divergence is detected")
	}
	if len(runsMgr.statuses) == 0 || runsMgr.statuses[len(runsMgr.statuses)-1] != runs.StatusFailed {
		t.Fatalf("expected run marked failed on divergence, got %v", runsMgr.statuses)
	}
}

func TestHydrator_AuthRequiredPauseMapsToAuthStatus(t *testing.T) {
	journal := newMemoryJournalStore()
	runsMgr := &stubRunsManager{}
	hydrator := NewHydrator(journal, runsMgr, nil)

	if err := hydrator.Hibernate(context.Background(), "run-auth", 0, PauseAuthRequired, "soma", nil); err != nil {
		t.Fatalf("Hibernate auth_required: %v", err)
	}
	if len(runsMgr.statuses) != 1 || runsMgr.statuses[0] != runs.StatusAuthRequired {
		t.Fatalf("expected auth_required status, got %v", runsMgr.statuses)
	}
}
