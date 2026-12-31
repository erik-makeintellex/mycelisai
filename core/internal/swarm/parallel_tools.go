package swarm

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/mycelis/core/internal/cognitive"
	"github.com/mycelis/core/pkg/protocol"
)

const (
	defaultParallelToolConcurrency = 4
	maxParallelToolConcurrency     = 8
)

// safeReadOnlyTools is an explicit fail-closed allowlist of side-effect-free
// read-only tools eligible for bounded concurrent fan-out. Any mutating or
// unrecognized tool stays strictly serialized and CE-1 gated.
var safeReadOnlyTools = map[string]struct{}{
	"search_memory":             {},
	"recall":                    {},
	"read_file":                 {},
	"list_files":                {},
	"consult_council":           {},
	"get_system_status":         {},
	"list_teams":                {},
	"list_missions":             {},
	"list_available_tools":      {},
	"inspect_workspace":         {},
	"load_deployment_context":   {},
	"search_web":                {},
	"read_signals":              {},
	"aetherrf_get_status":       {},
	"aetherrf_read_observations": {},
	"aetherrf_read_changes":     {},
	"aetherrf_read_coverage":    {},
	"aetherrf_read_library":     {},
	"aetherrf_read_jobs":        {},
	"aetherrf_find_signals":     {},
}

// IsReadOnlyTool returns true only for explicitly allowlisted read-only tools.
func IsReadOnlyTool(name string) bool {
	_, ok := safeReadOnlyTools[strings.ToLower(strings.TrimSpace(name))]
	return ok
}

// AllReadOnlyTools reports whether every call in a non-empty batch is safe for concurrent dispatch.
func AllReadOnlyTools(calls []*toolCallPayload) bool {
	if len(calls) == 0 {
		return false
	}
	for _, tc := range calls {
		if tc == nil || !IsReadOnlyTool(tc.Name) {
			return false
		}
	}
	return true
}

// parseAllToolCalls extracts either a multi-call {"tool_calls":[...]} payload
// or multiple sequential {"tool_call":{...}} blocks from a single model turn.
func parseAllToolCalls(text string) []*toolCallPayload {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return nil
	}

	// 1. Check for native/structured {"tool_calls": [...]} array block.
	if idx := strings.Index(trimmed, `"tool_calls"`); idx >= 0 {
		start := -1
		for i := idx - 1; i >= 0; i-- {
			ch := trimmed[i]
			if ch == '{' {
				start = i
				break
			}
			if ch != ' ' && ch != '\t' && ch != '\n' && ch != '\r' {
				break
			}
		}
		if start >= 0 {
			if end := scanJSONObject(trimmed, start); end > start {
				var wrapper struct {
					ToolCalls []toolCallPayload `json:"tool_calls"`
				}
				if err := json.Unmarshal([]byte(trimmed[start:end]), &wrapper); err == nil && len(wrapper.ToolCalls) > 0 {
					out := make([]*toolCallPayload, 0, len(wrapper.ToolCalls))
					for i := range wrapper.ToolCalls {
						tc := wrapper.ToolCalls[i]
						if strings.TrimSpace(tc.Name) != "" {
							if tc.Arguments == nil {
								tc.Arguments = map[string]any{}
							}
							out = append(out, &tc)
						}
					}
					if len(out) > 0 {
						return out
					}
				}
			}
		}
	}

	// 2. Scan sequential {"tool_call": {...}} blocks in order.
	var calls []*toolCallPayload
	searchFrom := 0
	for searchFrom < len(trimmed) {
		rel := strings.Index(trimmed[searchFrom:], `"tool_call"`)
		if rel < 0 {
			break
		}
		idx := searchFrom + rel
		start := -1
		for i := idx - 1; i >= searchFrom; i-- {
			ch := trimmed[i]
			if ch == '{' {
				start = i
				break
			}
			if ch != ' ' && ch != '\t' && ch != '\n' && ch != '\r' {
				break
			}
		}
		if start < 0 {
			searchFrom = idx + len(`"tool_call"`)
			continue
		}
		end := scanJSONObject(trimmed, start)
		if end <= start {
			break
		}
		var wrapper struct {
			ToolCall toolCallPayload `json:"tool_call"`
		}
		if err := json.Unmarshal([]byte(trimmed[start:end]), &wrapper); err == nil && strings.TrimSpace(wrapper.ToolCall.Name) != "" {
			tc := wrapper.ToolCall
			if tc.Arguments == nil {
				tc.Arguments = map[string]any{}
			}
			calls = append(calls, &tc)
		}
		searchFrom = end
	}
	if len(calls) > 0 {
		return calls
	}
	if single := parseToolCall(trimmed); single != nil {
		return []*toolCallPayload{single}
	}
	return nil
}

