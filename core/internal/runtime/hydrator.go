package runtime

import (
	"context"
	"fmt"
	"sync"

	"github.com/mycelis/core/internal/runs"
	"github.com/mycelis/core/pkg/protocol"
)

// Hydrator coordinates durable Hibernate and Hydrate execution sessions over a JournalStore.
type Hydrator struct {
	journal JournalStore
	runs    protocol.RunsManager
	events  protocol.EventEmitter
}

// NewHydrator constructs a Hydrator bound to a step journal, run manager, and event spine.
func NewHydrator(journal JournalStore, runsMgr protocol.RunsManager, events protocol.EventEmitter) *Hydrator {
	return &Hydrator{
		journal: journal,
		runs:    runsMgr,
		events:  events,
	}
}

// Hibernate persists a checkpoint, transitions the run to input_required or auth_required,
// and emits run.hibernated so active goroutines can exit cleanly without holding memory.
func (h *Hydrator) Hibernate(
	ctx context.Context,
	runID string,
	lastStepIndex int,
	reason PauseReason,
	actorAgent string,
	resumeState map[string]interface{},
) error {
	if h == nil || h.journal == nil {
		return ErrStepJournalUnavailable
	}
	if runID == "" {
		return fmt.Errorf("runtime: hibernate requires run_id")
	}
	if err := h.journal.SaveCheckpoint(ctx, Checkpoint{
		RunID:         runID,
		TenantID:      runs.TenantIDFromContext(ctx),
		LastStepIndex: lastStepIndex,
		PauseReason:   reason,
		ResumeState:   resumeState,
	}); err != nil {
		return err
	}

	targetStatus := runs.StatusInputRequired
	if reason == PauseAuthRequired {
		targetStatus = runs.StatusAuthRequired
	}
	if h.runs != nil {
		if err := h.runs.UpdateRunStatus(ctx, runID, targetStatus); err != nil {
			return fmt.Errorf("runtime: update status on hibernate: %w", err)
		}
	}
	if h.events != nil {
		_, _ = h.events.Emit(ctx, runID, protocol.EventRunHibernated, protocol.SeverityInfo,
			actorAgent, "", map[string]interface{}{
				"last_step_index": lastStepIndex,
				"pause_reason":    string(reason),
				"run_status":      targetStatus,
			})
	}
	return nil
}

// BeginSession loads completed steps and any active checkpoint for runID.
// When resuming a previously checkpointed or partially executed run, it transitions
// the run back to running and emits run.hydrated.
func (h *Hydrator) BeginSession(ctx context.Context, runID string, actorAgent string) (*ExecutionSession, error) {
	if h == nil || h.journal == nil {
		return nil, ErrStepJournalUnavailable
	}
	if runID == "" {
		return nil, fmt.Errorf("runtime: begin session requires run_id")
	}

	recorded, err := h.journal.ListSteps(ctx, runID)
	if err != nil {
		return nil, err
	}
	cp, err := h.journal.LoadCheckpoint(ctx, runID)
	if err != nil {
		return nil, err
	}

	byIndex := make(map[int]StepRecord, len(recorded))
	for _, step := range recorded {
		if step.Status == StepCompleted {
			byIndex[step.StepIndex] = step
		}
	}

	resumed := cp != nil || len(byIndex) > 0
	if resumed {
		if h.runs != nil {
			if err := h.runs.UpdateRunStatus(ctx, runID, runs.StatusRunning); err != nil {
				return nil, fmt.Errorf("runtime: resume run status failed: %w", err)
			}
		}
		if cp != nil {
			_ = h.journal.ClearCheckpoint(ctx, runID)
		}
		if h.events != nil {
			_, _ = h.events.Emit(ctx, runID, protocol.EventRunHydrated, protocol.SeverityInfo,
				actorAgent, "", map[string]interface{}{
					"replayed_step_count": len(byIndex),
					"had_checkpoint":      cp != nil,
				})
		}
	}

	return &ExecutionSession{
		hydrator:   h,
		runID:      runID,
		actorAgent: actorAgent,
		recorded:   byIndex,
		checkpoint: cp,
		resumed:    resumed,
	}, nil
}

