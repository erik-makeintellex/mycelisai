package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/google/uuid"
	"github.com/mycelis/core/internal/runs"
)

// scopeArtifactRequest enforces anti-spoofing tenant verification and optional
// role checks when an authenticated caller identity is present (SEC-03).
func scopeArtifactRequest(w http.ResponseWriter, r *http.Request, minRole string) (*http.Request, bool) {
	identity := IdentityFromContext(r.Context())
	if identity == nil {
		return r, true
	}
	if !HasMinimumRole(identity, minRole) {
		respondAPIError(w, "Insufficient role: "+minRole+" required", http.StatusForbidden)
		return nil, false
	}
	tenantID := identity.EffectiveTenantID()
	if reqTenant := strings.TrimSpace(r.URL.Query().Get("tenant_id")); reqTenant != "" && reqTenant != tenantID {
		respondAPIError(w, "Cross-tenant artifact query denied", http.StatusForbidden)
		return nil, false
	}
	return r.WithContext(runs.WithTenantID(r.Context(), tenantID)), true
}

// handleSaveArtifactToFolder persists a cached image artifact into the workspace.
// POST /api/v1/artifacts/{id}/save
func (s *AdminServer) handleSaveArtifactToFolder(w http.ResponseWriter, r *http.Request) {
	if s.Artifacts == nil {
		respondAPIError(w, "artifacts not initialized", http.StatusServiceUnavailable)
		return
	}
	r, ok := scopeArtifactRequest(w, r, "operator")
	if !ok {
		return
	}

	idStr := r.PathValue("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		respondAPIError(w, fmt.Sprintf("invalid id: %s", idStr), http.StatusBadRequest)
		return
	}

	var body struct {
		Folder   string `json:"folder,omitempty"`
		Filename string `json:"filename,omitempty"`
	}
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&body)
	}

	workspaceRoot := os.Getenv("MYCELIS_WORKSPACE")
	if workspaceRoot == "" {
		workspaceRoot = "./workspace"
	}
	path, err := s.Artifacts.SaveImageToWorkspace(r.Context(), id, workspaceRoot, body.Folder, body.Filename)
	if err != nil {
		respondAPIError(w, err.Error(), http.StatusBadRequest)
		return
	}

	respondJSON(w, map[string]string{
		"id":        id.String(),
		"file_path": path,
	})
}

// handleDownloadArtifact returns binary or file-backed artifact content as a download.
// GET /api/v1/artifacts/{id}/download
func (s *AdminServer) handleDownloadArtifact(w http.ResponseWriter, r *http.Request) {
	if s.Artifacts == nil {
		respondAPIError(w, "artifacts not initialized", http.StatusServiceUnavailable)
		return
	}
	r, ok := scopeArtifactRequest(w, r, "viewer")
	if !ok {
		return
	}

	idStr := r.PathValue("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		respondAPIError(w, fmt.Sprintf("invalid id: %s", idStr), http.StatusBadRequest)
		return
	}

	artifact, err := s.Artifacts.Get(r.Context(), id)
	if err != nil {
		respondAPIError(w, err.Error(), http.StatusNotFound)
		return
	}

	filename := downloadFilename(artifact)
	if resolved, ok := resolveArtifactFilePath(artifact, s.Artifacts.DataDir); ok {
		if artifact.ContentType != "" {
			w.Header().Set("Content-Type", artifact.ContentType)
		} else {
			w.Header().Set("Content-Type", "application/octet-stream")
		}
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
		http.ServeFile(w, r, resolved)
		return
	}

	body, ok, err := artifactDownloadBody(artifact)
	if err != nil {
		respondAPIError(w, err.Error(), http.StatusBadRequest)
		return
	}
	if !ok {
		respondAPIError(w, "artifact has no downloadable content", http.StatusNotFound)
		return
	}

	if artifact.ContentType != "" {
		w.Header().Set("Content-Type", artifact.ContentType)
	} else {
		w.Header().Set("Content-Type", "application/octet-stream")
	}
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}
