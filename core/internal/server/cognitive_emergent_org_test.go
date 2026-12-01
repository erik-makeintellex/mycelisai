package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/mycelis/core/internal/cognitive"
	"github.com/mycelis/core/pkg/protocol"
)

func TestIsExploratoryUnderstandingRequest_KeepsCollaborativeUnderstandingWithoutMutation(t *testing.T) {
	exploratoryPrompts := []string{
		"Help me think through our Q4 launch plan and strategy",
		"Brainstorm how we should design our customer onboarding workflow",
		"Let's explore options and compare options before building anything",
		"Challenge my assumptions about our product architecture",
		"Walk me through how should we approach this and refine my objectives",
		"What should we consider before expanding into enterprise?",
	}
	for _, prompt := range exploratoryPrompts {
		if !isExploratoryUnderstandingRequest(prompt) {
			t.Fatalf("isExploratoryUnderstandingRequest(%q) = false, want true", prompt)
		}
		if tools := inferMutationToolsFromText(prompt); len(tools) != 0 {
			t.Fatalf("inferMutationToolsFromText(%q) = %v, want nil for collaborative understanding", prompt, tools)
		}
		normalized, mutTools := normalizeChatRequestMessages([]chatRequestMessage{{Role: "user", Content: prompt}})
		if len(mutTools) != 0 {
			t.Fatalf("normalizeChatRequestMessages(%q) mutTools = %v, want nil", prompt, mutTools)
		}
		if !strings.Contains(normalized[0].Content, directAnswerRoutePrefix) || !strings.Contains(normalized[0].Content, "collaborative understanding") {
			t.Fatalf("normalized prompt missing collaborative understanding route: %q", normalized[0].Content)
		}
	}

	concreteMutationPrompts := []struct {
		prompt   string
		wantTool string
	}{
		{"Help me think through this and write_file workspace/spec.md", "write_file"},
		{"Brainstorm ideas and put a team together for launch", "create_team"},
		{"Let's explore and create an AI organization called Northstar Labs", "create_organization"},
		{"Create a file named notes.md with content 'launch checklist'", "write_file"},
		{"Broadcast the status update to all operators", "broadcast"},
	}
	for _, tc := range concreteMutationPrompts {
		if isExploratoryUnderstandingRequest(tc.prompt) {
			t.Fatalf("isExploratoryUnderstandingRequest(%q) = true, want false for explicit mutation", tc.prompt)
		}
		tools := inferMutationToolsFromText(tc.prompt)
		if !slices.Contains(tools, tc.wantTool) {
			t.Fatalf("inferMutationToolsFromText(%q) = %v, want %q included", tc.prompt, tools, tc.wantTool)
		}
	}
}

