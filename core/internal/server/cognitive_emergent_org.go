package server

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"github.com/mycelis/core/pkg/protocol"
)

var (
	orgFormationPattern    = regexp.MustCompile(`(?i)\b(?:create|form|establish|stand up|spin up|set up|setup|start|launch)\s+(?:a\s+|an\s+)?(?:new\s+)?(?:persistent\s+|durable\s+)?(?:ai\s+)?organization\b`)
	orgNamedCuePattern     = regexp.MustCompile("(?i)\\b(?:named|called)\\s+(?:[\"'`]([^\"'`]+)[\"'`]|([A-Za-z0-9][A-Za-z0-9\\s&/_-]{1,64}))")
	orgQuotedNamePattern   = regexp.MustCompile("[\"'`]([A-Za-z0-9][A-Za-z0-9\\s&/_-]{1,64})[\"'`]")
	orgTemplateIDPattern   = regexp.MustCompile(`(?i)\b(?:using|from|with)\s+template\s+([a-z0-9][a-z0-9_-]{1,64})\b`)
	explicitFilePathRegexp = regexp.MustCompile(`(?i)(?:workspace/|\./|\b[a-z0-9_-]+/[a-z0-9._-]+\b|\b[a-z0-9_-]+\.(?:go|ts|tsx|js|jsx|py|md|json|yaml|yml|toml|sql|html|css|txt|sh)\b)`)
)

func normalizeUnderstandingText(text string) string {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return ""
	}
	return strings.Join(strings.Fields(strings.ReplaceAll(strings.ToLower(trimmed), "’", "'")), " ")
}

// isExploratoryUnderstandingRequest identifies exploratory/clarification prompts
// that should stay in collaborative understanding (State 2) instead of firing
// mutation proposals, unless explicit concrete mutation cues are present.
func isExploratoryUnderstandingRequest(text string) bool {
	directive := stripQuotedMarkdownBlocks(text)
	lower := normalizeUnderstandingText(directive)
	if lower == "" {
		return false
	}
	if hasOrganizationFormationIntent(directive) || hasProjectFormationIntent(directive) || namedFilePattern.MatchString(directive) ||
		isCodexTaskBundleRequest(lower) || explicitFilePathRegexp.MatchString(lower) {
		return false
	}

	explicitMutationCues := []string{
		"write_file", "create_team", "create_organization", "create_project",
		"put a team together", "put together a team", "create a team", "launch a team",
		"codex task", "deliverable", "broadcast", "publish signal", "publish a signal",
	}
	if requestContainsAny(lower, explicitMutationCues) {
		return false
	}

	exploratoryPhrases := []string{
		"help me think through", "think through", "brainstorm",
		"let's explore", "lets explore", "what should we consider",
		"compare options", "challenge my assumptions", "how should we approach",
		"walk me through", "talk through", "refine my objectives",
		"clarify my objectives", "explore options", "weigh tradeoffs", "weigh the tradeoffs",
	}
	return requestContainsAny(lower, exploratoryPhrases)
}

// hasOrganizationFormationIntent detects explicit operator intent to form or
// stand up a persistent AI Organization.
func hasOrganizationFormationIntent(text string) bool {
	lower := normalizeUnderstandingText(stripQuotedMarkdownBlocks(text))
	if lower == "" {
		return false
	}
	return strings.Contains(lower, "create_organization") || orgFormationPattern.MatchString(lower)
}

func inferCreateOrganizationPlanCallFromRequest(latestRequest, agentText string) (protocol.PlannedToolCall, bool) {
	if parsed, ok := parsePlannedToolCall(agentText); ok && strings.TrimSpace(parsed.Name) == "create_organization" {
		if normalized, ok := normalizeCreateOrganizationPlannedCall(parsed, latestRequest); ok {
			return normalized, true
		}
	}
	if !hasOrganizationFormationIntent(latestRequest) {
		return protocol.PlannedToolCall{}, false
	}

	trimmed := strings.TrimSpace(latestRequest)
	name := extractOrganizationNameFromRequest(trimmed)
	purpose := trimmed
	if purpose == "" {
		purpose = fmt.Sprintf("Persistent AI Organization for %s.", name)
	}

	startMode := OrganizationStartModeEmpty
	templateID := ""
	if match := orgTemplateIDPattern.FindStringSubmatch(trimmed); len(match) >= 2 {
		if id := strings.TrimSpace(match[1]); id != "" {
			templateID = id
			startMode = OrganizationStartModeTemplate
		}
	}
	return buildCreateOrganizationPlannedCall(name, purpose, startMode, templateID), true
}

func normalizeCreateOrganizationPlannedCall(call protocol.PlannedToolCall, fallbackRequest string) (protocol.PlannedToolCall, bool) {
	name := firstNonEmptyString(call.Arguments["name"], call.Arguments["organization_name"], call.Arguments["title"])
	if name == "" && strings.TrimSpace(fallbackRequest) != "" {
		name = extractOrganizationNameFromRequest(fallbackRequest)
	}
	if name == "" {
		return protocol.PlannedToolCall{}, false
	}

	purpose := firstNonEmptyString(call.Arguments["purpose"], call.Arguments["goal"], call.Arguments["description"], strings.TrimSpace(fallbackRequest))
	if purpose == "" {
		purpose = fmt.Sprintf("Persistent AI Organization for %s.", name)
	}

	templateID := firstNonEmptyString(call.Arguments["template_id"])
	startMode := OrganizationStartModeEmpty
	if strings.EqualFold(firstNonEmptyString(call.Arguments["start_mode"]), string(OrganizationStartModeTemplate)) && templateID != "" {
		startMode = OrganizationStartModeTemplate
	} else {
		templateID = ""
	}
	return buildCreateOrganizationPlannedCall(name, purpose, startMode, templateID), true
}

