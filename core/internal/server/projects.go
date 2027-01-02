package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/mycelis/core/internal/projects"
	"github.com/mycelis/core/pkg/protocol"
)

// requireProjectCaller enforces fail-closed authentication, role minimum, and
// anti-spoofing tenant verification for all /api/v1/projects endpoints.
func requireProjectCaller(w http.ResponseWriter, r *http.Request, minRole string) (*RequestIdentity, string, bool) {
	identity, ok := RequireMinimumRole(w, r, minRole, "")
	if !ok {
		return nil, "", false
	}
	tenantID := identity.EffectiveTenantID()
	if reqTenant := strings.TrimSpace(r.URL.Query().Get("tenant_id")); reqTenant != "" && reqTenant != tenantID {
		respondAPIError(w, "Cross-tenant project query denied", http.StatusForbidden)
		return nil, "", false
	}
	return identity, tenantID, true
}

func respondProjectError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, projects.ErrStoreUnavailable):
		respondAPIError(w, "Projects store unavailable — database offline", http.StatusServiceUnavailable)
	case errors.Is(err, projects.ErrUnauthorizedOrg), errors.Is(err, projects.ErrUnauthorizedChannel), errors.Is(err, projects.ErrCrossTenantDenied):
		respondAPIError(w, err.Error(), http.StatusForbidden)
	case errors.Is(err, projects.ErrProjectArchived):
		respondAPIError(w, err.Error(), http.StatusConflict)
	case errors.Is(err, projects.ErrNotFound), errors.Is(err, projects.ErrSubscriptionNotFound):
		respondAPIError(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, projects.ErrInvalidInput):
		respondAPIError(w, err.Error(), http.StatusBadRequest)
	default:
		respondAPIError(w, "Project operation failed", http.StatusInternalServerError)
	}
}

// GET /api/v1/projects
func (s *AdminServer) HandleListProjects(w http.ResponseWriter, r *http.Request) {
	_, tenantID, ok := requireProjectCaller(w, r, "viewer")
	if !ok {
		return
	}
	if s.Projects == nil {
		respondProjectError(w, projects.ErrStoreUnavailable)
		return
	}

	limit := 50
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			limit = parsed
		}
	}
	includeArchived := strings.EqualFold(strings.TrimSpace(r.URL.Query().Get("include_archived")), "true")
	items, err := s.Projects.List(r.Context(), tenantID, projects.ListFilter{
		Status:          strings.TrimSpace(r.URL.Query().Get("status")),
		IncludeArchived: includeArchived,
		OrganizationID:  strings.TrimSpace(r.URL.Query().Get("organization_id")),
		Limit:           limit,
	})
	if err != nil {
		respondProjectError(w, err)
		return
	}
	respondAPIJSON(w, http.StatusOK, protocol.NewAPISuccess(map[string]any{
		"projects": items,
		"count":    len(items),
		"tenant":   tenantID,
	}))
}

// POST /api/v1/projects
func (s *AdminServer) HandleCreateProject(w http.ResponseWriter, r *http.Request) {
	identity, tenantID, ok := requireProjectCaller(w, r, "operator")
	if !ok {
		return
	}
	if s.Projects == nil {
		respondProjectError(w, projects.ErrStoreUnavailable)
		return
	}

	var input projects.CreateInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respondAPIError(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}
	createdBy := strings.TrimSpace(identity.Username)
	if createdBy == "" {
		createdBy = identity.UserID
	}

	project, err := s.Projects.Create(r.Context(), tenantID, createdBy, input)
	if err != nil {
		respondProjectError(w, err)
		return
	}
	respondAPIJSON(w, http.StatusCreated, protocol.NewAPISuccess(map[string]any{
		"project": project,
	}))
}

// GET /api/v1/projects/{id}
func (s *AdminServer) HandleGetProject(w http.ResponseWriter, r *http.Request) {
	_, tenantID, ok := requireProjectCaller(w, r, "viewer")
	if !ok {
		return
	}
	if s.Projects == nil {
		respondProjectError(w, projects.ErrStoreUnavailable)
		return
	}

	id := strings.TrimSpace(r.PathValue("id"))
	project, err := s.Projects.Get(r.Context(), tenantID, id)
	if err != nil {
		respondProjectError(w, err)
		return
	}
	respondAPIJSON(w, http.StatusOK, protocol.NewAPISuccess(map[string]any{
		"project": project,
	}))
}

// PATCH /api/v1/projects/{id}
func (s *AdminServer) HandleUpdateProject(w http.ResponseWriter, r *http.Request) {
	_, tenantID, ok := requireProjectCaller(w, r, "operator")
	if !ok {
		return
	}
	if s.Projects == nil {
		respondProjectError(w, projects.ErrStoreUnavailable)
		return
	}

	var input projects.UpdateInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respondAPIError(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}

	id := strings.TrimSpace(r.PathValue("id"))
	project, err := s.Projects.Update(r.Context(), tenantID, id, input)
	if err != nil {
		respondProjectError(w, err)
		return
	}
	respondAPIJSON(w, http.StatusOK, protocol.NewAPISuccess(map[string]any{
		"project": project,
	}))
}

// POST /api/v1/projects/{id}/archive
func (s *AdminServer) HandleArchiveProject(w http.ResponseWriter, r *http.Request) {
	_, tenantID, ok := requireProjectCaller(w, r, "operator")
	if !ok {
		return
	}
	if s.Projects == nil {
		respondProjectError(w, projects.ErrStoreUnavailable)
		return
	}

	id := strings.TrimSpace(r.PathValue("id"))
	project, err := s.Projects.Archive(r.Context(), tenantID, id)
	if err != nil {
		respondProjectError(w, err)
		return
	}
	respondAPIJSON(w, http.StatusOK, protocol.NewAPISuccess(map[string]any{
		"project": project,
	}))
}