func TestCreateOrganizationIntentAndProposalDisplay(t *testing.T) {
	positive := []string{
		"Create an AI organization called Atlas Labs for Q4 product launch",
		"Form an organization for customer onboarding",
		"Set up a persistent organization for research ops",
		"Establish an organization to coordinate engineering and marketing",
		"Stand up an organization for Q4 launch",
	}
	for _, prompt := range positive {
		if !hasOrganizationFormationIntent(prompt) {
			t.Fatalf("hasOrganizationFormationIntent(%q) = false, want true", prompt)
		}
		tools := inferMutationToolsFromText(prompt)
		if len(tools) != 1 || tools[0] != "create_organization" {
			t.Fatalf("inferMutationToolsFromText(%q) = %v, want [create_organization]", prompt, tools)
		}
	}

	negative := []string{
		"What is the organization state?",
		"List our current organizations",
		"Help me think through what an AI organization could do for us",
	}
	for _, prompt := range negative {
		if hasOrganizationFormationIntent(prompt) {
			t.Fatalf("hasOrganizationFormationIntent(%q) = true, want false", prompt)
		}
	}

	namedCall, ok := inferCreateOrganizationPlanCallFromRequest(
		"Create an AI organization called Atlas Labs for Q4 product launch",
		"",
	)
	if !ok {
		t.Fatal("expected deterministic create_organization plan call")
	}
	if namedCall.Name != "create_organization" {
		t.Fatalf("tool name = %q, want create_organization", namedCall.Name)
	}
	if got := firstNonEmptyString(namedCall.Arguments["name"]); got != "Atlas Labs" {
		t.Fatalf("name = %q, want Atlas Labs", got)
	}
	if got := firstNonEmptyString(namedCall.Arguments["start_mode"]); got != "empty" {
		t.Fatalf("start_mode = %q, want empty", got)
	}

	goalCall, ok := inferCreateOrganizationPlanCallFromRequest(
		"Form an organization for Q4 launch",
		"",
	)
	if !ok {
		t.Fatal("expected goal-derived create_organization plan call")
	}
	if got := firstNonEmptyString(goalCall.Arguments["name"]); got != "Q4 Launch Organization" {
		t.Fatalf("goal-derived name = %q, want Q4 Launch Organization", got)
	}

	llmJSON := `{"tool_call":{"name":"create_organization","arguments":{"name":"Helios AI","purpose":"Autonomous GTM execution"}}}`
	parsedCall, ok := inferCreateOrganizationPlanCallFromRequest("Form an organization", llmJSON)
	if !ok {
		t.Fatal("expected parsed create_organization plan call from LLM JSON")
	}
	if got := firstNonEmptyString(parsedCall.Arguments["name"]); got != "Helios AI" {
		t.Fatalf("parsed name = %q, want Helios AI", got)
	}
	if got := firstNonEmptyString(parsedCall.Arguments["purpose"]); got != "Autonomous GTM execution" {
		t.Fatalf("parsed purpose = %q, want Autonomous GTM execution", got)
	}

	resources := affectedResourcesForPlannedCalls([]protocol.PlannedToolCall{namedCall})
	if len(resources) != 1 || resources[0] != "organization:Atlas Labs" {
		t.Fatalf("affectedResources = %v, want [organization:Atlas Labs]", resources)
	}

	display := buildProposalDisplayContract([]protocol.PlannedToolCall{namedCall}, "Create an AI organization called Atlas Labs", []string{"create_organization"})
	if display.OperatorSummary != `Form AI Organization "Atlas Labs".` {
		t.Fatalf("OperatorSummary = %q, want Form AI Organization \"Atlas Labs\".", display.OperatorSummary)
	}
	if !strings.Contains(display.ExpectedResult, `"Atlas Labs"`) || !strings.Contains(display.ExpectedResult, "durable workspace context") {
		t.Fatalf("ExpectedResult = %q, want durable workspace context wording", display.ExpectedResult)
	}
	if risk := chatToolRisk([]string{"create_organization"}); risk != "medium" {
		t.Fatalf("chatToolRisk = %q, want medium", risk)
	}
}

