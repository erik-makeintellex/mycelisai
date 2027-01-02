package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/mycelis/core/internal/distributed"
	"github.com/mycelis/core/pkg/protocol"
)

func respondDistributedError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, distributed.ErrCrossTenantNode), errors.Is(err, distributed.ErrCapabilityDenied), errors.Is(err, distributed.ErrBoundaryBlocked):
		respondAPIError(w, err.Error(), http.StatusForbidden)
	case errors.Is(err, distributed.ErrNodeNotFound):
		respondAPIError(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, distributed.ErrNodeOffline), errors.Is(err, distributed.ErrTransportOffline):
		respondAPIError(w, err.Error(), http.StatusServiceUnavailable)
	case errors.Is(err, distributed.ErrBudgetBlocked):
		respondAPIError(w, err.Error(), http.StatusPaymentRequired)
	case errors.Is(err, distributed.ErrInvalidRequest):
		respondAPIError(w, err.Error(), http.StatusBadRequest)
	default:
		respondAPIError(w, err.Error(), http.StatusBadGateway)
	}
}

// GET /api/v1/execution-nodes
func (s *AdminServer) HandleListExecutionNodes(w http.ResponseWriter, r *http.Request) {
	identity, ok := RequireMinimumRole(w, r, "viewer", "")
	if !ok {
		return
	}
	tenantID := identity.EffectiveTenantID()
	if reqTenant := strings.TrimSpace(r.URL.Query().Get("tenant_id")); reqTenant != "" && reqTenant != tenantID {
		respondAPIError(w, "Cross-tenant execution nodes query denied", http.StatusForbidden)
		return
	}
	if s.Distributed == nil || s.Distributed.Registry == nil {
		respondAPIError(w, "Distributed execution registry unavailable", http.StatusServiceUnavailable)
		return
	}
	nodes := s.Distributed.Registry.List(tenantID)
	respondAPIJSON(w, http.StatusOK, protocol.NewAPISuccess(map[string]any{
		"nodes":  nodes,
		"count":  len(nodes),
		"tenant": tenantID,
	}))
}

// POST /api/v1/execution-nodes/register
func (s *AdminServer) HandleRegisterExecutionNode(w http.ResponseWriter, r *http.Request) {
	identity, ok := RequireMinimumRole(w, r, "admin", "")
	if !ok {
		return
	}
	if s.Distributed == nil || s.Distributed.Registry == nil {
		respondAPIError(w, "Distributed execution registry unavailable", http.StatusServiceUnavailable)
		return
	}
	var input distributed.RegisterNodeInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respondAPIError(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}
	node, err := s.Distributed.Registry.Register(identity.EffectiveTenantID(), input)
	if err != nil {
		respondDistributedError(w, err)
		return
	}
	respondAPIJSON(w, http.StatusCreated, protocol.NewAPISuccess(map[string]any{
		"node": node,
	}))
}

// POST /api/v1/execution-nodes/{id}/heartbeat
func (s *AdminServer) HandleExecutionNodeHeartbeat(w http.ResponseWriter, r *http.Request) {
	identity, ok := RequireMinimumRole(w, r, "operator", "")
	if !ok {
		return
	}
	if s.Distributed == nil || s.Distributed.Registry == nil {
		respondAPIError(w, "Distributed execution registry unavailable", http.StatusServiceUnavailable)
		return
	}
	var body struct {
		ActiveTasks int `json:"active_tasks"`
	}
	if r.Body != nil && r.ContentLength != 0 {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			respondAPIError(w, "Invalid JSON payload", http.StatusBadRequest)
			return
		}
	}
	node, err := s.Distributed.Registry.Heartbeat(identity.EffectiveTenantID(), r.PathValue("id"), body.ActiveTasks)
	if err != nil {
		respondDistributedError(w, err)
		return
	}
	respondAPIJSON(w, http.StatusOK, protocol.NewAPISuccess(map[string]any{
		"node": node,
	}))
}

// POST /api/v1/execution-nodes/dispatch
func (s *AdminServer) HandleDispatchExecutionNode(w http.ResponseWriter, r *http.Request) {
	identity, ok := RequireMinimumRole(w, r, "operator", "")
	if !ok {
		return
	}
	if s.Distributed == nil {
		respondAPIError(w, "Distributed execution dispatcher unavailable", http.StatusServiceUnavailable)
		return
	}
	var req distributed.DispatchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondAPIError(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}
	// Pin caller tenant strictly server-side and gate AuthorizedExternal to admin+.
	req.TenantID = identity.EffectiveTenantID()
	req.AuthorizedExternal = req.AuthorizedExternal && HasMinimumRole(identity, "admin")
	if req.ProjectID != "" {
		if _, ok := s.resolveValidatedProjectContext(w, r, req.ProjectID, ""); !ok {
			return
		}
	}
	result, err := s.Distributed.Dispatch(r.Context(), req)
	if err != nil {
		respondDistributedError(w, err)
		return
	}
	respondAPIJSON(w, http.StatusOK, protocol.NewAPISuccess(map[string]any{
		"result": result,
	}))
}
