package swarm

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/mycelis/core/internal/aetherrf"
)

func (r *InternalToolRegistry) handleAskRadioStation(ctx context.Context, args map[string]any) (string, error) {
	question := strings.TrimSpace(stringValue(args["question"]))
	if question == "" {
		return "", fmt.Errorf("ask_radio_station requires 'question'")
	}
	if r.aetherrf == nil || !r.aetherrf.Enabled() {
		return mustJSON(map[string]any{
			"ok":     false,
			"status": "not_configured",
			"error":  "AetherRF station is not configured (set AETHERRF_URL and AETHERRF_SECRET).",
		}), nil
	}

	operate := boolValue(args["operate"])
	operateApproved := boolValue(args["operate_approved"])
	inv, hasInv := ToolInvocationContextFromContext(ctx)

	// Separate explicit operator approval is mandatory before operate=true;
	// planning passes must never execute radio scans.
	if operate && (inv.PlanningOnly || !operateApproved) {
		return mustJSON(map[string]any{
			"ok":                false,
			"status":            "approval_required",
			"requires_approval": true,
			"error":             "Enabling operate=true lets the station agent start up to 3 radio scans and requires separate explicit approval. Call again without operate for read-only analysis.",
		}), nil
	}

	in := aetherrf.AskInput{
		Question:        question,
		ObservationID:   stringValue(args["observation_id"]),
		HighlightID:     stringValue(args["highlight_id"]),
		FrequencyHz:     int64(intValue(args["frequency_hz"])),
		Depth:           stringValue(args["depth"]),
		DiscussionID:    stringValue(args["discussion_id"]),
		Operate:         operate,
		OperateApproved: operate && operateApproved,
		IdempotencyKey:  stringValue(args["idempotency_key"]),
	}
	if hasInv {
		in.RunID = inv.RunID
		in.TeamID = inv.TeamID
		in.AgentID = inv.AgentID
		in.UserLabel = inv.UserLabel
	}

	res, err := r.aetherrf.AskStation(ctx, in)
	if err != nil {
		return formatAetherRFAskError(err), nil
	}
	return mustJSON(res), nil
}

func formatAetherRFAskError(err error) string {
	var invalid *aetherrf.InvalidStateError
	if errors.As(err, &invalid) {
		switch {
		case invalid.IsNoModel():
			return mustJSON(map[string]any{
				"ok":     false,
				"status": "no_model",
				"code":   invalid.Code,
				"reason": invalid.Reason,
				"error":  "No model is connected on the AetherRF station, so it cannot answer questions right now. Observations and MCP tools remain available.",
			})
		case invalid.IsDiscussionFull():
			return mustJSON(map[string]any{
				"ok":     false,
				"status": "discussion_full",
				"code":   invalid.Code,
				"reason": invalid.Reason,
				"error":  "This AetherRF discussion reached its 20-question limit. Start a new discussion without discussion_id.",
			})
		case invalid.IsStillAnswering():
			return mustJSON(map[string]any{
				"ok":     false,
				"status": "still_answering",
				"code":   invalid.Code,
				"reason": invalid.Reason,
				"error":  "The station is still answering in this discussion; wait or stop it before asking again.",
			})
		}
	}
	var transient *aetherrf.TransientError
	if errors.As(err, &transient) {
		return mustJSON(map[string]any{
			"ok":     false,
			"status": "unreachable",
			"error":  "AetherRF station is currently offline or restarting; Mycelis continues normally.",
		})
	}
	return mustJSON(map[string]any{
		"ok":     false,
		"status": "error",
		"error":  err.Error(),
	})
}

func (r *InternalToolRegistry) handleAetherRFMCPTool(ctx context.Context, args map[string]any) (string, error) {
	toolName := strings.TrimSpace(stringValue(args["tool"]))
	if toolName == "" {
		return "", fmt.Errorf("aetherrf_tool requires 'tool' (e.g. aetherrf_get_status, aetherrf_read_observations)")
	}
	if r.aetherrf == nil || !r.aetherrf.Enabled() {
		return mustJSON(map[string]any{
			"ok":     false,
			"status": "not_configured",
			"error":  "AetherRF station is not configured (set AETHERRF_URL and AETHERRF_SECRET).",
		}), nil
	}

	inv, hasInv := ToolInvocationContextFromContext(ctx)
	if inv.PlanningOnly && isAetherRFMutatingMCPTool(toolName) {
		return mustJSON(map[string]any{
			"ok":                false,
			"status":            "approval_required",
			"requires_approval": true,
			"error":             fmt.Sprintf("AetherRF scan tool %q is blocked during proposal planning; read existing observations first or confirm execution.", toolName),
		}), nil
	}

	scopes := stringSlice(args["scopes"])
	if len(scopes) == 0 {
		if isAetherRFMutatingMCPTool(toolName) {
			scopes = []string{"observe", "submit", "cancel"}
		} else {
			scopes = []string{"observe"}
		}
	}

	opts := aetherrf.MintOptions{
		Scopes:     scopes,
		Profiles:   stringSlice(args["profiles"]),
		TTLSeconds: intValue(args["ttl_seconds"]),
		MaxJobs:    intValue(args["max_jobs"]),
	}
	if hasInv {
		opts.RunID = inv.RunID
		opts.TeamID = inv.TeamID
		opts.AgentID = inv.AgentID
	}

	toolArgs, _ := args["arguments"].(map[string]any)
	res, err := r.aetherrf.CallAgentMCPTool(ctx, opts, toolName, toolArgs)
	if err != nil {
		return mustJSON(map[string]any{
			"ok":     false,
			"tool":   toolName,
			"status": "error",
			"error":  err.Error(),
		}), nil
	}
	return mustJSON(res), nil
}

func isAetherRFMutatingMCPTool(toolName string) bool {
	switch strings.TrimSpace(toolName) {
	case "aetherrf_submit_scan", "aetherrf_cancel_job":
		return true
	default:
		return false
	}
}
