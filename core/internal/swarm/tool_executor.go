package swarm

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/mycelis/core/internal/governance"
	"github.com/mycelis/core/internal/mcp"
)

// InternalServerID is the sentinel UUID used for internal (non-MCP) tools.
var InternalServerID = uuid.MustParse("00000000-0000-0000-0000-000000000000")

// CompositeToolExecutor unifies InternalToolRegistry and MCPToolExecutor behind
// the same MCPToolExecutor interface. Internal tools are resolved first; if not
// found, the call falls through to the MCP adapter.
type CompositeToolExecutor struct {
	internal *InternalToolRegistry
	mcp      MCPToolExecutor // existing MCP adapter, may be nil
}

// NewCompositeToolExecutor creates a composite that tries internal tools first.
func NewCompositeToolExecutor(internal *InternalToolRegistry, mcpExec MCPToolExecutor) *CompositeToolExecutor {
	return &CompositeToolExecutor{
		internal: internal,
		mcp:      mcpExec,
	}
}

// FindToolByName resolves a tool by name. Internal tools return InternalServerID.
func (c *CompositeToolExecutor) FindToolByName(ctx context.Context, name string) (uuid.UUID, string, error) {
	if c.internal != nil && c.internal.Has(name) {
		return InternalServerID, name, nil
	}
	if c.mcp != nil {
		return c.mcp.FindToolByName(ctx, name)
	}
	return uuid.Nil, "", fmt.Errorf("tool %q not found (no internal or MCP match)", name)
}

// CallTool invokes a tool. Routes to internal registry if serverID is the
// sentinel, otherwise to the MCP adapter.
func (c *CompositeToolExecutor) CallTool(ctx context.Context, serverID uuid.UUID, toolName string, args map[string]any) (string, error) {
	if inv, ok := ToolInvocationContextFromContext(ctx); ok && inv.PlanningOnly && blocksProposalPlanningTool(toolName) {
		return "", fmt.Errorf("tool %q is blocked during proposal planning; confirmation is required before execution", toolName)
	}

	if serverID == InternalServerID {
		if c.internal == nil {
			return "", fmt.Errorf("internal tool registry not available")
		}
		tool := c.internal.Get(toolName)
		if tool == nil {
			return "", fmt.Errorf("internal tool %q not found", toolName)
		}
		return tool.Handler(ctx, args)
	}

	if c.mcp != nil {
		return c.mcp.CallTool(ctx, serverID, toolName, args)
	}

	return "", fmt.Errorf("MCP tool executor not available for server %s", serverID)
}

// ---------------------------------------------------------------------------
// ScopedToolExecutor — deny-by-default per-agent tool & capability enforcement
// ---------------------------------------------------------------------------

// ScopedToolPolicy carries the actor, team/agent identity, and optional
// governance guard bound to a ScopedToolExecutor.
type ScopedToolPolicy struct {
	Role    string
	TeamID      string
	AgentID     string
	Guard       *governance.Guard
	EnforceRole bool
}

// ToolDispatcher is the narrow tool execution interface satisfied by
// CompositeToolExecutor, ScopedToolExecutor, and ReplayToolDispatcher.
type ToolDispatcher = MCPToolExecutor

var (
	_ ToolDispatcher = (*CompositeToolExecutor)(nil)
	_ ToolDispatcher = (*ScopedToolExecutor)(nil)
)

// ScopedToolExecutor wraps a ToolDispatcher with strict deny-by-default
// per-agent allowlisting for both internal and MCP tools, plus registered
// exchange capability checks and governance policy evaluation.
type ScopedToolExecutor struct {
	inner           ToolDispatcher
	allowedInternal map[string]struct{}
	allowedMCP      []mcp.ToolRef        // parsed from agent manifest
	serverNames     map[uuid.UUID]string // serverID → server name (for ToolRef matching)
	policy          ScopedToolPolicy
}

