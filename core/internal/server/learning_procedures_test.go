package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mycelis/core/internal/learning"
	"github.com/mycelis/core/pkg/protocol"
)

func TestLearningProcedures_ListPromoteRejectAndRBAC(t *testing.T) {
	s := newTestServer()
	home := s.organizationStore().Save(testReviewLoopHome())

	cand := s.procedureStore().RecordCandidate(home.ID, learning.ProcedureProposal{
		ID:             "proc-coder-1",
		Name:           "Coder procedure: read_file -> local_command -> write_file",
		Summary:        "Observed across 2 successful runs.",
		SpecialistRole: "Coder",
		Steps:          []string{"read_file", "local_command", "write_file"},
		EvidenceRunIDs: []string{"run-1", "run-2"},
		Confidence:     0.82,
	})
	if cand.Status != learning.ProcedureCandidate {
		t.Fatalf("expected candidate status, got %s", cand.Status)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/organizations/{id}/learning-procedures", s.handleListLearningProcedures)
	mux.HandleFunc("POST /api/v1/organizations/{id}/learning-procedures/{procedureId}/promote", s.handlePromoteLearningProcedure)
	mux.HandleFunc("POST /api/v1/organizations/{id}/learning-procedures/{procedureId}/reject", s.handleRejectLearningProcedure)

	// 1. List procedures filtered by specialist role.
	rrList := doRequest(t, mux, "GET", "/api/v1/organizations/"+home.ID+"/learning-procedures?role=Coder", "")
	assertStatus(t, rrList, http.StatusOK)
	var listResp protocol.APIResponse
	assertJSON(t, rrList, &listResp)
	items, ok := listResp.Data.([]any)
	if !ok || len(items) != 1 {
		t.Fatalf("expected 1 Coder procedure, got %+v", listResp.Data)
	}

	// 2. Viewer RBAC is forbidden from promoting a candidate procedure.
	viewerReq := httptest.NewRequest("POST", "/api/v1/organizations/"+home.ID+"/learning-procedures/proc-coder-1/promote", nil)
	viewerReq = viewerReq.WithContext(context.WithValue(viewerReq.Context(), ctxKeyIdentity, &RequestIdentity{
		UserID: "u-viewer", Username: "viewer", Role: "viewer", EffectiveRole: "viewer",
	}))
	rrForbidden := httptest.NewRecorder()
	mux.ServeHTTP(rrForbidden, viewerReq)
	assertStatus(t, rrForbidden, http.StatusForbidden)

	// 3. Admin promotes candidate procedure cleanly.
	adminReq := httptest.NewRequest("POST", "/api/v1/organizations/"+home.ID+"/learning-procedures/proc-coder-1/promote", nil)
	adminReq = adminReq.WithContext(context.WithValue(adminReq.Context(), ctxKeyIdentity, &RequestIdentity{
		UserID: "u-admin", Username: "erik-admin", Role: "admin", EffectiveRole: "admin", Scopes: []string{"*"},
	}))
	rrPromoted := httptest.NewRecorder()
	mux.ServeHTTP(rrPromoted, adminReq)
	assertStatus(t, rrPromoted, http.StatusOK)
	if !strings.Contains(rrPromoted.Body.String(), `"status":"promoted"`) || !strings.Contains(rrPromoted.Body.String(), `"promoted_by":"erik-admin"`) {
		t.Fatalf("expected promoted procedure response, got %s", rrPromoted.Body.String())
	}

	// 4. Rejecting another candidate blocks subsequent promotion with 409 Conflict.
	s.procedureStore().RecordCandidate(home.ID, learning.ProcedureProposal{
		ID: "proc-risky-2", Name: "Risky procedure", SpecialistRole: "Planner", Steps: []string{"unsafe_step"},
	})
	rejectReq := httptest.NewRequest("POST", "/api/v1/organizations/"+home.ID+"/learning-procedures/proc-risky-2/reject", strings.NewReader(`{"reason":"unsafe"}`))
	rejectReq = rejectReq.WithContext(context.WithValue(rejectReq.Context(), ctxKeyIdentity, &RequestIdentity{
		UserID: "u-admin", Username: "erik-admin", Role: "admin", EffectiveRole: "admin", Scopes: []string{"*"},
	}))
	rrReject := httptest.NewRecorder()
	mux.ServeHTTP(rrReject, rejectReq)
	assertStatus(t, rrReject, http.StatusOK)

	promoteRejectedReq := httptest.NewRequest("POST", "/api/v1/organizations/"+home.ID+"/learning-procedures/proc-risky-2/promote", nil)
	promoteRejectedReq = promoteRejectedReq.WithContext(context.WithValue(promoteRejectedReq.Context(), ctxKeyIdentity, &RequestIdentity{
		UserID: "u-admin", Username: "erik-admin", Role: "admin", EffectiveRole: "admin", Scopes: []string{"*"},
	}))
	rrConflict := httptest.NewRecorder()
	mux.ServeHTTP(rrConflict, promoteRejectedReq)
	assertStatus(t, rrConflict, http.StatusConflict)
}
