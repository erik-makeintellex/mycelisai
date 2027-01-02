package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/mycelis/core/pkg/protocol"
)

var permissionLabelReplacements = []struct {
	code  string
	human string
}{
	{"promote_deployment_context", "promote approved company knowledge"},
	{"load_deployment_context", "update shared project knowledge"},
	{"instantiate_conversation_template", "use a saved request template"},
	{"store_conversation_template", "save a reusable request template"},
	{"research_for_blueprint", "gather context for a workflow plan"},
	{"summarize_conversation", "save a conversation summary"},
	{"list_available_tools", "view available capabilities"},
	{"get_system_status", "check workspace status"},
	{"remote_node_execution", "run on a remote worker"},
	{"triggers:auto_execute", "run automatic triggers without approval"},
	{"generate_blueprint", "draft a workflow plan"},
	{"create_organization", "create an AI Organization"},
	{"create_project", "create a durable project"},
	{"save_cached_image", "save generated media to workspace"},
	{"external_data_use", "use an external service or data"},
	{"browser_research", "search and read web pages"},
	{"media_generation", "generate images or media"},
	{"api_data_access", "connect to an external service"},
	{"consult_council", "ask a specialist advisor"},
	{"capability_risk", "changes workspace or team state"},
	{"organizations:read", "view AI Organizations"},
	{"organizations:*", "manage AI Organizations"},
	{"tool_execution", "send a team update or run a tool"},
	{"delegate_task", "assign work to a team"},
	{"publish_signal", "send a team update"},
	{"store_artifact", "save a deliverable"},
	{"generate_image", "generate an image"},
	{"search_memory", "search saved memory"},
	{"local_command", "run an approved local check"},
	{"list_catalogue", "browse specialist templates"},
	{"list_missions", "view active workflows"},
	{"read_signals", "listen to team updates"},
	{"artifacts:read", "view workspace files"},
	{"settings:write", "update personal settings"},
	{"settings:read", "view workspace settings"},
	{"artifacts:*", "create and manage workspace files"},
	{"create_team", "create a team"},
	{"file_output", "write files in workspace"},
	{"media_output", "create or save media"},
	{"groups:write", "manage collaboration groups"},
	{"groups:read", "view collaboration groups"},
	{"memory:read", "read saved memory"},
	{"teams:read", "view teams"},
	{"write_file", "write files in workspace"},
	{"runs:read", "view workflow runs"},
	{"web_search", "search the web"},
	{"list_teams", "view active teams"},
	{"read_file", "read workspace files"},
	{"config:write", "apply configuration changes"},
	{"groups:*", "manage collaboration groups"},
	{"memory:*", "update saved memory"},
	{"teams:*", "manage teams"},
	{"chat:*", "chat and coordinate with Soma"},
	{"runs:*", "run and inspect workflows"},
	{"broadcast", "message all active teams"},
	{"delegate", "assign work to a team"},
}

var backtickCodePattern = regexp.MustCompile("`([a-z0-9_:*.-]+)`")

func humanPermissionScopeLabel(scope string) string {
	trimmed := strings.TrimSpace(strings.ToLower(scope))
	if trimmed == "*" {
		return "Full workspace administration (organizations, teams, settings, approvals, and automations)"
	}
	for _, entry := range permissionLabelReplacements {
		if entry.code == trimmed {
			return capitalizeFirst(entry.human)
		}
	}
	return capitalizeFirst(strings.ReplaceAll(strings.ReplaceAll(trimmed, ":", " "), "_", " "))
}

func capitalizeFirst(value string) string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return ""
	}
	return strings.ToUpper(trimmed[:1]) + trimmed[1:]
}

// humanizeProgrammaticPermissionLabels translates leaked programmatic tool,
// capability, and RBAC scope codes in Soma's conversational prose into plain
// English while leaving fenced markdown code blocks completely untouched.
func humanizeProgrammaticPermissionLabels(text string) string {
	if strings.TrimSpace(text) == "" {
		return text
	}
	lines := strings.Split(normalizeChatLineEndings(text), "\n")
	inFence := false
	fenceLen := 0
	for i, line := range lines {
		trimmedLeft := trimUpToThreeSpaces(line)
		if !inFence {
			if n, _, ok := parseOpeningBacktickFence(trimmedLeft); ok {
				inFence = true
				fenceLen = n
				continue
			}
			lines[i] = humanizeProseLine(line)
		} else if isClosingBacktickFence(trimmedLeft, fenceLen) {
			inFence = false
			fenceLen = 0
		}
	}
	return strings.Join(lines, "\n")
}

func humanizeProseLine(line string) string {
	if !strings.ContainsAny(line, "_:`") {
		return line
	}
	return backtickCodePattern.ReplaceAllStringFunc(line, func(match string) string {
		inner := strings.Trim(match, "`")
		lower := strings.ToLower(strings.TrimSpace(inner))
		for _, entry := range permissionLabelReplacements {
			if entry.code == lower {
				return entry.human
			}
		}
		return match
	})
}

