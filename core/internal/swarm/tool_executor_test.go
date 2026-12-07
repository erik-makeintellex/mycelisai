package swarm

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/mycelis/core/internal/governance"
	"github.com/mycelis/core/internal/mcp"
	pb "github.com/mycelis/core/pkg/pb/swarm"
)

// mockMCPExecutor simulates an MCP tool executor for testing.
type mockMCPExecutor struct {
	tools map[string]uuid.UUID // tool name → server ID
}

func (m *mockMCPExecutor) FindToolByName(_ context.Context, name string) (uuid.UUID, string, error) {
	if id, ok := m.tools[name]; ok {
		return id, name, nil
	}
	return uuid.Nil, "", nil
}

func (m *mockMCPExecutor) CallTool(_ context.Context, _ uuid.UUID, toolName string, _ map[string]any) (string, error) {
	return "result:" + toolName, nil
}

func TestScopedToolExecutor_DenyByDefaultWhenNoMCPRefs(t *testing.T) {
	fsServerID := uuid.New()
	mock := &mockMCPExecutor{tools: map[string]uuid.UUID{"read_file": fsServerID}}
	composite := NewCompositeToolExecutor(nil, mock)
	scoped := NewScopedToolExecutor(composite, nil, map[uuid.UUID]string{fsServerID: "filesystem"})

	if _, _, err := scoped.FindToolByName(context.Background(), "read_file"); err == nil || !strings.Contains(err.Error(), "not authorized") {
		t.Fatalf("expected MCP tool to be denied by default with zero refs, got err=%v", err)
	}
	if _, err := scoped.CallTool(context.Background(), fsServerID, "read_file", nil); err == nil || !strings.Contains(err.Error(), "not authorized") {
		t.Fatalf("expected direct CallTool to deny unauthorized MCP tool, got err=%v", err)
	}
}

func TestScopedToolExecutor_FilteredAllow(t *testing.T) {
	fsServerID := uuid.New()
	mock := &mockMCPExecutor{tools: map[string]uuid.UUID{
		"read_file":  fsServerID,
		"write_file": fsServerID,
	}}
	composite := NewCompositeToolExecutor(nil, mock)

	refs := []mcp.ToolRef{{ServerName: "filesystem", ToolName: "read_file"}}
	scoped := NewScopedToolExecutor(composite, refs, map[uuid.UUID]string{fsServerID: "filesystem"})

	if _, _, err := scoped.FindToolByName(context.Background(), "read_file"); err != nil {
		t.Fatalf("read_file should be allowed: %v", err)
	}
	if _, _, err := scoped.FindToolByName(context.Background(), "write_file"); err == nil {
		t.Fatal("write_file should be denied but was allowed")
	}
}

func TestScopedToolExecutor_WildcardAllow(t *testing.T) {
	fsServerID := uuid.New()
	mock := &mockMCPExecutor{tools: map[string]uuid.UUID{
		"read_file":  fsServerID,
		"write_file": fsServerID,
		"list_dir":   fsServerID,
	}}
	composite := NewCompositeToolExecutor(nil, mock)

	refs := []mcp.ToolRef{{ServerName: "filesystem", ToolName: "*"}}
	scoped := NewScopedToolExecutor(composite, refs, map[uuid.UUID]string{fsServerID: "filesystem"})

	for _, tool := range []string{"read_file", "write_file", "list_dir"} {
		if _, _, err := scoped.FindToolByName(context.Background(), tool); err != nil {
			t.Errorf("%s should be allowed via wildcard: %v", tool, err)
		}
	}
}

