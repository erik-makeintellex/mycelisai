package swarm

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestParseAllToolCalls_MultiArrayAndSequential(t *testing.T) {
	multiJSON := `{"tool_calls":[{"name":"search_memory","arguments":{"query":"rls"}},{"name":"read_file","arguments":{"path":"README.md"}}]}`
	calls := parseAllToolCalls(multiJSON)
	if len(calls) != 2 || calls[0].Name != "search_memory" || calls[1].Name != "read_file" {
		t.Fatalf("expected 2 parsed tool_calls from array, got %+v", calls)
	}

	seqJSON := `{"tool_call":{"name":"list_files","arguments":{"path":"."}}}
{"tool_call":{"name":"consult_council","arguments":{"member":"architect"}}}`
	seqCalls := parseAllToolCalls(seqJSON)
	if len(seqCalls) != 2 || seqCalls[0].Name != "list_files" || seqCalls[1].Name != "consult_council" {
		t.Fatalf("expected 2 sequential tool_calls, got %+v", seqCalls)
	}
}

func TestDispatchReadOnlyBatch_ConcurrentAndDeterministicOrdering(t *testing.T) {
	calls := []*toolCallPayload{
		{Name: "search_memory", Arguments: map[string]any{"idx": 0}},
		{Name: "read_file", Arguments: map[string]any{"idx": 1}},
		{Name: "consult_council", Arguments: map[string]any{"idx": 2}},
	}

	var active atomic.Int32
	var peak atomic.Int32

	results, ok := DispatchReadOnlyBatch(context.Background(), calls, 3, func(_ context.Context, tc *toolCallPayload) (string, uuid.UUID, error) {
		cur := active.Add(1)
		for {
			prev := peak.Load()
			if cur <= prev || peak.CompareAndSwap(prev, cur) {
				break
			}
		}
		defer active.Add(-1)

		// Finish index 0 LAST so we prove deterministic ordering regardless of completion time.
		switch tc.Name {
		case "search_memory":
			time.Sleep(45 * time.Millisecond)
			return "out-0", InternalServerID, nil
		case "read_file":
			time.Sleep(20 * time.Millisecond)
			return "out-1", InternalServerID, nil
		default:
			time.Sleep(5 * time.Millisecond)
			return "out-2", InternalServerID, nil
		}
	})

	if !ok {
		t.Fatalf("expected read-only batch to fan out concurrently")
	}
	if peak.Load() < 2 {
		t.Fatalf("expected concurrent execution peak >= 2, got %d", peak.Load())
	}
	if len(results) != 3 {
		t.Fatalf("expected 3 results, got %d", len(results))
	}
	if results[0].Output != "out-0" || results[1].Output != "out-1" || results[2].Output != "out-2" {
		t.Fatalf("expected deterministic input ordering [out-0, out-1, out-2], got [%s, %s, %s]",
			results[0].Output, results[1].Output, results[2].Output)
	}
}

func TestDispatchReadOnlyBatch_RejectsMutatingAndUnknownTools(t *testing.T) {
	mixed := []*toolCallPayload{
		{Name: "read_file", Arguments: map[string]any{"path": "README.md"}},
		{Name: "write_file", Arguments: map[string]any{"path": "out.txt"}},
	}
	if _, ok := DispatchReadOnlyBatch(context.Background(), mixed, 4, func(_ context.Context, _ *toolCallPayload) (string, uuid.UUID, error) {
		t.Fatal("mutating batch must never execute concurrently")
		return "", uuid.Nil, nil
	}); ok {
		t.Fatalf("expected mixed read+write batch to be rejected from parallel fan-out")
	}

	unknown := []*toolCallPayload{
		{Name: "search_memory"},
		{Name: "custom_unclassified_mutation"},
	}
	if AllReadOnlyTools(unknown) {
		t.Fatalf("unknown tool must fail closed in AllReadOnlyTools")
	}
}
