package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/mycelis/core/internal/distributed"
)

func TestDistributedExecutionAPI_RBACTenantBoundaryAndDispatch(t *testing.T) {
	s := newTestServer()
	s.Distributed = distributed.NewDispatcher(distributed.NewNodeRegistry(time.Minute), nil, nil)
	s.Distributed.Local = func(_ context.Context, node distributed.ExecutionNode, req distributed.DispatchRequest) (*distributed.ExecutionResult, error) {
		return &distributed.ExecutionResult{
			Status: distributed.ResultCompleted,
			Output: map[string]any{"node": node.ID, "cap": req.Capability},
		}, nil
	}
	mux := http.NewServeMux()
	s.RegisterRoutes(mux)

	adminA := &RequestIdentity{UserID: "u-a", Username: "alice", TenantID: "tenant-a", Role: "admin"}
	opA := &RequestIdentity{UserID: "u-o", Username: "op", TenantID: "tenant-a", Role: "operator"}
	viewerB := &RequestIdentity{UserID: "u-b", Username: "bob", TenantID: "tenant-b", Role: "viewer"}

	// 1. Operator cannot register a node (admin required -> 403).
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, reqWithIdentity(http.MethodPost, "/api/v1/execution-nodes/register", `{"id":"n1","capabilities":["gpu_infer"]}`, opA))
	assertStatus(t, rr, http.StatusForbidden)

	// 2. Admin registers local_only and leaves_org nodes for tenant-a.
	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, reqWithIdentity(http.MethodPost, "/api/v1/execution-nodes/register", `{"id":"local-1","name":"Local GPU","capabilities":["gpu_infer"],"data_boundary":"local_only"}`, adminA))
	assertStatus(t, rr, http.StatusCreated)

	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, reqWithIdentity(http.MethodPost, "/api/v1/execution-nodes/register", `{"id":"remote-1","name":"Cloud Worker","capabilities":["gpu_infer"],"data_boundary":"leaves_org"}`, adminA))
	assertStatus(t, rr, http.StatusCreated)

	// 3. Cross-tenant listing returns 0 nodes for tenant-b; ?tenant_id spoofing returns 403.
	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, reqWithIdentity(http.MethodGet, "/api/v1/execution-nodes?tenant_id=tenant-a", "", viewerB))
	assertStatus(t, rr, http.StatusForbidden)

	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, reqWithIdentity(http.MethodGet, "/api/v1/execution-nodes", "", viewerB))
	assertStatus(t, rr, http.StatusOK)
	if !strings.Contains(rr.Body.String(), `"count":0`) {
		t.Fatalf("expected 0 nodes visible to tenant-b, got %s", rr.Body.String())
	}

	// 4. Operator cannot self-authorize leaves_org dispatch (403).
	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, reqWithIdentity(http.MethodPost, "/api/v1/execution-nodes/dispatch",
		`{"idempotency_key":"key-ext-1","target_node_id":"remote-1","role_id":"coder","capability":"gpu_infer","authorized_external":true}`, opA))
	assertStatus(t, rr, http.StatusForbidden)

	// 5. Operator dispatches to local-1 cleanly (200).
	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, reqWithIdentity(http.MethodPost, "/api/v1/execution-nodes/dispatch",
		`{"idempotency_key":"key-local-1","target_node_id":"local-1","role_id":"coder","capability":"gpu_infer"}`, opA))
	assertStatus(t, rr, http.StatusOK)
	if !strings.Contains(rr.Body.String(), `"status":"completed"`) {
		t.Fatalf("expected completed distributed execution result, got %s", rr.Body.String())
	}
}
