package replay

import (
	"context"
	"fmt"
	"sync"

	"github.com/google/uuid"
	"github.com/mycelis/core/internal/runtime"
	"github.com/mycelis/core/internal/swarm"
)

// ReplayToolDispatcher wraps a swarm.ToolDispatcher for zero-cost replay and fault injection.
type ReplayToolDispatcher struct {
	mu                sync.Mutex
	mode              Mode
	runID             string
	actorAgent        string
	live              swarm.ToolDispatcher
	journal           runtime.JournalStore
	recorded          []runtime.StepRecord
	cursor            int
	allowLiveFallback bool
	faults            *FaultInjector

	replayHits int
	liveCalls  int
	divergence error
	attempts   map[string]int
}

var _ swarm.ToolDispatcher = (*ReplayToolDispatcher)(nil)

// ToolDispatcherOptions configures a ReplayToolDispatcher decorator.
type ToolDispatcherOptions struct {
	Mode              Mode
	RunID             string
	ActorAgent        string
	Live              swarm.ToolDispatcher
	Journal           runtime.JournalStore
	RecordedSteps     []runtime.StepRecord
	AllowLiveFallback bool
	Faults            *FaultInjector
}

// NewReplayToolDispatcher builds a zero-leak ToolDispatcher decorator.
func NewReplayToolDispatcher(opts ToolDispatcherOptions) *ReplayToolDispatcher {
	mode := opts.Mode
	if mode == "" {
		mode = ModeReplay
	}
	toolSteps := filterStepsByKind(opts.RecordedSteps, runtime.StepToolCall)
	return &ReplayToolDispatcher{
		mode:              mode,
		runID:             opts.RunID,
		actorAgent:        opts.ActorAgent,
		live:              opts.Live,
		journal:           opts.Journal,
		recorded:          toolSteps,
		allowLiveFallback: opts.AllowLiveFallback,
		faults:            opts.Faults,
		attempts:          make(map[string]int),
	}
}

// FindToolByName resolves tools without requiring live MCP servers during offline replay.
func (d *ReplayToolDispatcher) FindToolByName(ctx context.Context, name string) (uuid.UUID, string, error) {
	if d.mode == ModeReplay {
		return swarm.InternalServerID, name, nil
	}
	if d.live != nil {
		return d.live.FindToolByName(ctx, name)
	}
	return uuid.Nil, "", fmt.Errorf("replay: tool %q unavailable without live dispatcher", name)
}

// CallTool replays recorded tool outputs, injects configured faults, or records live tool calls.
func (d *ReplayToolDispatcher) CallTool(ctx context.Context, serverID uuid.UUID, toolName string, args map[string]any) (string, error) {
	inputHash, err := runtime.ComputeInputHash(canonicalToolInput(toolName, args))
	if err != nil {
		return "", err
	}

	d.mu.Lock()
	stepIdx := d.cursor
	d.cursor++
	d.attempts[toolName]++
	mode := d.mode
	hasRecorded := stepIdx < len(d.recorded)
	var prior runtime.StepRecord
	if hasRecorded {
		prior = d.recorded[stepIdx]
	}
	allowFallback := d.allowLiveFallback
	d.mu.Unlock()

	if d.faults != nil {
		if injected, faultErr, hit := d.faults.CheckTool(stepIdx, toolName, args); hit {
			if faultErr != nil {
				return "", faultErr
			}
			return injected, nil
		}
	}

	if mode == ModeReplay {
		if hasRecorded {
			if prior.InputHash != inputHash {
				divErr := fmt.Errorf(
					"%w: tool=%s step=%d want hash=%s got hash=%s",
					runtime.ErrReplayDivergence, toolName, stepIdx, prior.InputHash, inputHash,
				)
				d.mu.Lock()
				d.divergence = divErr
				d.mu.Unlock()
				return "", divErr
			}
			d.mu.Lock()
			d.replayHits++
			d.mu.Unlock()
			return toolOutputFromPayload(prior.OutputPayload), nil
		}
		if !allowFallback {
			return "", fmt.Errorf("%w: tool=%s step=%d", ErrReplayMissingStep, toolName, stepIdx)
		}
	}

	if d.live == nil {
		return "", ErrLiveEngineUnavailable
	}
	out, err := d.live.CallTool(ctx, serverID, toolName, args)
	d.mu.Lock()
	d.liveCalls++
	d.mu.Unlock()
	if err != nil {
		return "", err
	}
	if mode == ModeRecord && d.journal != nil && d.runID != "" {
		_, _ = d.journal.RecordStep(ctx, runtime.StepRecord{
			RunID:          d.runID,
			StepIndex:      stepIdx,
			IdempotencyKey: runtime.ComputeIdempotencyKey(d.runID, stepIdx, runtime.StepToolCall, inputHash),
			StepKind:       runtime.StepToolCall,
			ActorAgent:     d.actorAgent,
			InputHash:      inputHash,
			OutputPayload:  map[string]interface{}{"output": out, "tool_name": toolName},
			Status:         runtime.StepCompleted,
		})
	}
	return out, nil
}

// Stats returns deterministic tool replay telemetry and per-tool attempt counts.
func (d *ReplayToolDispatcher) Stats() (replayHits, liveCalls int, attempts map[string]int, divergence error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	cp := make(map[string]int, len(d.attempts))
	for k, v := range d.attempts {
		cp[k] = v
	}
	return d.replayHits, d.liveCalls, cp, d.divergence
}
