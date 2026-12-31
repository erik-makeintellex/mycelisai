package replay

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/mycelis/core/internal/cognitive"
	"github.com/mycelis/core/internal/runtime"
)

type spyLiveEngine struct {
	calls int
	reply string
}

func (s *spyLiveEngine) InferWithContract(_ context.Context, req cognitive.InferRequest) (*cognitive.InferResponse, error) {
	s.calls++
	return &cognitive.InferResponse{Text: s.reply, Provider: "live", ModelUsed: req.Profile, TokensUsed: 42}, nil
}

func (s *spyLiveEngine) ExecutionAvailability(profile, _ string) cognitive.ExecutionAvailability {
	return cognitive.ExecutionAvailability{Available: true, Profile: profile, ProviderID: "live"}
}

type spyLiveTools struct {
	calls int
	out   string
}

func (s *spyLiveTools) FindToolByName(_ context.Context, name string) (uuid.UUID, string, error) {
	return uuid.Nil, name, nil
}

func (s *spyLiveTools) CallTool(_ context.Context, _ uuid.UUID, _ string, _ map[string]any) (string, error) {
	s.calls++
	return s.out, nil
}

type memJournal struct {
	steps map[string][]runtime.StepRecord
}

func (m *memJournal) RecordStep(_ context.Context, step runtime.StepRecord) (*runtime.StepRecord, error) {
	if m.steps == nil {
		m.steps = make(map[string][]runtime.StepRecord)
	}
	m.steps[step.RunID] = append(m.steps[step.RunID], step)
	return &step, nil
}

func (m *memJournal) ListSteps(_ context.Context, runID string) ([]runtime.StepRecord, error) {
	return append([]runtime.StepRecord(nil), m.steps[runID]...), nil
}

func (m *memJournal) SaveCheckpoint(_ context.Context, _ runtime.Checkpoint) error             { return nil }
func (m *memJournal) LoadCheckpoint(_ context.Context, _ string) (*runtime.Checkpoint, error) { return nil, nil }
func (m *memJournal) ClearCheckpoint(_ context.Context, _ string) error                       { return nil }

func TestReplayInterceptors_RecordAndReplayDirectlyWithZeroLiveCalls(t *testing.T) {
	ctx := context.Background()
	journal := &memJournal{}
	liveEngine := &spyLiveEngine{reply: "recorded-answer"}
	liveTools := &spyLiveTools{out: "tool-result-ok"}

	recEngine := NewReplayCognitiveEngine(EngineOptions{
		Mode: ModeRecord, RunID: "run-1", ActorAgent: "admin", Live: liveEngine, Journal: journal,
	})
	recTools := NewReplayToolDispatcher(ToolDispatcherOptions{
		Mode: ModeRecord, RunID: "run-1", ActorAgent: "admin", Live: liveTools, Journal: journal,
	})

	req := cognitive.InferRequest{Profile: "chat", Prompt: "check status"}
	resp, err := recEngine.InferWithContract(ctx, req)
	if err != nil || resp.Text != "recorded-answer" {
		t.Fatalf("record InferWithContract: resp=%+v err=%v", resp, err)
	}
	toolOut, err := recTools.CallTool(ctx, uuid.Nil, "list_teams", map[string]any{"limit": 5})
	if err != nil || toolOut != "tool-result-ok" {
		t.Fatalf("record CallTool: out=%q err=%v", toolOut, err)
	}
	if liveEngine.calls != 1 || liveTools.calls != 1 {
		t.Fatalf("expected 1 live call each during record, got engine=%d tools=%d", liveEngine.calls, liveTools.calls)
	}

	steps, _ := journal.ListSteps(ctx, "run-1")
	replayEngine := NewReplayCognitiveEngine(EngineOptions{
		Mode: ModeReplay, RunID: "run-1", Live: liveEngine, RecordedSteps: steps,
	})
	replayTools := NewReplayToolDispatcher(ToolDispatcherOptions{
		Mode: ModeReplay, RunID: "run-1", Live: liveTools, RecordedSteps: steps,
	})

	rResp, err := replayEngine.InferWithContract(ctx, req)
	if err != nil || rResp.Text != "recorded-answer" {
		t.Fatalf("replay InferWithContract: resp=%+v err=%v", rResp, err)
	}
	rOut, err := replayTools.CallTool(ctx, uuid.Nil, "list_teams", map[string]any{"limit": 5})
	if err != nil || rOut != "tool-result-ok" {
		t.Fatalf("replay CallTool: out=%q err=%v", rOut, err)
	}
	if liveEngine.calls != 1 || liveTools.calls != 1 {
		t.Fatalf("replay must make zero additional live calls, got engine=%d tools=%d", liveEngine.calls, liveTools.calls)
	}
}

func TestReplayToolDispatcher_MCPTimeoutFaultPreventsLiveCall(t *testing.T) {
	liveTools := &spyLiveTools{out: "should-not-run"}
	injector := NewFaultInjector(FaultRule{
		Profile: FaultMCPTimeout, TargetTool: "mcp_fetch", StepIndex: 0, Seed: 11,
	})
	dispatcher := NewReplayToolDispatcher(ToolDispatcherOptions{
		Mode: ModeReplay, RunID: "run-timeout", Live: liveTools, Faults: injector, AllowLiveFallback: true,
	})

	_, err := dispatcher.CallTool(context.Background(), uuid.Nil, "mcp_fetch", map[string]any{"url": "https://example.com"})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected context.DeadlineExceeded, got %v", err)
	}
	if liveTools.calls != 0 {
		t.Fatalf("live tool must not be called when timeout fault triggers, got %d", liveTools.calls)
	}
}
