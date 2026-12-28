package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/mycelis/core/internal/aetherrf"
)

// HandleAetherRFStatus returns live AetherRF station connectivity, mode
// (live/simulation), receiver state, scopes, model availability, and cursor state.
// Never returns secrets or grant tokens.
// GET /api/v1/aetherrf/status
func (s *AdminServer) HandleAetherRFStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	svc := s.AetherRF
	if svc == nil {
		svc = aetherrf.NewService(aetherrf.Config{}, nil, nil, nil)
	}
	respondJSON(w, map[string]any{
		"ok":   true,
		"data": svc.StatusSnapshot(r.Context()),
	})
}

// HandleAetherRFAsk forwards a question to the AetherRF station's own agent.
// Setting operate=true requires operate_approved=true in the request body.
// POST /api/v1/aetherrf/ask
func (s *AdminServer) HandleAetherRFAsk(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.AetherRF == nil || !s.AetherRF.Enabled() {
		respondError(w, "AetherRF station connector is not configured", http.StatusServiceUnavailable)
		return
	}

	var body struct {
		Question        string `json:"question"`
		ObservationID   string `json:"observation_id,omitempty"`
		HighlightID     string `json:"highlight_id,omitempty"`
		FrequencyHz     int64  `json:"frequency_hz,omitempty"`
		Depth           string `json:"depth,omitempty"`
		DiscussionID    string `json:"discussion_id,omitempty"`
		Operate         bool   `json:"operate,omitempty"`
		OperateApproved bool   `json:"operate_approved,omitempty"`
		RunID           string `json:"run_id,omitempty"`
		TeamID          string `json:"team_id,omitempty"`
		AgentID         string `json:"agent_id,omitempty"`
		IdempotencyKey  string `json:"idempotency_key,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		respondError(w, "invalid JSON body", http.StatusBadRequest)
		return
	}

	res, err := s.AetherRF.AskStation(r.Context(), aetherrf.AskInput{
		Question:        body.Question,
		ObservationID:   body.ObservationID,
		HighlightID:     body.HighlightID,
		FrequencyHz:     body.FrequencyHz,
		Depth:           body.Depth,
		DiscussionID:    body.DiscussionID,
		Operate:         body.Operate,
		OperateApproved: body.OperateApproved,
		RunID:           body.RunID,
		TeamID:          body.TeamID,
		AgentID:         body.AgentID,
		IdempotencyKey:  body.IdempotencyKey,
	})
	if err != nil {
		writeAetherRFAPIError(w, err)
		return
	}
	respondJSON(w, map[string]any{
		"ok":   true,
		"data": res,
	})
}

// HandleAetherRFRevokeGrants revokes a specific grant_id or all grants for run_id.
// POST /api/v1/aetherrf/grants/revoke
func (s *AdminServer) HandleAetherRFRevokeGrants(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.AetherRF == nil || !s.AetherRF.Enabled() {
		respondError(w, "AetherRF station connector is not configured", http.StatusServiceUnavailable)
		return
	}
	var body struct {
		GrantID string `json:"grant_id,omitempty"`
		RunID   string `json:"run_id,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		respondError(w, "invalid JSON body", http.StatusBadRequest)
		return
	}
	if id := strings.TrimSpace(body.GrantID); id != "" {
		revoked, err := s.AetherRF.Grants().RevokeGrant(r.Context(), id)
		if err != nil {
			writeAetherRFAPIError(w, err)
			return
		}
		respondJSON(w, map[string]any{"ok": true, "data": revoked})
		return
	}
	if runID := strings.TrimSpace(body.RunID); runID != "" {
		count, err := s.AetherRF.Grants().RevokeForRun(r.Context(), runID)
		if err != nil {
			writeAetherRFAPIError(w, err)
			return
		}
		respondJSON(w, map[string]any{"ok": true, "revoked_count": count})
		return
	}
	respondError(w, "grant_id or run_id is required", http.StatusBadRequest)
}

// HandleAetherRFEventState returns the stored event follower cursor and gap count.
// GET /api/v1/aetherrf/events/state
func (s *AdminServer) HandleAetherRFEventState(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	svc := s.AetherRF
	if svc == nil {
		svc = aetherrf.NewService(aetherrf.Config{}, nil, nil, nil)
	}
	respondJSON(w, map[string]any{
		"ok":   true,
		"data": svc.Follower().State(r.Context()),
	})
}

func writeAetherRFAPIError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, aetherrf.ErrOperateApproval):
		respondError(w, err.Error(), http.StatusForbidden)
	case errors.Is(err, aetherrf.ErrBadRequest):
		respondError(w, err.Error(), http.StatusBadRequest)
	case errors.Is(err, aetherrf.ErrUnauthenticated):
		respondError(w, err.Error(), http.StatusUnauthorized)
	case errors.Is(err, aetherrf.ErrForbidden):
		respondError(w, err.Error(), http.StatusForbidden)
	case errors.Is(err, aetherrf.ErrNotFound):
		respondError(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, aetherrf.ErrInvalidState), errors.Is(err, aetherrf.ErrIdempotencyConflict):
		respondError(w, err.Error(), http.StatusConflict)
	case errors.Is(err, aetherrf.ErrDeclined):
		respondError(w, err.Error(), http.StatusUnprocessableEntity)
	case errors.Is(err, aetherrf.ErrBudgetExhausted):
		respondError(w, err.Error(), http.StatusTooManyRequests)
	default:
		respondError(w, err.Error(), http.StatusServiceUnavailable)
	}
}
