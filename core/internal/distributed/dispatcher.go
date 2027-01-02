package distributed

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/mycelis/core/pkg/protocol"
	"github.com/nats-io/nats.go"
)

// BudgetGuard checks and records economic budget consumption for distributed tasks.
type BudgetGuard interface {
	CheckAndCharge(ctx context.Context, runID string, tokens int64) error
}

// LocalExecutor is an optional in-process execution seam for deterministic tests
// or local worker bindings when NATS is not attached.
type LocalExecutor func(ctx context.Context, node ExecutionNode, req DispatchRequest) (*ExecutionResult, error)

// Dispatcher orchestrates policy-checked, idempotent task dispatch from the
// Control Plane to Execution Nodes over NATS and records persistent mission_events.
type Dispatcher struct {
	Registry *NodeRegistry
	NC       *nats.Conn
	Events   protocol.EventEmitter
	Budget   BudgetGuard
	Local    LocalExecutor

	dedupMu sync.RWMutex
	results map[string]*ExecutionResult
}

// NewDispatcher creates a Slice D6 Distributed Execution dispatcher.
func NewDispatcher(registry *NodeRegistry, nc *nats.Conn, emitter protocol.EventEmitter) *Dispatcher {
	if registry == nil {
		registry = NewNodeRegistry(defaultHeartbeatTTL)
	}
	return &Dispatcher{
		Registry: registry,
		NC:       nc,
		Events:   emitter,
		results:  make(map[string]*ExecutionResult),
	}
}

// Dispatch validates tenant ownership, capability allowlist, data boundary,
// idempotency key, and economic budget before dispatching to an Execution Node.
func (d *Dispatcher) Dispatch(ctx context.Context, req DispatchRequest) (*ExecutionResult, error) {
	if d == nil || d.Registry == nil {
		return nil, ErrTransportOffline
	}
	req.IdempotencyKey = strings.TrimSpace(req.IdempotencyKey)
	if len(req.IdempotencyKey) < 4 || len(req.IdempotencyKey) > 128 {
		return nil, fmt.Errorf("%w: idempotency_key must be 4..128 characters", ErrInvalidRequest)
	}
	req.Capability = strings.ToLower(strings.TrimSpace(req.Capability))
	if req.Capability == "" {
		return nil, fmt.Errorf("%w: capability is required", ErrInvalidRequest)
	}
	req.RoleID = strings.TrimSpace(req.RoleID)
	if req.RoleID == "" {
		return nil, fmt.Errorf("%w: role_id is required", ErrInvalidRequest)
	}
	req.TenantID = strings.TrimSpace(req.TenantID)
	if req.TenantID == "" {
		req.TenantID = "default"
	}
	if req.TaskID == "" {
		req.TaskID = uuid.New().String()
	}
	if req.TimeoutSeconds <= 0 || req.TimeoutSeconds > 300 {
		req.TimeoutSeconds = 30
	}

	dedupKey := req.TenantID + ":" + req.IdempotencyKey
	d.dedupMu.RLock()
	if cached, ok := d.results[dedupKey]; ok {
		cp := *cached
		cp.Deduplicated = true
		d.dedupMu.RUnlock()
		return &cp, nil
	}
	d.dedupMu.RUnlock()

	node, err := d.resolveTargetNode(req)
	if err != nil {
		return nil, err
	}
	if err := validateNodeDispatchPolicy(node, req); err != nil {
		return nil, err
	}
	if d.Budget != nil && req.RunID != "" {
		if err := d.Budget.CheckAndCharge(ctx, req.RunID, req.EstimatedTokens); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrBudgetBlocked, err)
		}
	}

	d.emitEvent(ctx, req, node.ID, protocol.EventExecNodeDispatched, protocol.SeverityInfo, nil)

	start := time.Now()
	result, execErr := d.executeOnNode(ctx, *node, req)
	if execErr != nil {
		d.emitEvent(ctx, req, node.ID, protocol.EventExecNodeFailed, protocol.SeverityError, map[string]any{"error": execErr.Error()})
		return nil, execErr
	}
	if result.CompletedAt.IsZero() {
		result.CompletedAt = time.Now().UTC()
	}
	if result.DurationMS == 0 {
		result.DurationMS = time.Since(start).Milliseconds()
	}
	result.TaskID = req.TaskID
	result.IdempotencyKey = req.IdempotencyKey
	result.TenantID = req.TenantID
	result.NodeID = node.ID
	if result.RunID == "" {
		result.RunID = req.RunID
	}

	d.dedupMu.Lock()
	d.results[dedupKey] = result
	d.dedupMu.Unlock()

	evType := protocol.EventExecNodeCompleted
	sev := protocol.SeverityInfo
	if result.Status != ResultCompleted {
		evType = protocol.EventExecNodeFailed
		sev = protocol.SeverityError
	}
	d.emitEvent(ctx, req, node.ID, evType, sev, map[string]any{
		"status":      result.Status,
		"tokens_used": result.TokensUsed,
		"duration_ms": result.DurationMS,
	})
	return result, nil
}