func TestHandleChat_FastPathProposalForEmergentOrganization(t *testing.T) {
	wireNATS := withNATS(t)
	s := newTestServer(wireNATS)
	s.Cognitive = &cognitive.Router{
		Config: &cognitive.BrainConfig{
			Profiles: map[string]string{"chat": "mock"},
			Providers: map[string]cognitive.ProviderConfig{
				"mock": {Type: "mock", Enabled: true, ModelID: "test-model"},
			},
		},
		Adapters: map[string]cognitive.LLMProvider{
			"mock": cognitiveTestProvider{},
		},
	}

	reqBody := bytes.NewBufferString(`{"messages":[{"role":"user","content":"Create an AI organization called Northstar Labs for Q4 product launch"}]}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/chat", reqBody)
	rr := httptest.NewRecorder()

	http.HandlerFunc(s.HandleChat).ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d body=%s", rr.Code, http.StatusOK, rr.Body.String())
	}

	var resp protocol.APIResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !resp.OK {
		t.Fatalf("expected ok=true, got error=%q", resp.Error)
	}

	data, _ := json.Marshal(resp.Data)
	var envelope protocol.CTSEnvelope
	if err := json.Unmarshal(data, &envelope); err != nil {
		t.Fatalf("decode envelope: %v", err)
	}
	if envelope.Mode != protocol.ModeProposal {
		t.Fatalf("mode = %q, want %q", envelope.Mode, protocol.ModeProposal)
	}

	var payload protocol.ChatResponsePayload
	if err := json.Unmarshal(envelope.Payload, &payload); err != nil {
		t.Fatalf("decode payload: %v", err)
	}
	if payload.Proposal == nil {
		t.Fatal("expected proposal payload")
	}
	if len(payload.Proposal.Tools) != 1 || payload.Proposal.Tools[0] != "create_organization" {
		t.Fatalf("proposal tools = %v, want [create_organization]", payload.Proposal.Tools)
	}
	if payload.Proposal.RiskLevel != "medium" {
		t.Fatalf("risk_level = %q, want medium", payload.Proposal.RiskLevel)
	}
	if !strings.Contains(payload.Proposal.OperatorSummary, "Northstar Labs") {
		t.Fatalf("operator_summary = %q, want Northstar Labs", payload.Proposal.OperatorSummary)
	}
	if !slices.Contains(payload.Proposal.AffectedResources, "organization:Northstar Labs") {
		t.Fatalf("affected_resources = %v, want organization:Northstar Labs", payload.Proposal.AffectedResources)
	}
}

func TestExecuteCreateOrganizationPlannedCall_PersistsOrganization(t *testing.T) {
	s := newTestServer()

	created, err := s.executeCreateOrganizationPlannedCall(context.Background(), protocol.PlannedToolCall{
		Name: "create_organization",
		Arguments: map[string]any{
			"name":       "Northstar Labs",
			"purpose":    "Coordinate Q4 product launch across marketing and engineering",
			"start_mode": "empty",
		},
	})
	if err != nil {
		t.Fatalf("executeCreateOrganizationPlannedCall error = %v", err)
	}
	if created.ID == "" {
		t.Fatal("expected created organization ID")
	}
	if created.Name != "Northstar Labs" {
		t.Fatalf("name = %q, want Northstar Labs", created.Name)
	}
	if created.StartMode != OrganizationStartModeEmpty {
		t.Fatalf("start_mode = %q, want %q", created.StartMode, OrganizationStartModeEmpty)
	}

	stored, ok := s.organizationStore().Get(created.ID)
	if !ok {
		t.Fatalf("organization %q not found in organizationStore", created.ID)
	}
	if stored.Name != "Northstar Labs" || stored.Purpose != "Coordinate Q4 product launch across marketing and engineering" {
		t.Fatalf("stored organization mismatch: %+v", stored)
	}

	// Verify executePlannedToolCalls intercepts create_organization directly on the control plane.
	pkgSummary, executedOrg, err := s.executePlannedToolCalls(context.Background(), nil, &protocol.ScopeValidation{
		Tools: []string{"create_organization"},
		PlannedToolCalls: []protocol.PlannedToolCall{
			{
				Name: "create_organization",
				Arguments: map[string]any{
					"name":       "Helios Studio",
					"purpose":    "Persistent research workspace",
					"start_mode": "empty",
				},
			},
		},
	}, "operator", "run-org-1", "proof-org-1")
	if err != nil {
		t.Fatalf("executePlannedToolCalls(create_organization) error = %v", err)
	}
	if pkgSummary != nil {
		t.Fatalf("expected nil packageSummary for create_organization, got %+v", pkgSummary)
	}
	if executedOrg == nil || executedOrg.Name != "Helios Studio" {
		t.Fatalf("executedOrg = %+v, want Helios Studio", executedOrg)
	}
	if _, ok := s.organizationStore().Get(executedOrg.ID); !ok {
		t.Fatalf("executed organization %q not persisted in organizationStore", executedOrg.ID)
	}

	if _, err := s.executeCreateOrganizationPlannedCall(context.Background(), protocol.PlannedToolCall{
		Name:      "create_organization",
		Arguments: map[string]any{"purpose": "missing name"},
	}); err == nil {
		t.Fatal("expected error when organization name is missing")
	}
}
