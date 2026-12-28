package swarm

import (
	"context"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/mycelis/core/internal/cognitive"
	"github.com/mycelis/core/internal/runs"
	"github.com/mycelis/core/internal/runtime"
	"github.com/mycelis/core/pkg/protocol"
)

type countingInferenceEngine struct {
	mu        sync.Mutex
	responses []string
	calls     int
}

func (c *countingInferenceEngine) InferWithContract(_ context.Context, _ cognitive.InferRequest) (*cognitive.InferResponse, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	idx := c.calls
	c.calls++
	text := "Done."
	if idx < len(c.responses) {
		text = c.responses[idx]
	}
	return &cognitive.InferResponse{Text: text, Provider: "stub", ModelUsed: "stub-v1", TokensUsed: 15}, nil
}

func (c *countingInferenceEngine) ExecutionAvailability(profile, providerOverride string) cognitive.ExecutionAvailability {
	return cognitive.ExecutionAvailability{Available: true, Profile: profile, ProviderID: providerOverride}
}

type countingToolDispatcher struct {
	mu    sync.Mutex
	calls int
}

func (d *countingToolDispatcher) FindToolByName(_ context.Context, name string) (uuid.UUID, string, error) {
	return InternalServerID, name, nil
}

func (d *countingToolDispatcher) CallTool(_ context.Context, _ uuid.UUID, toolName string, _ map[string]any) (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.calls++
	return "result-from-" + toolName, nil
}

type inMemJournal struct {
	mu  sync.Mutex
	rec map[string][]runtime.StepRecord
	cp  map[string]runtime.Checkpoint
}

func newInMemJournal() *inMemJournal {
	return &inMemJournal{rec: map[string][]runtime.StepRecord{}, cp: map[string]runtime.Checkpoint{}}
}

func (j *inMemJournal) RecordStep(_ context.Context, step runtime.StepRecord) (*runtime.StepRecord, error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.rec[step.RunID] = append(j.rec[step.RunID], step)
	return &step, nil
}

func (j *inMemJournal) ListSteps(_ context.Context, runID string) ([]runtime.StepRecord, error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	out := make([]runtime.StepRecord, len(j.rec[runID]))
	copy(out, j.rec[runID])
	return out, nil
}

func (j *inMemJournal) SaveCheckpoint(_ context.Context, cp runtime.Checkpoint) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.cp[cp.RunID] = cp
	return nil
}

func (j *inMemJournal) LoadCheckpoint(_ context.Context, runID string) (*runtime.Checkpoint, error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	cp, ok := j.cp[runID]
	if !ok {
		return nil, nil
	}
	copyCP := cp
	return &copyCP, nil
}

func (j *inMemJournal) ClearCheckpoint(_ context.Context, runID string) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	delete(j.cp, runID)
	return nil
}

type recordingRunsMgr struct {
	statuses []string
}

func (r *recordingRunsMgr) CreateRun(_ context.Context, _ string) (string, error) { return "run-1", nil }
func (r *recordingRunsMgr) UpdateRunStatus(_ context.Context, _ string, status string) error {
	r.statuses = append(r.statuses, status)
	return nil
}

func TestAgent_DurableHibernateAndHydrateZeroDuplicateCalls(t *testing.T) {
	journal := newInMemJournal()
	runsMgr := &recordingRunsMgr{}
	hydrator := runtime.NewHydrator(journal, runsMgr, nil)

	manifest := protocol.AgentManifest{
		ID:           "soma-durable",
		Role:         "admin",
		SystemPrompt: "You are Soma.",
		Tools:        []string{"read_file", "write_file"},
	}

	// Pass 1: LLM invokes read_file, then proposes write_file (CE-1 blocked -> hibernates).
	brain1 := &countingInferenceEngine{
		responses: []string{
			`{"tool_call":{"name":"read_file","arguments":{"path":"notes.md"}}}`,
			`{"tool_call":{"name":"write_file","arguments":{"path":"out.md","content":"hello"}}}`,
		},
	}
	tools1 := &countingToolDispatcher{}
	agent1 := NewAgent(context.Background(), manifest, "admin-core", nil, brain1, tools1)
	agent1.SetEventEmitter(nil, "run-durable-99")
	agent1.SetStepHydrator(hydrator)

	res1 := agent1.processMessageStructured("Read notes.md and save out.md", nil)
	if len(res1.ToolsUsed) != 2 || res1.ToolsUsed[0] != "read_file" || res1.ToolsUsed[1] != "write_file" {
		t.Fatalf("unexpected pass 1 toolsUsed: %v", res1.ToolsUsed)
	}
	if brain1.calls != 2 || tools1.calls != 1 {
		t.Fatalf("expected pass 1 brain=2 tools=1 (write_file not executed), got brain=%d tools=%d", brain1.calls, tools1.calls)
	}
	if len(runsMgr.statuses) == 0 || runsMgr.statuses[len(runsMgr.statuses)-1] != runs.StatusInputRequired {
		t.Fatalf("expected hibernate to mark run input_required, got %v", runsMgr.statuses)
	}

	// Pass 2 (fresh Agent after restart): replays all recorded steps with ZERO live LLM or tool calls.
	brain2 := &countingInferenceEngine{}
	tools2 := &countingToolDispatcher{}
	agent2 := NewAgent(context.Background(), manifest, "admin-core", nil, brain2, tools2)
	agent2.SetEventEmitter(nil, "run-durable-99")
	agent2.SetStepHydrator(hydrator)

	res2 := agent2.processMessageStructured("Read notes.md and save out.md", nil)
	if len(res2.ToolsUsed) != 2 {
		t.Fatalf("expected hydrated toolsUsed length 2, got %v", res2.ToolsUsed)
	}
	if brain2.calls != 0 || tools2.calls != 0 {
		t.Fatalf("expected ZERO live calls during hydration replay, got brain=%d tools=%d", brain2.calls, tools2.calls)
	}
}