func (d *Dispatcher) resolveTargetNode(req DispatchRequest) (*ExecutionNode, error) {
	if targetID := strings.TrimSpace(req.TargetNodeID); targetID != "" {
		node, err := d.Registry.Get(req.TenantID, targetID)
		if err != nil {
			return nil, err
		}
		if node.Status != NodeStatusOnline {
			return nil, ErrNodeOffline
		}
		return node, nil
	}
	allowLeavesOrg := req.AuthorizedExternal || strings.EqualFold(strings.TrimSpace(req.DataClassification), "public")
	return d.Registry.SelectNode(req.TenantID, req.Capability, allowLeavesOrg)
}

func validateNodeDispatchPolicy(node *ExecutionNode, req DispatchRequest) error {
	if node == nil {
		return ErrNodeNotFound
	}
	if node.TenantID != req.TenantID {
		return ErrCrossTenantNode
	}
	if !nodeHasCapability(node, req.Capability) {
		return fmt.Errorf("%w: %s", ErrCapabilityDenied, req.Capability)
	}
	classification := strings.ToLower(strings.TrimSpace(req.DataClassification))
	if classification == "" {
		classification = "restricted"
	}
	if node.DataBoundary == BoundaryLeavesOrg && classification != "public" && !req.AuthorizedExternal {
		return ErrBoundaryBlocked
	}
	return nil
}

func (d *Dispatcher) executeOnNode(ctx context.Context, node ExecutionNode, req DispatchRequest) (*ExecutionResult, error) {
	if d.Local != nil {
		return d.Local(ctx, node, req)
	}
	if d.NC == nil {
		return nil, ErrTransportOffline
	}

	dispatchSubj := fmt.Sprintf(protocol.TopicExecNodeDispatchFmt, node.ID)
	resultSubj := fmt.Sprintf(protocol.TopicExecNodeResultFmt, node.ID)
	sub, err := d.NC.SubscribeSync(resultSubj)
	if err != nil {
		return nil, fmt.Errorf("subscribe execution node result: %w", err)
	}
	defer func() { _ = sub.Unsubscribe() }()

	payload, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	if err := d.NC.Publish(dispatchSubj, payload); err != nil {
		return nil, fmt.Errorf("publish dispatch event: %w", err)
	}
	_ = d.NC.Flush()

	deadline := time.Now().Add(time.Duration(req.TimeoutSeconds) * time.Second)
	for {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return nil, ErrDispatchTimedOut
		}
		msg, msgErr := sub.NextMsg(remaining)
		if msgErr != nil {
			return nil, ErrDispatchTimedOut
		}
		var res ExecutionResult
		if unmarshalErr := json.Unmarshal(msg.Data, &res); unmarshalErr != nil {
			continue
		}
		if res.TaskID == req.TaskID || res.IdempotencyKey == req.IdempotencyKey {
			return &res, nil
		}
	}
}

func (d *Dispatcher) emitEvent(ctx context.Context, req DispatchRequest, nodeID string, evType protocol.EventType, sev protocol.EventSeverity, extra map[string]any) {
	if d.Events == nil || strings.TrimSpace(req.RunID) == "" {
		return
	}
	payload := map[string]any{
		"task_id":         req.TaskID,
		"idempotency_key": req.IdempotencyKey,
		"node_id":         nodeID,
		"capability":      req.Capability,
		"role_id":         req.RoleID,
	}
	if req.ProjectID != "" {
		payload["project_id"] = req.ProjectID
	}
	for k, v := range extra {
		payload[k] = v
	}
	_, _ = d.Events.Emit(ctx, req.RunID, evType, sev, req.RoleID, "distributed-exec", payload)
}