// ExecutionSession tracks monotonic step allocation and deterministic replay for one run.
type ExecutionSession struct {
	mu         sync.Mutex
	hydrator   *Hydrator
	runID      string
	actorAgent string
	nextIndex  int
	recorded   map[int]StepRecord
	checkpoint *Checkpoint
	resumed    bool
}

// Resumed reports whether this session hydrated from prior steps or a checkpoint.
func (s *ExecutionSession) Resumed() bool { return s != nil && s.resumed }

// Checkpoint returns the checkpoint that was loaded when resuming, if any.
func (s *ExecutionSession) Checkpoint() *Checkpoint {
	if s == nil {
		return nil
	}
	return s.checkpoint
}

// LastStepIndex returns the highest step index allocated so far (or 0 before any step).
func (s *ExecutionSession) LastStepIndex() int {
	if s == nil {
		return 0
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.nextIndex == 0 {
		return 0
	}
	return s.nextIndex - 1
}

// ExecuteStep runs a deterministic step: returning the cached output on an exact
// replay match, failing closed on input_hash/kind divergence, or invoking liveFn
// and recording the outcome into run_steps when past the replay cursor.
func (s *ExecutionSession) ExecuteStep(
	ctx context.Context,
	kind StepKind,
	actorAgent string,
	input any,
	liveFn func(context.Context) (*StepResult, error),
) (map[string]interface{}, bool, error) {
	if s == nil || s.hydrator == nil || s.hydrator.journal == nil {
		return nil, false, ErrStepJournalUnavailable
	}
	inputHash, err := ComputeInputHash(input)
	if err != nil {
		return nil, false, err
	}

	s.mu.Lock()
	stepIndex := s.nextIndex
	s.nextIndex++
	prior, hasPrior := s.recorded[stepIndex]
	s.mu.Unlock()

	idemKey := ComputeIdempotencyKey(s.runID, stepIndex, kind, inputHash)

	if hasPrior {
		if prior.StepKind != kind || prior.InputHash != inputHash || prior.IdempotencyKey != idemKey {
			if s.hydrator.runs != nil {
				_ = s.hydrator.runs.UpdateRunStatus(ctx, s.runID, runs.StatusFailed)
			}
			return nil, false, fmt.Errorf(
				"%w: run=%s step=%d want kind=%s hash=%s got kind=%s hash=%s",
				ErrReplayDivergence, s.runID, stepIndex, prior.StepKind, prior.InputHash, kind, inputHash,
			)
		}
		return prior.OutputPayload, true, nil
	}

	res, err := liveFn(ctx)
	if err != nil {
		_, _ = s.hydrator.journal.RecordStep(ctx, StepRecord{
			RunID:          s.runID,
			StepIndex:      stepIndex,
			IdempotencyKey: idemKey,
			StepKind:       kind,
			ActorAgent:     actorAgent,
			InputHash:      inputHash,
			OutputPayload:  map[string]interface{}{"error": err.Error()},
			Status:         StepFailed,
		})
		return nil, false, err
	}
	if res == nil {
		res = &StepResult{}
	}
	if _, recErr := s.hydrator.journal.RecordStep(ctx, StepRecord{
		RunID:           s.runID,
		StepIndex:       stepIndex,
		IdempotencyKey:  idemKey,
		StepKind:        kind,
		ActorAgent:      actorAgent,
		InputHash:       inputHash,
		OutputPayload:   res.OutputPayload,
		Status:          StepCompleted,
		InputTokens:     res.InputTokens,
		OutputTokens:    res.OutputTokens,
		ReasoningTokens: res.ReasoningTokens,
		CostUSD:         res.CostUSD,
	}); recErr != nil {
		return nil, false, recErr
	}
	return res.OutputPayload, false, nil
}

// Hibernate delegates pausing this execution session cleanly to the parent Hydrator.
func (s *ExecutionSession) Hibernate(ctx context.Context, reason PauseReason, resumeState map[string]interface{}) error {
	if s == nil || s.hydrator == nil {
		return ErrStepJournalUnavailable
	}
	return s.hydrator.Hibernate(ctx, s.runID, s.LastStepIndex(), reason, s.actorAgent, resumeState)
}