// NewScopedToolExecutor creates a deny-by-default scoped executor from the
// agent's explicit MCP tool refs. With zero MCP refs, all MCP tools are denied.
// Internal tools require explicit declaration via NewScopedToolExecutorWithPolicy.
func NewScopedToolExecutor(inner ToolDispatcher, mcpRefs []mcp.ToolRef, serverNames map[uuid.UUID]string) *ScopedToolExecutor {
	return NewScopedToolExecutorWithPolicy(inner, nil, mcpRefs, serverNames, ScopedToolPolicy{})
}

// NewScopedToolExecutorWithPolicy creates a deny-by-default scoped executor
// enforcing explicit internal tool allowlists, MCP tool refs, role capability
// boundaries, and optional governance guard evaluation.
func NewScopedToolExecutorWithPolicy(
	inner ToolDispatcher,
	declaredTools []string,
	mcpRefs []mcp.ToolRef,
	serverNames map[uuid.UUID]string,
	policy ScopedToolPolicy,
) *ScopedToolExecutor {
	if comp, ok := inner.(*CompositeToolExecutor); ok && comp == nil {
		inner = nil
	}
	if len(mcpRefs) == 0 && len(declaredTools) > 0 {
		mcpRefs = mcp.ExtractMCPRefs(declaredTools)
	}
	return &ScopedToolExecutor{
		inner:           inner,
		allowedInternal: buildInternalToolAllowlist(declaredTools),
		allowedMCP:      append([]mcp.ToolRef(nil), mcpRefs...),
		serverNames:     serverNames,
		policy:          policy,
	}
}

// FindToolByName resolves a tool and enforces explicit MCP/internal allowlists,
// role capability authorization, and governance guard policy before returning.
func (s *ScopedToolExecutor) FindToolByName(ctx context.Context, name string) (uuid.UUID, string, error) {
	if s == nil || s.inner == nil {
		return uuid.Nil, "", fmt.Errorf("tool executor unavailable")
	}

	if serverID, toolName, ok := s.findAllowedMCPTool(ctx, name); ok {
		if err := s.checkCapability(toolName, true); err != nil {
			return uuid.Nil, "", err
		}
		if err := s.checkGovernanceGuard(toolName, nil); err != nil {
			return uuid.Nil, "", err
		}
		return serverID, toolName, nil
	}

	serverID, toolName, err := s.inner.FindToolByName(ctx, name)
	if err != nil {
		return uuid.Nil, "", err
	}
	if toolName == "" {
		return uuid.Nil, "", fmt.Errorf("tool %q not found", name)
	}

	if err := s.authorizeTool(serverID, toolName, nil); err != nil {
		return uuid.Nil, "", err
	}

	return serverID, toolName, nil
}

func (s *ScopedToolExecutor) findAllowedMCPTool(ctx context.Context, name string) (uuid.UUID, string, bool) {
	if s == nil || s.inner == nil || len(s.allowedMCP) == 0 {
		return uuid.Nil, "", false
	}
	comp, ok := s.inner.(*CompositeToolExecutor)
	if !ok || comp == nil || comp.mcp == nil {
		return uuid.Nil, "", false
	}
	serverID, toolName, err := comp.mcp.FindToolByName(ctx, name)
	if err != nil || serverID == uuid.Nil || toolName == "" {
		return uuid.Nil, "", false
	}
	if !s.mcpToolAllowed(serverID, toolName) {
		return uuid.Nil, "", false
	}
	return serverID, toolName, true
}

// CallTool re-validates allowlist, role capability, and governance guard policy
// (with concrete invocation arguments) before delegating to the inner executor.
func (s *ScopedToolExecutor) CallTool(ctx context.Context, serverID uuid.UUID, toolName string, args map[string]any) (string, error) {
	if s == nil || s.inner == nil {
		return "", fmt.Errorf("tool executor unavailable")
	}
	if err := s.authorizeTool(serverID, toolName, args); err != nil {
		return "", err
	}
	return s.inner.CallTool(ctx, serverID, toolName, args)
}
