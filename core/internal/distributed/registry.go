package distributed

import (
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

const defaultHeartbeatTTL = 45 * time.Second

// NodeRegistry tracks registered Execution Nodes per tenant with liveness TTLs
// and deny-by-default capability allowlists.
type NodeRegistry struct {
	mu           sync.RWMutex
	nodes        map[string]*ExecutionNode
	heartbeatTTL time.Duration
	nowFn        func() time.Time
}

// NewNodeRegistry creates a tenant-isolated Execution Node registry.
func NewNodeRegistry(heartbeatTTL time.Duration) *NodeRegistry {
	if heartbeatTTL <= 0 {
		heartbeatTTL = defaultHeartbeatTTL
	}
	return &NodeRegistry{
		nodes:        make(map[string]*ExecutionNode),
		heartbeatTTL: heartbeatTTL,
		nowFn:        func() time.Time { return time.Now().UTC() },
	}
}

// Register creates or refreshes an Execution Node bound to tenantID.
func (r *NodeRegistry) Register(tenantID string, input RegisterNodeInput) (*ExecutionNode, error) {
	id := strings.TrimSpace(input.ID)
	if id == "" || len(id) > 128 {
		return nil, fmt.Errorf("%w: node id must be 1..128 characters", ErrInvalidRequest)
	}
	tenant := strings.TrimSpace(tenantID)
	if tenant == "" {
		tenant = "default"
	}
	trustClass, err := ValidateTrustClass(input.TrustClass)
	if err != nil {
		return nil, err
	}
	boundary, err := ValidateDataBoundary(input.DataBoundary)
	if err != nil {
		return nil, err
	}
	caps := normalizeCapabilities(input.Capabilities)
	if len(caps) == 0 {
		return nil, fmt.Errorf("%w: at least one explicit allowlisted capability is required", ErrInvalidRequest)
	}
	name := strings.TrimSpace(input.Name)
	if name == "" {
		name = id
	}
	res := input.Resources
	if res.MaxConcurrency <= 0 {
		res.MaxConcurrency = 4
	}

	now := r.nowFn()
	r.mu.Lock()
	defer r.mu.Unlock()

	if existing, ok := r.nodes[id]; ok && existing.TenantID != tenant {
		return nil, ErrCrossTenantNode
	}

	node := &ExecutionNode{
		ID:            id,
		Name:          name,
		TenantID:      tenant,
		Capabilities:  caps,
		Resources:     res,
		TrustClass:    trustClass,
		DataBoundary:  boundary,
		Status:        NodeStatusOnline,
		RegisteredAt:  now,
		LastHeartbeat: now,
	}
	r.nodes[id] = node
	cp := cloneNode(node, now, r.heartbeatTTL)
	return &cp, nil
}

// Heartbeat updates liveness and active task load for a tenant-owned node.
func (r *NodeRegistry) Heartbeat(tenantID, nodeID string, activeTasks int) (*ExecutionNode, error) {
	tenant := strings.TrimSpace(tenantID)
	if tenant == "" {
		tenant = "default"
	}
	r.mu.Lock()
	defer r.mu.Unlock()

	node, ok := r.nodes[strings.TrimSpace(nodeID)]
	if !ok {
		return nil, ErrNodeNotFound
	}
	if node.TenantID != tenant {
		return nil, ErrCrossTenantNode
	}
	now := r.nowFn()
	node.LastHeartbeat = now
	if activeTasks >= 0 {
		node.ActiveTasks = activeTasks
	}
	node.Status = NodeStatusOnline
	cp := cloneNode(node, now, r.heartbeatTTL)
	return &cp, nil
}

// Get returns a single tenant-owned node (failing closed on cross-tenant access).
func (r *NodeRegistry) Get(tenantID, nodeID string) (*ExecutionNode, error) {
	tenant := strings.TrimSpace(tenantID)
	if tenant == "" {
		tenant = "default"
	}
	now := r.nowFn()
	r.mu.RLock()
	defer r.mu.RUnlock()

	node, ok := r.nodes[strings.TrimSpace(nodeID)]
	if !ok {
		return nil, ErrNodeNotFound
	}
	if node.TenantID != tenant {
		return nil, ErrCrossTenantNode
	}
	cp := cloneNode(node, now, r.heartbeatTTL)
	return &cp, nil
}

// List returns all registered nodes owned by tenantID sorted by node ID.
func (r *NodeRegistry) List(tenantID string) []ExecutionNode {
	tenant := strings.TrimSpace(tenantID)
	if tenant == "" {
		tenant = "default"
	}
	now := r.nowFn()
	r.mu.RLock()
	defer r.mu.RUnlock()

	out := make([]ExecutionNode, 0, len(r.nodes))
	for _, node := range r.nodes {
		if node.TenantID != tenant {
			continue
		}
		out = append(out, cloneNode(node, now, r.heartbeatTTL))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// SelectNode picks the least-loaded online node in tenantID that explicitly
// advertises capability and satisfies the boundary constraint.
func (r *NodeRegistry) SelectNode(tenantID, capability string, allowLeavesOrg bool) (*ExecutionNode, error) {
	nodes := r.List(tenantID)
	wantCap := strings.ToLower(strings.TrimSpace(capability))
	var best *ExecutionNode
	for i := range nodes {
		n := &nodes[i]
		if n.Status != NodeStatusOnline {
			continue
		}
		if n.DataBoundary == BoundaryLeavesOrg && !allowLeavesOrg {
			continue
		}
		if !nodeHasCapability(n, wantCap) {
			continue
		}
		if best == nil || n.ActiveTasks < best.ActiveTasks {
			best = n
		}
	}
	if best == nil {
		return nil, ErrNodeNotFound
	}
	return best, nil
}

func nodeHasCapability(node *ExecutionNode, capability string) bool {
	if node == nil || capability == "" {
		return false
	}
	for _, c := range node.Capabilities {
		if strings.EqualFold(strings.TrimSpace(c), capability) {
			return true
		}
	}
	return false
}

func normalizeCapabilities(raw []string) []string {
	seen := make(map[string]struct{}, len(raw))
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		norm := strings.ToLower(strings.TrimSpace(item))
		if norm == "" || norm == "*" || norm == "all" {
			// Deny wildcard capabilities fail-closed.
			continue
		}
		if _, ok := seen[norm]; !ok {
			seen[norm] = struct{}{}
			out = append(out, norm)
		}
	}
	sort.Strings(out)
	return out
}

func cloneNode(src *ExecutionNode, now time.Time, ttl time.Duration) ExecutionNode {
	cp := *src
	cp.Capabilities = append([]string(nil), src.Capabilities...)
	if now.Sub(src.LastHeartbeat) > ttl {
		cp.Status = NodeStatusOffline
	}
	return cp
}
