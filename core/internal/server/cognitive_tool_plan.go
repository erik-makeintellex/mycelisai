package server

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/mycelis/core/pkg/protocol"
)

func parsePlannedToolCall(text string) (protocol.PlannedToolCall, bool) {
	var envelope struct {
		ToolCall struct {
			Name      string         `json:"name"`
			Arguments map[string]any `json:"arguments"`
		} `json:"tool_call"`
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(text)), &envelope); err != nil {
		return protocol.PlannedToolCall{}, false
	}
	if strings.TrimSpace(envelope.ToolCall.Name) == "" {
		return protocol.PlannedToolCall{}, false
	}
	if envelope.ToolCall.Arguments == nil {
		envelope.ToolCall.Arguments = map[string]any{}
	}
	return normalizePlannedToolCall(protocol.PlannedToolCall{
		Name:      strings.TrimSpace(envelope.ToolCall.Name),
		Arguments: envelope.ToolCall.Arguments,
	}), true
}

func normalizePlannedToolCall(call protocol.PlannedToolCall) protocol.PlannedToolCall {
	if call.Arguments == nil {
		call.Arguments = map[string]any{}
	}

	switch strings.TrimSpace(call.Name) {
	case "write_file":
		if firstNonEmptyString(call.Arguments["path"]) == "" {
			if path := firstNonEmptyString(
				call.Arguments["file_path"],
				call.Arguments["target_path"],
				call.Arguments["filename"],
				call.Arguments["file"],
			); path != "" {
				call.Arguments["path"] = path
			}
		}
		if firstNonEmptyString(call.Arguments["content"]) == "" {
			if content := firstNonEmptyString(
				call.Arguments["body"],
				call.Arguments["text"],
			); content != "" {
				call.Arguments["content"] = content
			}
		}
	}

	return call
}

func inferWriteFilePlanFromRequest(text string) (protocol.PlannedToolCall, bool) {
	directive := stripQuotedMarkdownBlocks(text)
	if directive == "" {
		return protocol.PlannedToolCall{}, false
	}

	pathMatch := namedFilePattern.FindStringSubmatch(directive)
	if len(pathMatch) < 2 {
		return protocol.PlannedToolCall{}, false
	}

	targetPath := strings.TrimSpace(pathMatch[1])
	if targetPath == "" {
		return protocol.PlannedToolCall{}, false
	}

	content := ""
	if fenced, ok := firstNonEmptyQuotedBlockContent(text); ok {
		content = fenced
	} else if quoted := quotedContentPattern.FindStringSubmatch(directive); len(quoted) >= 2 {
		content = strings.TrimSpace(quoted[1])
	} else if prints := printsPattern.FindStringSubmatch(directive); len(prints) >= 2 {
		value := strings.TrimSpace(prints[1])
		switch strings.ToLower(filepathExt(targetPath)) {
		case ".py":
			content = fmt.Sprintf("print(%q)\n", value)
		default:
			content = value + "\n"
		}
	} else if strings.EqualFold(filepathExt(targetPath), ".py") {
		content = "print(\"hello world\")\n"
	}

	if content == "" {
		return protocol.PlannedToolCall{}, false
	}

	return protocol.PlannedToolCall{
		Name: "write_file",
		Arguments: map[string]any{
			"path":    targetPath,
			"content": content,
		},
	}, true
}

func filepathExt(targetPath string) string {
	lastDot := strings.LastIndex(targetPath, ".")
	if lastDot < 0 {
		return ""
	}
	return strings.ToLower(targetPath[lastDot:])
}

func isRunnablePlannedToolCall(call protocol.PlannedToolCall) bool {
	if strings.TrimSpace(call.Name) == "" {
		return false
	}
	if strings.TrimSpace(call.Name) == "write_file" {
		return firstNonEmptyString(call.Arguments["path"]) != "" && firstNonEmptyString(call.Arguments["content"]) != ""
	}
	return true
}

func hasDeterministicFastPathPlan(latestRequest string, mutTools []string) ([]protocol.PlannedToolCall, bool) {
	if len(mutTools) == 0 {
		return nil, false
	}
	if (hasOrganizationFormationIntent(latestRequest) && slices.Contains(mutTools, "create_organization")) ||
		(hasProjectFormationIntent(latestRequest) && slices.Contains(mutTools, "create_project")) {
		planned := buildPlannedToolCalls(chatAgentResult{}, latestRequest, mutTools)
		return planned, len(planned) > 0
	}
	if isCodexTaskBundleRequest(latestRequest) {
		planned := buildPlannedToolCalls(chatAgentResult{}, latestRequest, mutTools)
		return planned, len(planned) > 0
	}
	if _, ok := inferUserDeliverableBundlePlanFromRequest(latestRequest); ok {
		planned := buildPlannedToolCalls(chatAgentResult{}, latestRequest, mutTools)
		return planned, len(planned) > 0
	}
	if hasTeamCreationIntent(latestRequest) {
		planned := buildPlannedToolCalls(chatAgentResult{}, latestRequest, mutTools)
		return planned, len(planned) > 0
	}
	return nil, false
}