func isPermissionsOrCapabilitiesQuestion(text string) bool {
	lower := strings.ToLower(strings.Join(strings.Fields(strings.TrimSpace(stripQuotedMarkdownBlocks(text))), " "))
	if lower == "" {
		return false
	}
	normalized := strings.TrimRight(strings.ReplaceAll(lower, "’", "'"), "?.! ")
	phrases := []string{
		"what permissions do i have",
		"what permissions do you have",
		"what are my permissions",
		"what are your permissions",
		"list my permissions",
		"list your permissions",
		"list permissions",
		"show my permissions",
		"show permissions",
		"what access do i have",
		"what can soma do",
		"what are your capabilities",
		"what capabilities do you have",
		"what can you do",
	}
	for _, phrase := range phrases {
		if normalized == phrase || strings.HasPrefix(normalized, phrase+" ") || strings.Contains(normalized, phrase) {
			if phrase == "what can you do" && len(strings.Fields(normalized)) > 7 {
				continue
			}
			return true
		}
	}
	return false
}

func (s *AdminServer) tryRespondDirectChatShortcut(w http.ResponseWriter, r *http.Request, latestDirective, organizationID, teamID, teamName string) bool {
	if isRuntimeStateQuestion(latestDirective) {
		s.respondRuntimeStateSummary(w, r, organizationID, teamID, teamName)
		return true
	}
	if isPermissionsOrCapabilitiesQuestion(latestDirective) {
		s.respondPermissionsSummary(w, r)
		return true
	}
	if playbookKind, ok := isOrchestrationPlaybookQuestion(latestDirective); ok {
		s.respondOrchestrationPlaybookAnswer(w, r, playbookKind, organizationID, teamID, teamName)
		return true
	}
	if isSearchCapabilityQuestion(latestDirective) {
		s.respondSearchCapabilitySummary(w, r)
		return true
	}
	if isMCPInventoryQuestion(latestDirective) {
		s.respondMCPInventorySummary(w, r)
		return true
	}
	if query, ok := directSearchQuery(latestDirective); ok {
		s.respondDirectSearchAnswer(w, r, query)
		return true
	}
	return false
}

func humanRoleDisplayName(role string) string {
	switch strings.ToLower(strings.TrimSpace(role)) {
	case "owner", "admin":
		return "Workspace Owner"
	case "operator":
		return "Operator"
	case "viewer":
		return "Viewer (Read-Only)"
	default:
		return "Workspace Member"
	}
}

func (s *AdminServer) buildPermissionsSummaryText(r *http.Request) string {
	role := "owner"
	var scopes []string
	if identity := IdentityFromContext(r.Context()); identity != nil {
		if effective := strings.TrimSpace(identity.EffectiveRole); effective != "" {
			role = effective
		} else if raw := strings.TrimSpace(identity.Role); raw != "" {
			role = raw
		}
		scopes = identity.Scopes
	}
	if len(scopes) == 0 {
		scopes = DefaultScopesForRole(role)
	}

	var lines []string
	lines = append(lines, "## Your Access & What Soma Can Do", "")
	lines = append(lines, fmt.Sprintf("### Your Role: %s", humanRoleDisplayName(role)))
	for _, scope := range scopes {
		lines = append(lines, "- "+humanPermissionScopeLabel(scope))
	}

	lines = append(lines, "", "### How Soma Works With You")
	lines = append(lines, "- **Conversation & planning:** Brainstorm goals, review pasted notes or quoted snippets, compare options, and answer questions directly.")
	lines = append(lines, "- **Workspace files & deliverables** *(asks for your approval first)*: Draft documents, specs, code, and multi-file bundles saved into your workspace.")
	lines = append(lines, "- **Teams & AI Organizations** *(asks for your approval first)*: Stand up specialist teams, form persistent AI Organizations, or hand off work to existing teams.")
	lines = append(lines, "- **Connected tools & shared knowledge** *(asks for your approval first)*: Search connected sources, run approved checks, or save knowledge for future sessions.")
	lines = append(lines, "", "Any change to your files, teams, or organization always appears as a clear approval card before anything runs.")
	return strings.Join(lines, "\n")
}

func (s *AdminServer) respondPermissionsSummary(w http.ResponseWriter, r *http.Request) {
	auditEventID, _ := s.createAuditEvent(
		protocol.TemplateChatToAnswer, "admin",
		"Permissions and capabilities summary",
		map[string]any{
			"actor":         "Soma",
			"user":          auditUserLabelFromRequest(r),
			"ask_class":     string(protocol.AskClassDirectAnswer),
			"action":        "answer_delivered",
			"result_status": "completed",
			"source_kind":   "system",
		},
	)

	chatPayload := protocol.ChatResponsePayload{
		Text:     s.buildPermissionsSummaryText(r),
		AskClass: protocol.AskClassDirectAnswer,
		Provenance: &protocol.AnswerProvenance{
			ResolvedIntent:  "answer",
			PermissionCheck: "pass",
			PolicyDecision:  "allow",
			AuditEventID:    auditEventID,
		},
	}
	payloadBytes, _ := json.Marshal(chatPayload)
	envelope := protocol.CTSEnvelope{
		Meta:       protocol.CTSMeta{SourceNode: "admin", Timestamp: time.Now()},
		SignalType: protocol.SignalChatResponse,
		TrustScore: protocol.TrustScoreCognitive,
		Payload:    payloadBytes,
		TemplateID: protocol.TemplateChatToAnswer,
		Mode:       protocol.ModeAnswer,
	}
	respondAPIJSON(w, http.StatusOK, protocol.NewAPISuccess(envelope))
}