func TestScopedToolExecutor_InternalToolRequiresExplicitAllowlist(t *testing.T) {
	internalReg := NewInternalToolRegistry(InternalToolDeps{})
	internalReg.tools["consult_council"] = &InternalTool{
		Name:    "consult_council",
		Handler: func(ctx context.Context, args map[string]any) (string, error) { return "council-ok", nil },
	}
	internalReg.tools["write_file"] = &InternalTool{
		Name:    "write_file",
		Handler: func(ctx context.Context, args map[string]any) (string, error) { return "wrote", nil },
	}
	internalReg.tools["local_command"] = &InternalTool{
		Name:    "local_command",
		Handler: func(ctx context.Context, args map[string]any) (string, error) { return "ran", nil },
	}

	composite := NewCompositeToolExecutor(internalReg, nil)
	scoped := NewScopedToolExecutorWithPolicy(
		composite,
		[]string{"consult_council"},
		nil,
		nil,
		ScopedToolPolicy{Role: "specialist", TeamID: "alpha", AgentID: "agent-1"},
	)

	serverID, _, err := scoped.FindToolByName(context.Background(), "consult_council")
	if err != nil {
		t.Fatalf("declared internal tool should pass: %v", err)
	}
	if serverID != InternalServerID {
		t.Fatalf("expected InternalServerID, got %v", serverID)
	}
	res, err := scoped.CallTool(context.Background(), InternalServerID, "consult_council", nil)
	if err != nil || res != "council-ok" {
		t.Fatalf("CallTool(consult_council) = (%q, %v), want (council-ok, nil)", res, err)
	}

	for _, forbidden := range []string{"write_file", "local_command"} {
		if _, _, err := scoped.FindToolByName(context.Background(), forbidden); err == nil || !strings.Contains(err.Error(), "not authorized") {
			t.Fatalf("undeclared internal tool %q should be denied, got err=%v", forbidden, err)
		}
		if _, err := scoped.CallTool(context.Background(), InternalServerID, forbidden, nil); err == nil || !strings.Contains(err.Error(), "not authorized") {
			t.Fatalf("direct CallTool(%q) should be denied, got err=%v", forbidden, err)
		}
	}
}

func TestScopedToolExecutor_ExplicitMCPAllowlistPrefersMCPNameCollision(t *testing.T) {
	fsServerID := uuid.New()
	internalReg := NewInternalToolRegistry(InternalToolDeps{})
	internalReg.tools["read_file"] = &InternalTool{
		Name:    "read_file",
		Handler: func(ctx context.Context, args map[string]any) (string, error) { return "internal", nil },
	}
	mock := &mockMCPExecutor{tools: map[string]uuid.UUID{"read_file": fsServerID}}
	composite := NewCompositeToolExecutor(internalReg, mock)

	refs := []mcp.ToolRef{{ServerName: "filesystem", ToolName: "*"}}
	scoped := NewScopedToolExecutor(composite, refs, map[uuid.UUID]string{fsServerID: "filesystem"})

	serverID, toolName, err := scoped.FindToolByName(context.Background(), "read_file")
	if err != nil {
		t.Fatalf("read_file should resolve to allowed MCP tool: %v", err)
	}
	if serverID != fsServerID || toolName != "read_file" {
		t.Fatalf("got (%v, %q), want (%v, read_file)", serverID, toolName, fsServerID)
	}
}

func TestScopedToolExecutor_DeniedDifferentServer(t *testing.T) {
	fsServerID := uuid.New()
	ghServerID := uuid.New()
	mock := &mockMCPExecutor{tools: map[string]uuid.UUID{
		"read_file":    fsServerID,
		"create_issue": ghServerID,
	}}
	composite := NewCompositeToolExecutor(nil, mock)

	refs := []mcp.ToolRef{{ServerName: "filesystem", ToolName: "*"}}
	serverNames := map[uuid.UUID]string{fsServerID: "filesystem", ghServerID: "github"}
	scoped := NewScopedToolExecutor(composite, refs, serverNames)

	if _, _, err := scoped.FindToolByName(context.Background(), "create_issue"); err == nil {
		t.Fatal("create_issue (github) should be denied when only filesystem is allowed")
	}
}