func buildCreateOrganizationPlannedCall(name, purpose string, startMode OrganizationStartMode, templateID string) protocol.PlannedToolCall {
	args := map[string]any{
		"name":       name,
		"purpose":    purpose,
		"start_mode": string(startMode),
	}
	if templateID != "" {
		args["template_id"] = templateID
	}
	return protocol.PlannedToolCall{Name: "create_organization", Arguments: args}
}

func extractOrganizationNameFromRequest(request string) string {
	trimmed := strings.TrimSpace(request)
	if trimmed == "" {
		return "AI Organization"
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
	for _, marker := range []string{" organization for ", " organization to ", " organization focused on ", " organization around "} {
		if idx := strings.Index(lower, marker); idx >= 0 {
			goal := trimLeadingOrgGoalArticles(trimOrganizationNameStopWords(trimmed[idx+len(marker):]))
			if cleaned := cleanOrganizationTitle(goal, true); cleaned != "" {
				return cleaned
			}
		}
	}
	return "AI Organization"
}

func trimOrganizationNameStopWords(raw string) string {
	candidate := strings.TrimSpace(raw)
	lower := strings.ToLower(candidate)
	stops := []string{" for ", " to ", " that ", " with ", " focused on ", " using ", " from ", " so ", ",", ".", ";", "?", "!"}
	for _, stop := range stops {
		if idx := strings.Index(lower, stop); idx > 0 {
			candidate = strings.TrimSpace(candidate[:idx])
			lower = strings.ToLower(candidate)
		}
	}
	return strings.Trim(candidate, "\"'` ")
}

func trimLeadingOrgGoalArticles(raw string) string {
	words := strings.Fields(strings.TrimSpace(raw))
	for len(words) > 0 {
		switch strings.ToLower(words[0]) {
		case "a", "an", "the", "our", "my", "this", "coordinating", "managing", "running", "handling":
			words = words[1:]
		default:
			return strings.Join(words, " ")
		}
	}
	return ""
}

func cleanOrganizationTitle(raw string, appendSuffix bool) string {
	fields := strings.Fields(strings.Trim(strings.TrimSpace(raw), "\"'`.,;:!?"))
	if len(fields) == 0 {
		return ""
	}
	if len(fields) > 5 {
		fields = fields[:5]
	}

	words := make([]string, 0, len(fields))
	for _, w := range fields {
		lower := strings.ToLower(w)
		switch {
		case lower == "ai" || lower == "ops" || lower == "gtm" || lower == "b2b" || lower == "b2c" || lower == "ml" || lower == "qa" || lower == "hr" || lower == "it":
			words = append(words, strings.ToUpper(lower))
		case isShortAlnumToken(w):
			words = append(words, strings.ToUpper(w))
		default:
			runes := []rune(lower)
			runes[0] = unicode.ToUpper(runes[0])
			words = append(words, string(runes))
		}
	}

	title := strings.Join(words, " ")
	if appendSuffix {
		lowerTitle := strings.ToLower(title)
		if !strings.HasSuffix(lowerTitle, "organization") && !strings.HasSuffix(lowerTitle, "org") &&
			!strings.HasSuffix(lowerTitle, "labs") && !strings.HasSuffix(lowerTitle, "studio") &&
			!strings.HasSuffix(lowerTitle, "group") && !strings.HasSuffix(lowerTitle, "ops") {
			title += " Organization"
		}
	}
	return title
}

func isShortAlnumToken(word string) bool {
	if len(word) < 2 || len(word) > 5 {
		return false
	}
	hasLetter, hasDigit, allUpperOrDigit := false, false, true
	for _, r := range word {
		if unicode.IsLetter(r) {
			hasLetter = true
		}
		if unicode.IsDigit(r) {
			hasDigit = true
		}
		if !unicode.IsUpper(r) && !unicode.IsDigit(r) {
			allUpperOrDigit = false
		}
	}
	return (hasLetter && hasDigit && len(word) <= 4) || (hasLetter && allUpperOrDigit)
}

func (s *AdminServer) executeCreateOrganizationPlannedCall(ctx context.Context, planned protocol.PlannedToolCall) (OrganizationHomePayload, error) {
	name := firstNonEmptyString(planned.Arguments["name"], planned.Arguments["organization_name"])
	if name == "" {
		return OrganizationHomePayload{}, fmt.Errorf("organization name is required")
	}
	purpose := firstNonEmptyString(planned.Arguments["purpose"], planned.Arguments["goal"])
	if purpose == "" {
		return OrganizationHomePayload{}, fmt.Errorf("organization purpose is required")
	}

	templateID := firstNonEmptyString(planned.Arguments["template_id"])
	startMode := OrganizationStartModeEmpty
	var template *OrganizationStarterTemplate
	if strings.EqualFold(firstNonEmptyString(planned.Arguments["start_mode"]), string(OrganizationStartModeTemplate)) && templateID != "" {
		resolved, err := s.resolveStarterCatalogEntry(templateID)
		if err != nil {
			return OrganizationHomePayload{}, fmt.Errorf("starter template %q not found: %w", templateID, err)
		}
		startMode = OrganizationStartModeTemplate
		template = resolved
	}

	home := s.buildOrganizationHome(OrganizationCreateRequest{
		Name:       name,
		Purpose:    purpose,
		StartMode:  startMode,
		TemplateID: templateID,
	}, template)
	saved, err := s.organizationStore().SaveContext(ctx, home)
	if err != nil {
		return OrganizationHomePayload{}, err
	}
	s.loopProfileStore().EnsureDefaults(saved)
	s.emitReviewLoopEvent(saved.ID, ReviewLoopEventOrganizationCreated)
	return saved, nil
}
