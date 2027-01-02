package server

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/mycelis/core/internal/a2a"
	"github.com/mycelis/core/internal/cognitive"
	"github.com/mycelis/core/pkg/protocol"
)

func (s *AdminServer) requireA2AVersion(w http.ResponseWriter, r *http.Request) bool {
	if err := a2a.ValidateVersionHeader(r.Header.Get(a2a.VersionHeader)); err != nil {
		w.Header().Set(a2a.VersionHeader, a2a.SupportedVersion)
		respondAPIError(w, err.Error(), http.StatusBadRequest)
		return false
	}
	w.Header().Set(a2a.VersionHeader, a2a.SupportedVersion)
	return true
}

// GET /.well-known/agent-card.json
func (s *AdminServer) HandleAgentCard(w http.ResponseWriter, r *http.Request) {
	teamsDir := strings.TrimSpace(os.Getenv("MYCELIS_TEAMS_DIR"))
	if teamsDir == "" {
		teamsDir = "config/teams"
	}
	skills, _ := a2a.LoadStandingTeamSkills(teamsDir)

	baseURL := strings.TrimSpace(os.Getenv("MYCELIS_A2A_PUBLIC_URL"))
	if baseURL == "" && r.Host != "" {
		scheme := "http"
		if r.TLS != nil {
			scheme = "https"
		}
		baseURL = scheme + "://" + r.Host
	}
	card := a2a.BuildAgentCard(a2a.CardConfig{
		Name:    strings.TrimSpace(os.Getenv("MYCELIS_A2A_AGENT_NAME")),
		BaseURL: baseURL,
		Version: "1.2.7",
		OrgName: "Mycelis",
	}, skills, nil)

	if secret := strings.TrimSpace(os.Getenv("MYCELIS_A2A_JWS_SECRET")); secret != "" {
		_ = a2a.SignAgentCardJWS(card, []byte(secret), "mycelis-a2a-v1")
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set(a2a.VersionHeader, a2a.SupportedVersion)
	_ = json.NewEncoder(w).Encode(card)
}

// POST /api/v1/a2a/rpc (JSON-RPC 2.0 binding for SendMessage / GetTask)
func (s *AdminServer) HandleA2AJSONRPC(w http.ResponseWriter, r *http.Request) {
	if !s.requireA2AVersion(w, r) {
		return
	}
	var rpcReq a2a.JSONRPCRequest
	if err := json.NewDecoder(r.Body).Decode(&rpcReq); err != nil {
		writeJSONRPCError(w, nil, -32700, "invalid JSON-RPC payload", http.StatusBadRequest)
		return
	}

	switch strings.TrimSpace(rpcReq.Method) {
	case "SendMessage", "message/send":
		raw, _ := json.Marshal(rpcReq.Params)
		var sendReq a2a.SendMessageRequest
		if err := json.Unmarshal(raw, &sendReq); err != nil {
			writeJSONRPCError(w, rpcReq.ID, -32602, "invalid SendMessage params", http.StatusBadRequest)
			return
		}
		task, statusCode, errMsg := s.executeA2AMessage(w, r, sendReq)
		if errMsg != "" {
			writeJSONRPCError(w, rpcReq.ID, -32000, errMsg, statusCode)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(a2a.JSONRPCResponse{JSONRPC: "2.0", ID: rpcReq.ID, Result: task})
	case "GetTask", "tasks/get":
		taskID, _ := rpcReq.Params["id"].(string)
		if strings.TrimSpace(taskID) == "" {
			taskID, _ = rpcReq.Params["taskId"].(string)
		}
		task, statusCode, errMsg := s.loadAuthorizedA2ATask(w, r, taskID)
		if errMsg != "" {
			writeJSONRPCError(w, rpcReq.ID, -32000, errMsg, statusCode)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(a2a.JSONRPCResponse{JSONRPC: "2.0", ID: rpcReq.ID, Result: task})
	default:
		writeJSONRPCError(w, rpcReq.ID, -32601, a2a.ErrUnknownMethod.Error(), http.StatusBadRequest)
	}
}

// POST /api/v1/a2a/messages (HTTP+JSON SendMessage)
func (s *AdminServer) HandleA2ASendMessage(w http.ResponseWriter, r *http.Request) {
	if !s.requireA2AVersion(w, r) {
		return
	}
	var req a2a.SendMessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondAPIError(w, a2a.ErrInvalidPayload.Error(), http.StatusBadRequest)
		return
	}
	task, statusCode, errMsg := s.executeA2AMessage(w, r, req)
	if errMsg != "" {
		if statusCode > 0 {
			respondAPIError(w, errMsg, statusCode)
		}
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(task)
}

// GET /api/v1/a2a/tasks/{id} (also supports AIP/A2A suffix {id}:subscribe)
func (s *AdminServer) HandleA2AGetTask(w http.ResponseWriter, r *http.Request) {
	rawID := strings.TrimSpace(r.PathValue("id"))
	if strings.HasSuffix(rawID, ":subscribe") {
		s.handleA2ASubscribeByID(w, r, strings.TrimSuffix(rawID, ":subscribe"))
		return
	}
	if !s.requireA2AVersion(w, r) {
		return
	}
	task, statusCode, errMsg := s.loadAuthorizedA2ATask(w, r, rawID)
	if errMsg != "" {
		if statusCode > 0 {
			respondAPIError(w, errMsg, statusCode)
		}
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(task)
}

func (s *AdminServer) executeA2AMessage(w http.ResponseWriter, r *http.Request, req a2a.SendMessageRequest) (*a2a.Task, int, string) {
	identity, ok := RequireMinimumRole(w, r, "operator", "")
	if !ok {
		return nil, 0, "unauthorized"
	}
	prompt := req.Message.TextContent()
	if prompt == "" {
		return nil, http.StatusBadRequest, "A2A message text part is required"
	}
	pctx, ok := s.resolveValidatedProjectContext(w, r, req.ProjectID, prompt)
	if !ok {
		return nil, 0, "project validation failed"
	}
	if s.Cognitive == nil {
		return nil, http.StatusServiceUnavailable, "Cognitive engine unavailable"
	}
	resp, err := s.Cognitive.InferWithContract(r.Context(), cognitive.InferRequest{
		Profile: "chat",
		Prompt:  composeA2APrompt(prompt, pctx),
		Disclosure: &cognitive.OutboundDisclosurePolicy{
			DataClassification:     cognitive.ClassificationRestricted,
			ContainsRecalledMemory: pctx != nil && pctx.RecalledCount > 0,
			ContainsPrivateContext: pctx != nil,
			AuthorizedExternal:     false,
			CallerRole:             identity.Role,
			SourceLabel:            "a2a_send_message",
		},
	})
	if err != nil {
		if blocked, ok := cognitive.IsDisclosureBlocked(err); ok {
			return nil, http.StatusForbidden, blocked.Summary
		}
		return nil, http.StatusBadGateway, err.Error()
	}
	return &a2a.Task{
		ID:        uuid.New().String(),
		ContextID: strings.TrimSpace(req.Message.ContextID),
		TenantID:  identity.EffectiveTenantID(),
		ProjectID: strings.TrimSpace(req.ProjectID),
		Status: a2a.TaskStatus{
			State:     "COMPLETED",
			Timestamp: time.Now().UTC(),
			Message:   &a2a.Message{Role: "agent", Parts: []a2a.Part{{Kind: "text", Text: resp.Text}}},
		},
		Metadata: map[string]any{"provider": resp.Provider, "model": resp.ModelUsed},
	}, http.StatusOK, ""
}

func (s *AdminServer) loadAuthorizedA2ATask(w http.ResponseWriter, r *http.Request, rawID string) (*a2a.Task, int, string) {
	identity, ok := RequireMinimumRole(w, r, "viewer", "")
	if !ok {
		return nil, 0, "unauthorized"
	}
	taskID := strings.TrimSpace(rawID)
	if taskID == "" {
		return nil, http.StatusBadRequest, "task id is required"
	}
	if s.Runs == nil {
		return nil, http.StatusServiceUnavailable, "runs store unavailable"
	}
	run, err := s.Runs.GetRun(r.Context(), taskID)
	if err != nil {
		return nil, http.StatusNotFound, "task not found"
	}
	if strings.TrimSpace(run.TenantID) != identity.EffectiveTenantID() {
		return nil, http.StatusNotFound, "task not found"
	}
	var evs []protocol.MissionEventEnvelope
	if s.Events != nil {
		evs, _ = s.Events.GetRunTimeline(r.Context(), run.ID)
	}
	return a2a.BuildTaskFromRun(run, evs, ""), http.StatusOK, ""
}

func writeJSONRPCError(w http.ResponseWriter, id any, code int, msg string, httpStatus int) {
	if httpStatus <= 0 {
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(httpStatus)
	_ = json.NewEncoder(w).Encode(a2a.JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      id,
		Error:   &a2a.JSONRPCError{Code: code, Message: msg},
	})
}
