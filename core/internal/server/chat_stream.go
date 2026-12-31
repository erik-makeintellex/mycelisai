package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/mycelis/core/internal/cognitive"
)

type chatStreamRequest struct {
	Profile        string                     `json:"profile,omitempty"`
	Provider       string                     `json:"provider,omitempty"`
	Prompt         string                     `json:"prompt,omitempty"`
	Messages       []cognitive.ChatMessage    `json:"messages,omitempty"`
	ThinkingEffort string                     `json:"thinking_effort,omitempty"`
	Tools          []cognitive.ToolDefinition `json:"tools,omitempty"`
	AuthorizedExt  bool                       `json:"authorized_external,omitempty"`
}

// POST /api/v1/chat/stream
// Streams incremental tokens, thinking deltas, and mid-stream tool call notifications
// as Server-Sent Events (text/event-stream) while enforcing outbound disclosure boundaries.
func (s *AdminServer) HandleChatStream(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondAPIError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.Cognitive == nil {
		respondAPIError(w, "Cognitive engine offline — cannot stream response", http.StatusServiceUnavailable)
		return
	}

	var reqBody chatStreamRequest
	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		respondAPIError(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(reqBody.Prompt) == "" && len(reqBody.Messages) == 0 {
		respondAPIError(w, "prompt or messages is required", http.StatusBadRequest)
		return
	}

	profile := strings.TrimSpace(reqBody.Profile)
	if profile == "" {
		profile = "chat"
	}

	callerRole := "operator"
	if identity := IdentityFromContext(r.Context()); identity != nil && strings.TrimSpace(identity.Role) != "" {
		callerRole = identity.Role
	}

	inferReq := cognitive.InferRequest{
		Profile:        profile,
		Provider:       strings.TrimSpace(reqBody.Provider),
		Prompt:         reqBody.Prompt,
		Messages:       reqBody.Messages,
		ThinkingEffort: strings.TrimSpace(reqBody.ThinkingEffort),
		Tools:          reqBody.Tools,
		Disclosure: &cognitive.OutboundDisclosurePolicy{
			DataClassification:       cognitive.ClassificationRestricted,
			ContainsConversationHist: len(reqBody.Messages) > 0,
			ContainsPrivateContext:   true,
			AuthorizedExternal:       reqBody.AuthorizedExt,
			CallerRole:               callerRole,
			SourceLabel:              "api_chat_stream",
		},
	}

	flusher, _ := w.(http.Flusher)
	headersWritten := false
	writeSSEHeaders := func() {
		if headersWritten {
			return
		}
		headersWritten = true
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")
		w.Header().Set("X-Accel-Buffering", "no")
		w.WriteHeader(http.StatusOK)
	}

	_, err := s.Cognitive.InferStreamWithContract(r.Context(), inferReq, func(chunk cognitive.StreamChunk) error {
		writeSSEHeaders()
		raw, mErr := json.Marshal(chunk)
		if mErr != nil {
			return mErr
		}
		if _, wErr := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", chunk.Kind, string(raw)); wErr != nil {
			return wErr
		}
		if flusher != nil {
			flusher.Flush()
		}
		return nil
	})
	if err != nil {
		if !headersWritten {
			if blocked, ok := cognitive.IsDisclosureBlocked(err); ok {
				respondAPIError(w, blocked.Summary, http.StatusForbidden)
				return
			}
			respondAPIError(w, err.Error(), http.StatusBadGateway)
			return
		}
		raw, _ := json.Marshal(cognitive.StreamChunk{Kind: cognitive.StreamEventError, Error: err.Error(), Done: true})
		_, _ = fmt.Fprintf(w, "event: error\ndata: %s\n\n", string(raw))
		if flusher != nil {
			flusher.Flush()
		}
	}
}
