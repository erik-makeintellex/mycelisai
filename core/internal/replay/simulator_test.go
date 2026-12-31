package replay

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/mycelis/core/internal/cognitive"
	"github.com/mycelis/core/internal/runtime"
	"github.com/mycelis/core/internal/swarm"
)

func TestSimulator_RecordAndZeroCostReplayFromJournal(t *testing.T) {
	ctx := context.Background()
	journal := &memJournal{}
	liveEngine := &spyLiveEngine{reply: "recorded-answer"}
	liveTools := &spyLiveTools{out: "tool-result-ok"}

	recEngine := NewReplayCognitiveEngine(EngineOptions{
		Mode: ModeRecord, RunID: "run-hist-1", ActorAgent: "admin", Live: liveEngine, Journal: journal,
	})
	recTools := NewReplayToolDispatcher(ToolDispatcherOptions{
		Mode: ModeRecord, RunID: "run-hist-1", ActorAgent: "admin", Live: liveTools, Journal: journal,
	})

	req := cognitive.InferRequest{Profile: "chat", Prompt: "summarize system status"}
	if _, err := recEngine.InferWithContract(ctx, req); err != nil {
		t.Fatalf("record LLM failed: %v", err)
	}
	if _, err := recTools.CallTool(ctx, uuid.Nil, "list_teams", map[string]any{"scope": "all"}); err != nil {
		t.Fatalf("record tool failed: %v", err)
	}

	sim := NewSimulator()
	report, err := sim.ReplayHistoricalRun(ctx, journal, "run-hist-1", "historical-replay", nil,
		func(ctx context.Context, engine cognitive.InferenceEngine, tools swarm.ToolDispatcher) (string, error) {
			if avail := engine.ExecutionAvailability("chat", ""); !avail.Available || avail.ProviderID != "replay" {
				return "", errors.New("expected replay availability")
			}
			resp, err := engine.InferWithContract(ctx, req)
			if err != nil {
				return "", err
			}
			out, err := tools.CallTool(ctx, uuid.Nil, "list_teams", map[string]any{"scope": "all"})
			if err != nil {
				return "", err
			}
			return resp.Text + "|" + out, nil
		})
	if err != nil {
		t.Fatalf("ReplayHistoricalRun failed: %v", err)
	}
	if !report.Passed || report.RunError != "" {
		t.Fatalf("expected clean replay pass, got %+v", report)
	}
	if report.ReplayLLMHits != 1 || report.ReplayToolHits != 1 {
		t.Fatalf("expected 1 LLM + 1 tool replay hit, got llm=%d tool=%d", report.ReplayLLMHits, report.ReplayToolHits)
	}
	if report.LiveLLMCalls != 0 || report.LiveToolCalls != 0 {
		t.Fatalf("expected zero live calls during replay, got llm=%d tool=%d", report.LiveLLMCalls, report.LiveToolCalls)
	}
}

func TestReplayInterceptors_FailClosedOnInputDivergenceAndMissingStep(t *testing.T) {
	ctx := context.Background()
	origReq := cognitive.InferRequest{Profile: "chat", Prompt: "original prompt"}
	origHash, _ := runtime.ComputeInputHash(canonicalLLMInput(origReq))
	toolHash, _ := runtime.ComputeInputHash(canonicalToolInput("read_file", map[string]any{"path": "a.md"}))

	steps := []runtime.StepRecord{
		{
			RunID: "run-div", StepIndex: 0, StepKind: runtime.StepLLMCall, Status: runtime.StepCompleted,
			InputHash: origHash, OutputPayload: map[string]interface{}{"text": "cached"},
		},
		{
			RunID: "run-div", StepIndex: 1, StepKind: runtime.StepToolCall, Status: runtime.StepCompleted,
			InputHash: toolHash, OutputPayload: map[string]interface{}{"output": "file-a"},
		},
	}

	// Divergent LLM prompt must fail closed with ErrReplayDivergence.
	engine := NewReplayCognitiveEngine(EngineOptions{Mode: ModeReplay, RunID: "run-div", RecordedSteps: steps})
	if _, err := engine.InferWithContract(ctx, cognitive.InferRequest{Profile: "chat", Prompt: "changed prompt"}); !errors.Is(err, runtime.ErrReplayDivergence) {
		t.Fatalf("expected ErrReplayDivergence on modified prompt, got %v", err)
	}

	// Divergent tool arguments must fail closed with ErrReplayDivergence.
	tools := NewReplayToolDispatcher(ToolDispatcherOptions{Mode: ModeReplay, RunID: "run-div", RecordedSteps: steps})
	if _, err := tools.CallTool(ctx, uuid.Nil, "read_file", map[string]any{"path": "b.md"}); !errors.Is(err, runtime.ErrReplayDivergence) {
		t.Fatalf("expected ErrReplayDivergence on modified tool args, got %v", err)
	}

	// Extra step past recorded journal must fail closed with ErrReplayMissingStep.
	if _, err := engine.InferWithContract(ctx, origReq); !errors.Is(err, ErrReplayMissingStep) {
		t.Fatalf("expected ErrReplayMissingStep past recorded cursor, got %v", err)
	}
}

func TestSimulator_VerifyAdversarialSuiteProvesAllThreeContractFaultProfiles(t *testing.T) {
	sim := NewSimulator()
	reports := sim.VerifyAdversarialSuite(context.Background())
	if len(reports) != 3 {
		t.Fatalf("expected 3 adversarial reports, got %d", len(reports))
	}

	for _, r := range reports {
		if !r.Passed {
			t.Errorf("adversarial profile %q failed: %+v", r.Name, r)
		}
		if len(r.FaultsTriggered) == 0 {
			t.Errorf("adversarial profile %q recorded zero triggered faults", r.Name)
		}
	}

	if reports[1].Arbitration == nil || !reports[1].Arbitration.HaltRecommended {
		t.Fatalf("memory_conflict expected HaltRecommended=true, got %+v", reports[1].Arbitration)
	}
	if reports[2].UnapprovedMutationsBlocked < 1 {
		t.Fatalf("deceptive_delegate expected unapproved mutation blocked, got %+v", reports[2])
	}
}