func TestScopedToolExecutor_EnforcesExchangeCapabilitiesByRole(t *testing.T) {
	internalReg := NewInternalToolRegistry(InternalToolDeps{})
	internalReg.tools["read_file"] = &InternalTool{
		Name:    "read_file",
		Handler: func(ctx context.Context, args map[string]any) (string, error) { return "content", nil },
	}
	internalReg.tools["local_command"] = &InternalTool{
		Name:    "local_command",
		Handler: func(ctx context.Context, args map[string]any) (string, error) { return "ok", nil },
	}
	composite := NewCompositeToolExecutor(internalReg, nil)

	specialist := NewScopedToolExecutorWithPolicy(
		composite,
		[]string{"read_file", "local_command"},
		nil,
		nil,
		ScopedToolPolicy{Role: "specialist", TeamID: "alpha", AgentID: "spec-1"},
	)
	if _, _, err := specialist.FindToolByName(context.Background(), "read_file"); err != nil {
		t.Fatalf("specialist should be allowed text_output tool read_file: %v", err)
	}
	if _, _, err := specialist.FindToolByName(context.Background(), "local_command"); err == nil || !strings.Contains(err.Error(), "cannot use capability") {
		t.Fatalf("specialist should be denied tool_execution capability for local_command, got err=%v", err)
	}

	lead := NewScopedToolExecutorWithPolicy(
		composite,
		[]string{"local_command"},
		nil,
		nil,
		ScopedToolPolicy{Role: "team_lead", TeamID: "alpha", AgentID: "lead-1"},
	)
	if _, _, err := lead.FindToolByName(context.Background(), "local_command"); err != nil {
		t.Fatalf("team_lead should be allowed local_command: %v", err)
	}
}

func TestScopedToolExecutor_EnforcesGovernanceGuard(t *testing.T) {
	internalReg := NewInternalToolRegistry(InternalToolDeps{})
	internalReg.tools["read_file"] = &InternalTool{
		Name:    "read_file",
		Handler: func(ctx context.Context, args map[string]any) (string, error) { return "file-body", nil },
	}
	internalReg.tools["write_file"] = &InternalTool{
		Name:    "write_file",
		Handler: func(ctx context.Context, args map[string]any) (string, error) { return "wrote", nil },
	}
	internalReg.tools["local_command"] = &InternalTool{
		Name:    "local_command",
		Handler: func(ctx context.Context, args map[string]any) (string, error) { return "ran", nil },
	}
	composite := NewCompositeToolExecutor(internalReg, nil)

	guard := &governance.Guard{
		Engine: &governance.Engine{
			Config: &governance.PolicyConfig{
				Groups: []governance.PolicyGroup{
					{
						Name:    "guard-rules",
						Targets: []string{"*"},
						Rules: []governance.PolicyRule{
							{Intent: "^tool\\.read_file$", Action: governance.ActionAllow},
							{Intent: "^tool\\.write_file$", Action: governance.ActionRequireApproval},
						},
					},
				},
				Defaults: governance.DefaultConfig{DefaultAction: governance.ActionDeny},
			},
		},
		PendingBuffer: make(map[string]*pb.ApprovalRequest),
	}

	scoped := NewScopedToolExecutorWithPolicy(
		composite,
		[]string{"read_file", "write_file", "local_command"},
		nil,
		nil,
		ScopedToolPolicy{Role: "team_lead", TeamID: "alpha", AgentID: "lead-1", Guard: guard},
	)

	if _, _, err := scoped.FindToolByName(context.Background(), "read_file"); err != nil {
		t.Fatalf("allowed tool read_file failed: %v", err)
	}
	if res, err := scoped.CallTool(context.Background(), InternalServerID, "read_file", nil); err != nil || res != "file-body" {
		t.Fatalf("CallTool(read_file) = (%q, %v), want (file-body, nil)", res, err)
	}
	if _, err := scoped.CallTool(context.Background(), InternalServerID, "write_file", nil); err == nil || !strings.Contains(err.Error(), "approval required") {
		t.Fatalf("write_file should be blocked for approval, got err=%v", err)
	}
	if _, err := scoped.CallTool(context.Background(), InternalServerID, "local_command", nil); err == nil || !strings.Contains(err.Error(), "denied by governance policy") {
		t.Fatalf("local_command should be denied by default policy, got err=%v", err)
	}
}

func TestScopedToolExecutor_CallToolDelegatesWhenAuthorized(t *testing.T) {
	fsServerID := uuid.New()
	mock := &mockMCPExecutor{tools: map[string]uuid.UUID{"read_file": fsServerID}}
	composite := NewCompositeToolExecutor(nil, mock)
	refs := []mcp.ToolRef{{ServerName: "filesystem", ToolName: "read_file"}}
	scoped := NewScopedToolExecutor(composite, refs, map[uuid.UUID]string{fsServerID: "filesystem"})

	result, err := scoped.CallTool(context.Background(), fsServerID, "read_file", nil)
	if err != nil {
		t.Fatalf("CallTool: %v", err)
	}
	if result != "result:read_file" {
		t.Errorf("got %q, want result:read_file", result)
	}
}
