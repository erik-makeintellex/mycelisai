package distributed

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/mycelis/core/pkg/protocol"
)

type stubEmitter struct {
	types []protocol.EventType
}

func (s *stubEmitter) Emit(_ context.Context, _ string, evType protocol.EventType, _ protocol.EventSeverity, _, _ string, _ map[string]any) (string, error) {
	s.types = append(s.types, evType)
	return "ev-1", nil
}

type stubBudget struct {
	fail bool
}

func (b *stubBudget) CheckAndCharge(_ context.Context, _ string, _ int64) error {
	if b.fail {
		return errors.New("max_tokens ceiling reached")
	}
	return nil
}

func TestRegistry_TenantIsolationWildcardDenyAndHeartbeatTTL(t *testing.T) {
	reg := NewNodeRegistry(10 * time.Second)
	base := time.Date(2027, 1, 2, 10, 0, 0, 0, time.UTC)
	reg.nowFn = func() time.Time { return base }

	// Wildcard capability '*' must be stripped -> fail closed.
	if _, err := reg.Register("tenant-a", RegisterNodeInput{ID: "node-wild", Capabilities: []string{"*"}}); !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("expected wildcard capability rejection, got %v", err)
	}

	node, err := reg.Register("tenant-a", RegisterNodeInput{
		ID:           "gpu-worker-1",
		Name:         "Local RTX Worker",
		Capabilities: []string{"gpu_infer", "sandbox_exec"},
		TrustClass:   TrustLocalTrusted,
		DataBoundary: BoundaryLocalOnly,
	})
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if node.Status != NodeStatusOnline {
		t.Fatalf("expected online node, got %s", node.Status)
	}

	// Cross-tenant get/list/re-register must fail closed.
	if _, err := reg.Get("tenant-b", "gpu-worker-1"); !errors.Is(err, ErrCrossTenantNode) {
		t.Fatalf("expected ErrCrossTenantNode for tenant-b, got %v", err)
	}
	if list := reg.List("tenant-b"); len(list) != 0 {
		t.Fatalf("expected 0 nodes for tenant-b, got %d", len(list))
	}

	// Advance past TTL -> node transitions to offline automatically.
	reg.nowFn = func() time.Time { return base.Add(30 * time.Second) }
	stale, err := reg.Get("tenant-a", "gpu-worker-1")
	if err != nil || stale.Status != NodeStatusOffline {
		t.Fatalf("expected stale node offline, got %+v (err=%v)", stale, err)
	}
}

func TestDispatcher_PolicyBoundaryIdempotencyBudgetAndEvents(t *testing.T) {
	reg := NewNodeRegistry(time.Minute)
	_, _ = reg.Register("tenant-a", RegisterNodeInput{
		ID:           "local-gpu",
		Capabilities: []string{"gpu_infer"},
		TrustClass:   TrustLocalTrusted,
		DataBoundary: BoundaryLocalOnly,
	})
	_, _ = reg.Register("tenant-a", RegisterNodeInput{
		ID:           "cloud-worker",
		Capabilities: []string{"gpu_infer"},
		TrustClass:   TrustRemoteUntrusted,
		DataBoundary: BoundaryLeavesOrg,
	})

	emitter := &stubEmitter{}
	disp := NewDispatcher(reg, nil, emitter)
	execCount := 0
	disp.Local = func(_ context.Context, node ExecutionNode, req DispatchRequest) (*ExecutionResult, error) {
		execCount++
		return &ExecutionResult{
			Status:     ResultCompleted,
			Output:     map[string]any{"summary": "ok from " + node.ID},
			TokensUsed: 120,
		}, nil
	}

	// 1. Unallowlisted capability denied fail-closed.
	if _, err := disp.Dispatch(context.Background(), DispatchRequest{
		IdempotencyKey: "idem-cap-deny",
		TenantID:       "tenant-a",
		TargetNodeID:   "local-gpu",
		RoleID:         "coder",
		Capability:     "shell_root",
	}); !errors.Is(err, ErrCapabilityDenied) {
		t.Fatalf("expected ErrCapabilityDenied, got %v", err)
	}

	// 2. Restricted payload to leaves_org node denied without AuthorizedExternal.
	if _, err := disp.Dispatch(context.Background(), DispatchRequest{
		IdempotencyKey:     "idem-boundary-deny",
		TenantID:           "tenant-a",
		TargetNodeID:       "cloud-worker",
		RoleID:             "coder",
		Capability:         "gpu_infer",
		DataClassification: "restricted",
	}); !errors.Is(err, ErrBoundaryBlocked) {
		t.Fatalf("expected ErrBoundaryBlocked, got %v", err)
	}

	// 3. Budget exhaustion blocks dispatch before execution.
	disp.Budget = &stubBudget{fail: true}
	if _, err := disp.Dispatch(context.Background(), DispatchRequest{
		IdempotencyKey: "idem-budget-deny",
		RunID:          "run-b1",
		TenantID:       "tenant-a",
		TargetNodeID:   "local-gpu",
		RoleID:         "coder",
		Capability:     "gpu_infer",
	}); !errors.Is(err, ErrBudgetBlocked) {
		t.Fatalf("expected ErrBudgetBlocked, got %v", err)
	}
	disp.Budget = &stubBudget{fail: false}

	// 4. Valid local dispatch executes once; duplicate idempotency_key deduplicates!
	req := DispatchRequest{
		IdempotencyKey: "idem-run-1",
		RunID:          "run-d6-1",
		TenantID:       "tenant-a",
		TargetNodeID:   "local-gpu",
		RoleID:         "architect",
		Capability:     "gpu_infer",
	}
	res1, err := disp.Dispatch(context.Background(), req)
	if err != nil || res1.Status != ResultCompleted || res1.Deduplicated {
		t.Fatalf("first dispatch failed: res=%+v err=%v", res1, err)
	}
	res2, err := disp.Dispatch(context.Background(), req)
	if err != nil || !res2.Deduplicated || execCount != 1 {
		t.Fatalf("expected deduplicated replay with execCount=1, got dedup=%v count=%d err=%v", res2.Deduplicated, execCount, err)
	}
	if len(emitter.types) != 2 || emitter.types[0] != protocol.EventExecNodeDispatched || emitter.types[1] != protocol.EventExecNodeCompleted {
		t.Fatalf("expected dispatched + completed mission events, got %v", emitter.types)
	}
}