func buildFastPathProposalReplyText(display proposalDisplayContract) string {
	summary := strings.TrimSpace(display.OperatorSummary)
	if summary == "" {
		summary = "prepare your project files"
	} else {
		summary = strings.TrimSuffix(summary, ".")
		if len(summary) > 1 {
			summary = strings.ToLower(summary[:1]) + summary[1:]
		}
	}
	return fmt.Sprintf("I'm ready to start: **%s**. Click **Approve & Execute** below to kick it off, or keep typing to stack more work into the queue for Soma to review.", summary)
}

func buildPlannedToolCalls(agentResult chatAgentResult, latestRequest string, mutTools []string) []protocol.PlannedToolCall {
	planned := inferEmergentEntityPlanCalls(latestRequest, agentResult.Text, mutTools)
	hasTeamTool := false
	hasWriteFile := false
	for _, tool := range mutTools {
		switch tool {
		case "create_team", "generate_blueprint", "delegate":
			hasTeamTool = true
		case "write_file":
			hasWriteFile = true
		}
	}
	if hasTeamTool {
		if teamCalls := inferCreateTeamPlanCallsFromRequest(latestRequest, agentResult.Text); len(teamCalls) > 0 {
			planned = append(planned, teamCalls...)
		}
	}
	if hasWriteFile {
		if calls, ok := inferCodexTaskBundlePlanFromRequest(latestRequest); ok {
			return append(planned, calls...)
		}
		if calls, ok := inferUserDeliverableBundlePlanFromRequest(latestRequest); ok {
			return append(planned, calls...)
		}
	}
	if len(planned) > 0 {
		return planned
	}
	if call, ok := parsePlannedToolCall(agentResult.Text); ok && isRunnablePlannedToolCall(call) {
		planned = append(planned, normalizePlannedToolCall(call))
	}
	if len(planned) == 0 && hasWriteFile {
		if call, ok := inferWriteFilePlanFromRequest(latestRequest); ok {
			planned = append(planned, normalizePlannedToolCall(call))
		} else if call, ok := inferFallbackDeliverableWritePlan(latestRequest, agentResult.Text); ok {
			planned = append(planned, normalizePlannedToolCall(call))
		}
	}
	return planned
}

func affectedResourcesForPlannedCalls(planned []protocol.PlannedToolCall) []string {
	var resources []string
	for _, call := range planned {
		switch strings.TrimSpace(call.Name) {
		case "create_organization":
			if orgName := firstNonEmptyString(call.Arguments["name"], call.Arguments["organization_name"]); orgName != "" {
				resources = append(resources, "organization:"+orgName)
				continue
			}
		case "create_project":
			if projName := firstNonEmptyString(call.Arguments["name"], call.Arguments["project_name"]); projName != "" {
				resources = append(resources, "project:"+projName)
				continue
			}
		case "create_team":
			if teamID := firstNonEmptyString(call.Arguments["team_id"], call.Arguments["name"]); teamID != "" {
				resources = append(resources, "team:"+teamID)
				continue
			}
		case "write_file":
			if rawPath, ok := call.Arguments["path"].(string); ok && strings.TrimSpace(rawPath) != "" {
				resources = append(resources, strings.TrimSpace(rawPath))
				continue
			}
		case "publish_signal":
			if subject, ok := call.Arguments["subject"].(string); ok && strings.TrimSpace(subject) != "" {
				resources = append(resources, strings.TrimSpace(subject))
				continue
			}
		case "promote_deployment_context":
			if artifactID, ok := call.Arguments["source_artifact_id"].(string); ok && strings.TrimSpace(artifactID) != "" {
				resources = append(resources, fmt.Sprintf("company knowledge from %s", strings.TrimSpace(artifactID)))
				continue
			}
		}
		resources = append(resources, "state")
	}
	if len(resources) == 0 {
		return []string{"state"}
	}
	return uniqueOrderedTools(resources)
}

func inferAdapterKindFromTool(tool string) string {
	t := strings.ToLower(strings.TrimSpace(tool))
	switch {
	case strings.HasPrefix(t, "mcp_"), strings.Contains(t, "mcp"):
		return "mcp"
	case strings.HasPrefix(t, "http_"), strings.Contains(t, "api"), strings.Contains(t, "webhook"):
		return "openapi"
	case strings.HasPrefix(t, "host_"), t == "local_command":
		return "host"
	default:
		return "internal"
	}
}

func buildTeamExpressionsFromTools(tools []string, teamID string, rolePlan []string) []protocol.ChatTeamExpression {
	deduped := uniqueOrderedTools(tools)
	if strings.TrimSpace(teamID) == "" {
		teamID = "admin-core"
	}
	if len(rolePlan) == 0 {
		rolePlan = []string{"admin"}
	}
	expressions := make([]protocol.ChatTeamExpression, 0, len(deduped))
	for i, tool := range deduped {
		idx := i + 1
		bindingID := fmt.Sprintf("binding-%d-%s", idx, strings.ReplaceAll(tool, "_", "-"))
		expressionID := fmt.Sprintf("expr-%d", idx)
		expressions = append(expressions, protocol.ChatTeamExpression{
			ExpressionID: expressionID,
			TeamID:       teamID,
			Objective:    fmt.Sprintf("Execute %s through governed module binding", tool),
			RolePlan:     rolePlan,
			ModuleBindings: []protocol.ChatModuleBinding{
				{
					BindingID:   bindingID,
					ModuleID:    tool,
					AdapterKind: inferAdapterKindFromTool(tool),
					Operation:   tool,
				},
			},
		})
	}
	return expressions
}
