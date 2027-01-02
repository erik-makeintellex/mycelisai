package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/mycelis/core/internal/a2a"
	"github.com/mycelis/core/internal/cognitive"
	"github.com/mycelis/core/pkg/protocol"
)

// POST /api/v1/a2a/messages:stream (HTTP+JSON SendStreamingMessage over SSE)
func (s *AdminServer) HandleA2ASendStreamingMessage(w http.ResponseWriter, r *http.Request) {
	if !s.requireA2AVersion(w, r) {
		return
	}
	identity, ok := RequireMinimumRole(w, r, "operator", "")
	if !ok {
		return
	}
	var req a2a.SendMessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondAPIError(w, a2a.ErrInvalidPayload.Error(), http.StatusBadRequest)
		return
	}
	prompt := req.Message.TextContent()
	if prompt == "" {
		respondAPIError(w, "A2A message text part is required", http.StatusBadRequest)
		return
	}
	pctx, ok := s.resolveValidatedProjectContext(w, r, req.ProjectID, prompt)
	if !ok {
		return
	}
	if s.Cognitive == nil {
		respondAPIError(w, "Cognitive engine unavailable", http.StatusServiceUnavailable)
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		respondAPIError(w, "Streaming unsupported", http.StatusInternalServerError)
		return
	}

	taskID := uuid.New().String()
	ctxID := strings.TrimSpace(req.Message.ContextID)
	if ctxID == "" {
		ctxID = taskID
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	writeA2ASSE(w, flusher, a2a.StatusUpdateEvent{
		Kind: "statusUpdate", TaskID: taskID, ContextID: ctxID,
		Status: a2a.TaskStatus{State: "WORKING", Timestamp: time.Now().UTC()},
	})

	inferReq := cognitive.InferRequest{
		Profile: "chat",
		Prompt:  composeA2APrompt(prompt, pctx),
		Disclosure: &cognitive.OutboundDisclosurePolicy{
			DataClassification:     cognitive.ClassificationRestricted,
			ContainsRecalledMemory: pctx != nil && pctx.RecalledCount > 0,
			ContainsPrivateContext: pctx != nil,
			AuthorizedExternal:     false,
			CallerRole:             identity.Role,
			SourceLabel:            "a2a_send_streaming_message",
		},
	}
	_, err := s.Cognitive.InferStreamWithContract(r.Context(), inferReq, func(chunk cognitive.StreamChunk) error {
		if chunk.Kind == cognitive.StreamEventToken && chunk.Delta != "" {
			writeA2ASSE(w, flusher, a2a.ArtifactUpdateEvent{
				Kind: "artifactUpdate", TaskID: taskID, ContextID: ctxID,
				Artifact: a2a.Artifact{
					ArtifactID: taskID + "-out",
					Name:       "response",
					Parts:      []a2a.Part{{Kind: "text", Text: chunk.Delta}},
				},
				Append: true,
			})
		}
		return nil
	})
	if err != nil {
		writeA2ASSE(w, flusher, a2a.StatusUpdateEvent{
			Kind: "statusUpdate", TaskID: taskID, ContextID: ctxID,
			Status: a2a.TaskStatus{
				State:     "FAILED",
				Timestamp: time.Now().UTC(),
				Message:   &a2a.Message{Role: "agent", Parts: []a2a.Part{{Kind: "text", Text: err.Error()}}},
			},
			Final: true,
		})
		return
	}
	writeA2ASSE(w, flusher, a2a.StatusUpdateEvent{
		Kind: "statusUpdate", TaskID: taskID, ContextID: ctxID,
		Status: a2a.TaskStatus{State: "COMPLETED", Timestamp: time.Now().UTC()},
		Final:  true,
	})
}

// GET /api/v1/a2a/tasks/{id}/subscribe or /api/v1/a2a/tasks/{id}:subscribe
func (s *AdminServer) HandleA2ASubscribeTask(w http.ResponseWriter, r *http.Request) {
	s.handleA2ASubscribeByID(w, r, r.PathValue("id"))
}

func (s *AdminServer) handleA2ASubscribeByID(w http.ResponseWriter, r *http.Request, rawID string) {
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
	flusher, ok := w.(http.Flusher)
	if !ok {
		respondAPIError(w, "Streaming unsupported", http.StatusInternalServerError)
		return
	}

	afterEventID := strings.TrimSpace(r.Header.Get("Last-Event-ID"))
	if afterEventID == "" {
		afterEventID = strings.TrimSpace(r.URL.Query().Get("after"))
	}
	var evs []protocol.MissionEventEnvelope
	if s.Events != nil {
		evs, _ = s.Events.GetRunTimeline(r.Context(), task.ID)
	}
	updates := a2a.ReplayUpdatesFromEvents(task.ID, task.ContextID, evs, afterEventID)

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	for _, upd := range updates {
		writeA2ASSE(w, flusher, upd)
	}
	writeA2ASSE(w, flusher, a2a.StatusUpdateEvent{
		Kind: "statusUpdate", TaskID: task.ID, ContextID: task.ContextID,
		Status: task.Status, Final: a2a.IsTerminalA2AState(task.Status.State),
	})
}

// GET /api/v1/telemetry/genai (tenant-scoped OpenTelemetry GenAI span inspection)
func (s *AdminServer) HandleListGenAISpans(w http.ResponseWriter, r *http.Request) {
	identity, ok := RequireMinimumRole(w, r, "viewer", "")
	if !ok {
		return
	}
	tenantID := identity.EffectiveTenantID()
	if reqTenant := strings.TrimSpace(r.URL.Query().Get("tenant_id")); reqTenant != "" && reqTenant != tenantID {
		respondAPIError(w, "Cross-tenant telemetry query denied", http.StatusForbidden)
		return
	}
	limit := 50
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			limit = parsed
		}
	}
	var spans any = []any{}
	count := 0
	if s.GenAI != nil {
		list := s.GenAI.RecentSpans(tenantID, strings.TrimSpace(r.URL.Query().Get("run_id")), limit)
		spans = list
		count = len(list)
	}
	respondAPIJSON(w, http.StatusOK, protocol.NewAPISuccess(map[string]any{
		"spans":  spans,
		"count":  count,
		"tenant": tenantID,
	}))
}

func composeA2APrompt(prompt string, pctx *resolvedProjectContext) string {
	if pctx == nil || strings.TrimSpace(pctx.ContextBlock) == "" {
		return prompt
	}
	return pctx.ContextBlock + "\n\n[USER MESSAGE]\n" + prompt
}

func writeA2ASSE(w http.ResponseWriter, flusher http.Flusher, payload any) {
	data, err := json.Marshal(payload)
	if err != nil {
		return
	}
	_, _ = fmt.Fprintf(w, "data: %s\n\n", data)
	flusher.Flush()
}