// ParallelToolResult captures one tool execution outcome preserving original call index.
type ParallelToolResult struct {
	Index    int
	ToolCall *toolCallPayload
	Output   string
	ServerID uuid.UUID
	Err      error
	Duration time.Duration
}

// DispatchReadOnlyBatch runs multiple allowlisted read-only tools concurrently
// inside a bounded goroutine pool while returning results in exact input order.
// Returns (nil, false) if fewer than 2 calls are provided or any call is mutating.
func DispatchReadOnlyBatch(
	ctx context.Context,
	calls []*toolCallPayload,
	maxConcurrency int,
	execFn func(context.Context, *toolCallPayload) (string, uuid.UUID, error),
) ([]ParallelToolResult, bool) {
	if len(calls) < 2 || !AllReadOnlyTools(calls) || execFn == nil {
		return nil, false
	}
	if maxConcurrency <= 0 {
		maxConcurrency = defaultParallelToolConcurrency
	}
	if maxConcurrency > maxParallelToolConcurrency {
		maxConcurrency = maxParallelToolConcurrency
	}
	if maxConcurrency > len(calls) {
		maxConcurrency = len(calls)
	}

	results := make([]ParallelToolResult, len(calls))
	sem := make(chan struct{}, maxConcurrency)
	var wg sync.WaitGroup

	for idx, tc := range calls {
		wg.Add(1)
		sem <- struct{}{}
		go func(i int, call *toolCallPayload) {
			defer wg.Done()
			defer func() { <-sem }()
			start := time.Now()
			out, srvID, err := execFn(ctx, call)
			results[i] = ParallelToolResult{
				Index:    i,
				ToolCall: call,
				Output:   out,
				ServerID: srvID,
				Err:      err,
				Duration: time.Since(start),
			}
		}(idx, tc)
	}
	wg.Wait()
	return results, true
}

func (a *Agent) executeReadOnlyBatch(
	iteration int,
	req *cognitive.InferRequest,
	calls []*toolCallPayload,
	failedToolCalls map[string]int,
	result *agentToolLoopResult,
) bool {
	toolCtx := WithToolInvocationContext(a.ctx, ToolInvocationContext{
		RunID: a.runID, TeamID: a.TeamID, AgentID: a.Manifest.ID, SourceKind: protocol.SourceKindSystem,
		SourceChannel: fmt.Sprintf(protocol.TopicTeamInternalTrigger, a.TeamID), PayloadKind: protocol.PayloadKindCommand, PlanningOnly: true,
	})

	outcomes, ok := DispatchReadOnlyBatch(toolCtx, calls, defaultParallelToolConcurrency, func(ctx context.Context, call *toolCallPayload) (string, uuid.UUID, error) {
		serverID, _, err := a.toolExecutor.FindToolByName(ctx, call.Name)
		if err != nil {
			return "", uuid.Nil, err
		}
		out, err := a.callToolWithSession(a.activeSession, ctx, serverID, call.Name, call.Arguments)
		return out, serverID, err
	})
	if !ok {
		return false
	}

	var combined strings.Builder
	for _, item := range outcomes {
		tc := item.ToolCall
		result.toolsUsed = append(result.toolsUsed, tc.Name)
		a.logTurn("tool_call", result.responseText, "", "", tc.Name, tc.Arguments, "", "")
		if item.Err != nil {
			failedToolCalls[toolCallFingerprint(tc)]++
			fmt.Fprintf(&combined, "Tool %s failed: %v\n", tc.Name, item.Err)
			continue
		}
		a.logTurn("tool_result", item.Output, "", "", tc.Name, nil, "", "")
		fmt.Fprintf(&combined, "Tool result from %s:\n%s\n\n", tc.Name, item.Output)
	}

	req.Messages = append(req.Messages,
		cognitive.ChatMessage{Role: "assistant", Content: result.responseText},
		cognitive.ChatMessage{Role: "user", Content: combined.String() + "Continue your response:"},
	)
	updated, err := a.inferWithSession(a.activeSession, *req)
	if err != nil {
		log.Printf("Agent [%s] parallel batch re-inference failed: %v", a.Manifest.ID, err)
		return false
	}
	result.resp = updated
	result.responseText = updated.Text
	return true
}
