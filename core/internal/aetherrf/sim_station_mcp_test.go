package aetherrf

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

func (s *simStation) handleStartDiscussion(w http.ResponseWriter, r *http.Request, isBroker bool) {
	if !isBroker {
		s.writeProblem(w, http.StatusForbidden, "forbidden", "", "discuss requires broker login")
		return
	}
	if !s.modelConnected {
		s.writeProblem(w, http.StatusConflict, "invalid_state", "no_model", "no station model configured")
		return
	}
	var req DiscussionRequest
	_ = json.NewDecoder(r.Body).Decode(&req)
	id := fmt.Sprintf("dis_%d", len(s.discussions)+1)
	now := time.Now().UTC()
	about := DiscussionAbout{}
	if req.About != nil {
		about = *req.About
	}
	disc := &Discussion{
		ID: id, About: about, Connection: "local-ollama", State: "answering",
		CreatedAt: now, UpdatedAt: now, ExpiresAt: now.Add(time.Hour),
		Turns: []DiscussionTurn{{
			Question: req.Question, Depth: req.Depth, State: "answered", Model: "qwen2.5:7b",
			AskedAt: now, LookedUp: true, Operate: req.Operate,
			Parts: []AnswerPart{
				{Text: "FM carrier peak observed at 98.5 MHz ", Kind: "text"},
				{Text: "[1]", Kind: "source", Source: 1},
				{Text: " with unverified note ", Kind: "text"},
				{Text: "[9]", Kind: "unknown_source"},
				{Text: " and 42 dBm claim.", Kind: "not_found"},
			},
			Proposals: []ScanProposal{{ProfileID: "fm_baseline", Title: "FM Baseline", Why: "Check persistence", MayStart: false}},
		}},
		Sources: []DiscussionSource{{
			Number: 1, Title: "FM baseline scan", Tool: "aetherrf_read_observations",
			Arguments: map[string]any{"observation_id": "obs_sim_001"}, At: now,
		}},
	}
	s.discussions[id] = disc
	w.WriteHeader(http.StatusAccepted)
	_ = json.NewEncoder(w).Encode(disc)
}

func (s *simStation) handleGetDiscussion(w http.ResponseWriter, r *http.Request) {
	if s.rejectWaitSeconds && r.URL.Query().Get("wait_seconds") != "" {
		s.writeProblem(w, http.StatusBadRequest, "invalid_parameter", "", "wait_seconds not supported")
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/v1/discussions/")
	disc, ok := s.discussions[id]
	if !ok {
		s.writeProblem(w, http.StatusNotFound, "not_found", "", "discussion not found")
		return
	}
	disc.State = "answered"
	_ = json.NewEncoder(w).Encode(disc)
}

func (s *simStation) handleMCP(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Origin") != "" {
		s.seenOriginHeader = true
	}
	if !s.mcpEnabled {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	tok := s.authToken(r)
	grant := s.tokenToGrant[tok]
	if tok != s.brokerSecret && (grant == nil || grant.State != "active") {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	var rpc struct {
		ID     any            `json:"id"`
		Method string         `json:"method"`
		Params map[string]any `json:"params"`
	}
	_ = json.NewDecoder(r.Body).Decode(&rpc)
	w.Header().Set("Content-Type", "application/json")
	switch rpc.Method {
	case "initialize":
		_ = json.NewEncoder(w).Encode(map[string]any{
			"jsonrpc": "2.0", "id": rpc.ID,
			"result": map[string]any{
				"protocolVersion": "2025-03-26", "capabilities": map[string]any{"tools": map[string]any{}},
				"serverInfo": map[string]any{"name": "aetherrf-sim", "version": "0.1.0"},
			},
		})
	case "notifications/initialized":
		w.WriteHeader(http.StatusAccepted)
	case "tools/list":
		_ = json.NewEncoder(w).Encode(map[string]any{
			"jsonrpc": "2.0", "id": rpc.ID,
			"result": map[string]any{"tools": []map[string]any{
				{"name": "aetherrf_get_status", "description": "Get station status", "inputSchema": map[string]any{"type": "object"}},
				{"name": "aetherrf_submit_scan", "description": "Submit scan", "inputSchema": map[string]any{"type": "object"}},
			}},
		})
	case "tools/call":
		name, _ := rpc.Params["name"].(string)
		if name == "aetherrf_get_status" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"jsonrpc": "2.0", "id": rpc.ID,
				"result": map[string]any{
					"content":           []map[string]any{{"type": "text", "text": `{"mode":"simulation","receiver":"ok","held_by":"nobody"}`}},
					"structuredContent": map[string]any{"mode": ModeSimulation, "receiver": "ok", "held_by": "nobody"},
				},
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"jsonrpc": "2.0", "id": rpc.ID,
			"result": map[string]any{
				"content":           []map[string]any{{"type": "text", "text": `{"mode":"simulation","observation_id":"obs_sim_mcp_1","job":{"id":"job_mcp_1","state":"succeeded","observation_id":"obs_sim_mcp_1"}}`}},
				"structuredContent": map[string]any{"mode": ModeSimulation, "observation_id": "obs_sim_mcp_1", "job": map[string]any{"id": "job_mcp_1", "state": "succeeded", "observation_id": "obs_sim_mcp_1"}},
			},
		})
	}
}
