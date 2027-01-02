package server

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/mycelis/core/internal/cognitive"
)

// POST /api/v1/cognitive/infer
// Enforces server-derived OutboundDisclosurePolicy so callers cannot spoof
// disclosure authorization or caller_role fields over HTTP (SEC-01).
func (s *AdminServer) handleInfer(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if s.Cognitive == nil {
		http.Error(w, "Cognitive Matrix Offline", http.StatusServiceUnavailable)
		return
	}

	var dto struct {
		Profile            string                     `json:"profile"`
		Provider           string                     `json:"provider,omitempty"`
		Prompt             string                     `json:"prompt"`
		Messages           []cognitive.ChatMessage    `json:"messages,omitempty"`
		ThinkingEffort     string                     `json:"thinking_effort,omitempty"`
		Tools              []cognitive.ToolDefinition `json:"tools,omitempty"`
		AuthorizedExternal bool                       `json:"authorized_external,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		http.Error(w, "Bad JSON", http.StatusBadRequest)
		return
	}

	identity := IdentityFromContext(r.Context())
	callerRole := "viewer"
	allowExternal := false
	if identity != nil {
		callerRole = identity.Role
		// Only admin/owner principals may explicitly authorize external disclosure.
		allowExternal = dto.AuthorizedExternal && HasMinimumRole(identity, "admin")
	}

	req := cognitive.InferRequest{
		Profile:        dto.Profile,
		Provider:       dto.Provider,
		Prompt:         dto.Prompt,
		Messages:       dto.Messages,
		ThinkingEffort: dto.ThinkingEffort,
		Tools:          dto.Tools,
		Disclosure: &cognitive.OutboundDisclosurePolicy{
			DataClassification:       cognitive.ClassificationRestricted,
			ContainsConversationHist: len(dto.Messages) > 0,
			ContainsPrivateContext:   true,
			AuthorizedExternal:       allowExternal,
			CallerRole:               callerRole,
			SourceLabel:              "api_cognitive_infer",
		},
	}

	resp, err := s.Cognitive.InferWithContract(r.Context(), req)
	if err != nil {
		if blocked, ok := cognitive.IsDisclosureBlocked(err); ok {
			respondAPIError(w, blocked.Summary, http.StatusForbidden)
			return
		}
		log.Printf("Inference Failed: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	respondJSON(w, resp)
}
