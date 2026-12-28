package swarm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/mycelis/core/internal/aetherrf"
)

func TestInternalTool_AskRadioStationGuardsOperateAndNoModel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/station":
			_ = json.NewEncoder(w).Encode(aetherrf.Station{
				StationID: "sim-1", Mode: aetherrf.ModeSimulation, Version: "0.1.0", Now: time.Now().UTC(),
				Receiver: aetherrf.StationReceiver{State: "ok"},
			})
		case "/v1/discussions":
			w.Header().Set("Content-Type", "application/problem+json")
			w.WriteHeader(http.StatusConflict)
			_ = json.NewEncoder(w).Encode(aetherrf.Problem{
				Status: 409, Code: "invalid_state", Reason: "no_model", Title: "no model connected",
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	rfSvc := aetherrf.NewService(aetherrf.Config{
		BaseURL: srv.URL, Secret: "brk_tool_secret_hidden", HTTPTimeout: 2 * time.Second,
	}, nil, nil, nil)
	reg := NewInternalToolRegistry(InternalToolDeps{AetherRF: rfSvc})

	// 1. operate=true without explicit approval must return approval_required.
	raw, err := reg.Get("ask_radio_station").Handler(context.Background(), map[string]any{
		"question": "Scan FM band",
		"operate":  true,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(raw, "approval_required") {
		t.Fatalf("expected approval_required response, got %s", raw)
	}

	// 2. Read-only question with no_model returns clear user-facing JSON without leaking secret.
	raw, err = reg.Get("ask_radio_station").Handler(context.Background(), map[string]any{
		"question": "What changed?",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(raw, `"status":"no_model"`) {
		t.Fatalf("expected no_model status JSON, got %s", raw)
	}
	if strings.Contains(raw, "brk_tool_secret_hidden") {
		t.Fatal("broker secret leaked in tool result")
	}

	// 3. PlanningOnly blocks mutating aetherrf_submit_scan via aetherrf_tool.
	planCtx := WithToolInvocationContext(context.Background(), ToolInvocationContext{
		RunID: "run-plan", TeamID: "rf", AgentID: "scout", PlanningOnly: true,
	})
	raw, err = reg.Get("aetherrf_tool").Handler(planCtx, map[string]any{
		"tool":      "aetherrf_submit_scan",
		"arguments": map[string]any{"profile_id": "fm_baseline"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(raw, "approval_required") {
		t.Fatalf("expected planning block for aetherrf_submit_scan, got %s", raw)
	}
}
