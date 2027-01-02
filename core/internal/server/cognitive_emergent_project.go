package server

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"strings"

	"github.com/mycelis/core/internal/projects"
	"github.com/mycelis/core/internal/runs"
	"github.com/mycelis/core/pkg/protocol"
)

type plannedExecutionOutcome struct {
	Package *packageOutputSummary
	Org     *OrganizationHomePayload
	Project *projects.Project
}

func (s *AdminServer) executePlannedToolCalls(ctx context.Context, tx *sql.Tx, scope *protocol.ScopeValidation, auditUser, runID, proofID string) (*packageOutputSummary, *OrganizationHomePayload, error) {
	outcome, err := s.executePlannedToolCallsOutcome(ctx, tx, scope, auditUser, runID, proofID)
	if err != nil {
		return nil, nil, err
	}
	return outcome.Package, outcome.Org, nil
}

var (
	projectFormationPattern = regexp.MustCompile(`(?i)\b(?:create|form|establish|start|spin up|set up|setup|launch|open|turn this into|organize this into)\s+(?:a\s+|an\s+)?(?:new\s+)?(?:persistent\s+|durable\s+|ongoing\s+)?project\b`)
	projectFilesNoiseRegex  = regexp.MustCompile(`(?i)\bproject\s+(?:files?|folder|directory|scaffold|bundle)\b`)
)

// hasProjectFormationIntent detects explicit operator intent to form a durable
// Project working context (Slice P4) without misclassifying file-generation
// prompts such as "create project files".
func hasProjectFormationIntent(text string) bool {
	directive := stripQuotedMarkdownBlocks(text)
	lower := normalizeUnderstandingText(directive)
	if lower == "" || projectFilesNoiseRegex.MatchString(lower) {
		return false
	}
	if strings.Contains(lower, "create_project") {
		return true
	}
	if hasOrganizationFormationIntent(directive) {
		return false
	}
	return projectFormationPattern.MatchString(lower)
}

func inferCreateProjectPlanCallFromRequest(latestRequest, agentText string) (protocol.PlannedToolCall, bool) {
	if parsed, ok := parsePlannedToolCall(agentText); ok && strings.TrimSpace(parsed.Name) == "create_project" {
		if normalized, ok := normalizeCreateProjectPlannedCall(parsed, latestRequest); ok {
			return normalized, true
		}
	}
	if !hasProjectFormationIntent(latestRequest) {
		return protocol.PlannedToolCall{}, false
	}
	trimmed := strings.TrimSpace(latestRequest)
	name := extractProjectNameFromRequest(trimmed)
	purpose := trimmed
	if purpose == "" {
		purpose = fmt.Sprintf("Durable working context for %s.", name)
	}
	return buildCreateProjectPlannedCall(name, purpose, "", ""), true
}

func normalizeCreateProjectPlannedCall(call protocol.PlannedToolCall, fallbackRequest string) (protocol.PlannedToolCall, bool) {
	name := firstNonEmptyString(call.Arguments["name"], call.Arguments["project_name"], call.Arguments["title"])
	if name == "" && strings.TrimSpace(fallbackRequest) != "" {
		name = extractProjectNameFromRequest(fallbackRequest)
	}
	if name == "" {
		return protocol.PlannedToolCall{}, false
	}
	purpose := firstNonEmptyString(call.Arguments["purpose"], call.Arguments["goal"], call.Arguments["description"], strings.TrimSpace(fallbackRequest))
	if purpose == "" {
		purpose = fmt.Sprintf("Durable working context for %s.", name)
	}
	instructions := firstNonEmptyString(call.Arguments["instructions"])
	orgID := firstNonEmptyString(call.Arguments["organization_id"])
	return buildCreateProjectPlannedCall(name, purpose, instructions, orgID), true
}

func buildCreateProjectPlannedCall(name, purpose, instructions, organizationID string) protocol.PlannedToolCall {
	args := map[string]any{
		"name":    name,
		"purpose": purpose,
	}
	if strings.TrimSpace(instructions) != "" {
		args["instructions"] = strings.TrimSpace(instructions)
	}
	if strings.TrimSpace(organizationID) != "" {
		args["organization_id"] = strings.TrimSpace(organizationID)
	}
	return protocol.PlannedToolCall{Name: "create_project", Arguments: args}
}

func extractProjectNameFromRequest(request string) string {
	trimmed := strings.TrimSpace(request)
	if trimmed == "" {
		return "New Project"
	}
	if match := orgNamedCuePattern.FindStringSubmatch(trimmed); len(match) >= 3 {
		candidate := firstNonEmptyString(match[1], trimOrganizationNameStopWords(match[2]))
		if cleaned := cleanOrganizationTitle(candidate, false); cleaned != "" {
			return cleaned
		}
	}
	if match := orgQuotedNamePattern.FindStringSubmatch(trimmed); len(match) >= 2 {
		if cleaned := cleanOrganizationTitle(match[1], false); cleaned != "" {
			return cleaned
		}
	}
	lower := strings.ToLower(trimmed)
	for _, marker := range []string{" project for ", " project to ", " project focused on ", " project around ", " project on "} {
		if idx := strings.Index(lower, marker); idx >= 0 {
			goal := trimLeadingOrgGoalArticles(trimOrganizationNameStopWords(trimmed[idx+len(marker):]))
			if cleaned := cleanOrganizationTitle(goal, false); cleaned != "" {
				return cleaned
			}
		}
	}
	return "New Project"
}

// inferEmergentEntityPlanCalls handles deterministic planning for both
// create_organization (Slice C) and create_project (Slice P4) proposals.
func inferEmergentEntityPlanCalls(latestRequest, agentText string, mutTools []string) []protocol.PlannedToolCall {
	var planned []protocol.PlannedToolCall
	for _, tool := range mutTools {
		switch tool {
		case "create_organization":
			if orgCall, ok := inferCreateOrganizationPlanCallFromRequest(latestRequest, agentText); ok {
				planned = append(planned, orgCall)
			}
		case "create_project":
			if projCall, ok := inferCreateProjectPlanCallFromRequest(latestRequest, agentText); ok {
				planned = append(planned, projCall)
			}
		}
	}
	return planned
}

// executeCreateProjectPlannedCall persists a confirmed CE-1 create_project
// proposal through the tenant-isolated, RLS-enforced projects.Store.
func (s *AdminServer) executeCreateProjectPlannedCall(ctx context.Context, planned protocol.PlannedToolCall, createdBy string) (*projects.Project, error) {
	if s.Projects == nil {
		return nil, projects.ErrStoreUnavailable
	}
	name := firstNonEmptyString(planned.Arguments["name"], planned.Arguments["project_name"])
	if name == "" {
		return nil, fmt.Errorf("project name is required")
	}
	purpose := firstNonEmptyString(planned.Arguments["purpose"], planned.Arguments["goal"])
	instructions := firstNonEmptyString(planned.Arguments["instructions"])
	orgID := firstNonEmptyString(planned.Arguments["organization_id"])
	tenantID := runs.TenantIDFromContext(ctx)

	return s.Projects.Create(ctx, tenantID, createdBy, projects.CreateInput{
		Name:           name,
		Purpose:        purpose,
		Instructions:   instructions,
		OrganizationID: orgID,
		Status:         projects.StatusActive,
	})
}
