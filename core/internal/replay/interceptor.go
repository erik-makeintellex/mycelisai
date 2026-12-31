// Package replay implements zero-leak deterministic replay interceptors and
// adversarial fault-injection simulation over Wave 1 step journals.
package replay

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/mycelis/core/internal/cognitive"
	"github.com/mycelis/core/internal/runtime"
)

// Mode controls whether an interceptor replays recorded steps or records live ones.
type Mode string

const (
	ModeReplay Mode = "replay"
	ModeRecord Mode = "record"
)

var (
	// ErrReplayMissingStep is returned fail-closed when replay runs out of recorded steps
	// and AllowLiveFallback is false.
	ErrReplayMissingStep = errors.New("replay: no recorded step available for replay")
	// ErrLiveEngineUnavailable is returned when ModeRecord or live fallback has no live engine.
	ErrLiveEngineUnavailable = errors.New("replay: live engine unavailable")
)

// ReplayCognitiveEngine wraps a cognitive.InferenceEngine without leaking replay
// hooks into production cognitive.Router code paths.
type ReplayCognitiveEngine struct {
	mu                sync.Mutex
	mode              Mode
	runID             string
	actorAgent        string
	live              cognitive.InferenceEngine
	journal           runtime.JournalStore
	recorded          []runtime.StepRecord
	cursor            int
	allowLiveFallback bool
	faults            *FaultInjector

	replayHits int
	liveCalls  int
	divergence error
}

var _ cognitive.InferenceEngine = (*ReplayCognitiveEngine)(nil)

// EngineOptions configures a ReplayCognitiveEngine decorator.
type EngineOptions struct {
	Mode              Mode
	RunID             string
	ActorAgent        string
	Live              cognitive.InferenceEngine
	Journal           runtime.JournalStore
	RecordedSteps     []runtime.StepRecord
	AllowLiveFallback bool
	Faults            *FaultInjector
}

// NewReplayCognitiveEngine builds a zero-leak InferenceEngine decorator.
func NewReplayCognitiveEngine(opts EngineOptions) *ReplayCognitiveEngine {
	mode := opts.Mode
	if mode == "" {
		mode = ModeReplay
	}
	llmSteps := filterStepsByKind(opts.RecordedSteps, runtime.StepLLMCall)
	return &ReplayCognitiveEngine{
		mode:              mode,
		runID:             opts.RunID,
		actorAgent:        opts.ActorAgent,
		live:              opts.Live,
		journal:           opts.Journal,
		recorded:          llmSteps,
		allowLiveFallback: opts.AllowLiveFallback,
		faults:            opts.Faults,
	}
}

// InferWithContract replays recorded LLM outputs deterministically or records live calls.
func (e *ReplayCognitiveEngine) InferWithContract(ctx context.Context, req cognitive.InferRequest) (*cognitive.InferResponse, error) {
	inputHash, err := runtime.ComputeInputHash(canonicalLLMInput(req))
	if err != nil {
		return nil, err
	}

	e.mu.Lock()
	stepIdx := e.cursor
	e.cursor++
	mode := e.mode
	hasRecorded := stepIdx < len(e.recorded)
	var prior runtime.StepRecord
	if hasRecorded {
		prior = e.recorded[stepIdx]
	}
	allowFallback := e.allowLiveFallback
	e.mu.Unlock()

	if e.faults != nil {
		if injected, faultErr, hit := e.faults.CheckLLM(stepIdx, req); hit {
			if faultErr != nil {
				return nil, faultErr
			}
			return injected, nil
		}
	}

	if mode == ModeReplay {
		if hasRecorded {
			if prior.InputHash != inputHash {
				divErr := fmt.Errorf(
					"%w: llm step=%d want hash=%s got hash=%s",
					runtime.ErrReplayDivergence, stepIdx, prior.InputHash, inputHash,
				)
				e.mu.Lock()
				e.divergence = divErr
				e.mu.Unlock()
				return nil, divErr
			}
			e.mu.Lock()
			e.replayHits++
			e.mu.Unlock()
			return inferResponseFromPayload(prior.OutputPayload), nil
		}
		if !allowFallback {
			return nil, fmt.Errorf("%w: llm step=%d", ErrReplayMissingStep, stepIdx)
		}
	}

	if e.live == nil {
		return nil, ErrLiveEngineUnavailable
	}
	resp, err := e.live.InferWithContract(ctx, req)
	e.mu.Lock()
	e.liveCalls++
	e.mu.Unlock()
	if err != nil {
		return nil, err
	}
	if mode == ModeRecord && e.journal != nil && e.runID != "" {
		_, _ = e.journal.RecordStep(ctx, runtime.StepRecord{
			RunID:          e.runID,
			StepIndex:      stepIdx,
			IdempotencyKey: runtime.ComputeIdempotencyKey(e.runID, stepIdx, runtime.StepLLMCall, inputHash),
			StepKind:       runtime.StepLLMCall,
			ActorAgent:     e.actorAgent,
			InputHash:      inputHash,
			OutputPayload:  inferResponseToPayload(resp),
			Status:         runtime.StepCompleted,
			OutputTokens:   resp.TokensUsed,
		})
	}
	return resp, nil
}

// ExecutionAvailability reports offline replay readiness or delegates to the live engine.
func (e *ReplayCognitiveEngine) ExecutionAvailability(profile, providerOverride string) cognitive.ExecutionAvailability {
	if e.mode == ModeReplay {
		return cognitive.ExecutionAvailability{
			Available:  true,
			Code:       cognitive.ExecutionAvailable,
			Summary:    "Deterministic replay engine active.",
			Profile:    profile,
			ProviderID: "replay",
			ModelID:    "recorded-fixture",
		}
	}
	if e.live != nil {
		return e.live.ExecutionAvailability(profile, providerOverride)
	}
	return cognitive.ExecutionAvailability{
		Available: false,
		Code:      cognitive.ExecutionRouterUnavailable,
		Summary:   "Replay record mode has no live cognitive engine attached.",
		Profile:   profile,
	}
}

// Stats returns deterministic replay telemetry counters.
func (e *ReplayCognitiveEngine) Stats() (replayHits, liveCalls int, divergence error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.replayHits, e.liveCalls, e.divergence
}
