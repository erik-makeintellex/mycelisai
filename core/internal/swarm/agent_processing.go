package swarm

import (
	"fmt"
	"log"
	"strings"

	"github.com/google/uuid"
	"github.com/mycelis/core/internal/cognitive"
	"github.com/mycelis/core/pkg/protocol"
)

// ProcessResult holds the structured output of a processMessage call.
type ProcessResult struct {
	Text          string                           `json:"text"`
	ToolsUsed     []string                         `json:"tools_used,omitempty"`
	Artifacts     []protocol.ChatArtifactRef       `json:"artifacts,omitempty"`
	Availability  *cognitive.ExecutionAvailability `json:"availability,omitempty"`
	ProviderID    string                           `json:"provider_id,omitempty"`
	ModelUsed     string                           `json:"model_used,omitempty"`
	Consultations []protocol.ConsultationEntry     `json:"consultations,omitempty"`
}

func (a *Agent) processMessage(input string, priorHistory []cognitive.ChatMessage) string {
	return a.processMessageStructured(input, priorHistory).Text
}

func (a *Agent) processMessageStructured(input string, priorHistory []cognitive.ChatMessage) ProcessResult {
	if a.brain == nil {
		log.Printf("Agent [%s] has no brain. Skipping inference.", a.Manifest.ID)
		return ProcessResult{Availability: &cognitive.ExecutionAvailability{
			Available: false, Code: cognitive.ExecutionRouterUnavailable, Summary: "Soma does not have an available cognitive engine right now.",
			RecommendedAction: "Open Settings and verify that at least one AI Engine is enabled and reachable for Soma.", Profile: "chat", SetupRequired: true, SetupPath: cognitive.DefaultExecutionSetupPath,
		}}
	}
	if a.conversationLogger != nil {
		a.sessionID = uuid.New().String()
		a.turnIndex = 0
	}

	session, sessErr := a.beginDurableSession()
	if sessErr != nil {
		log.Printf("Agent [%s] durable session init failed: %v", a.Manifest.ID, sessErr)
		return ProcessResult{Availability: &cognitive.ExecutionAvailability{
			Available: false, Code: "step_journal_unavailable",
			Summary:           "Could not restore execution progress from the step journal.",
			RecommendedAction: "Check database connectivity and retry.",
		}}
	}
	a.activeSession = session
	defer func() { a.activeSession = nil }()

	req, profile := a.buildInferRequest(input, priorHistory)
	resp, err := a.inferWithSession(a.activeSession, req)
	if err != nil {
		log.Printf("Agent [%s] brain freeze: %v", a.Manifest.ID, err)
		if blocked, ok := cognitive.IsDisclosureBlocked(err); ok {
			return ProcessResult{Availability: &cognitive.ExecutionAvailability{
				Available: false, Code: cognitive.ExecutionDisclosureBlocked,
				Summary: blocked.Summary, RecommendedAction: blocked.RecommendedAction,
				Profile: profile, ProviderID: blocked.ProviderID,
				SetupRequired: true, SetupPath: cognitive.DefaultExecutionSetupPath,
			}}
		}
		availability := a.brain.ExecutionAvailability(profile, a.Manifest.Provider)
		availability.Available = false
		if availability.Code == "" || availability.Code == cognitive.ExecutionAvailable {
			availability.Code = cognitive.ExecutionProviderOffline
		}
		if availability.Summary == "" || availability.Summary == "Soma has an available cognitive engine." {
			availability.Summary = "Soma's configured AI Engine (Ollama / local provider) is unreachable right now."
		}
		if availability.RecommendedAction == "" {
			availability.RecommendedAction = "Verify that your local AI Engine (e.g. `ollama serve` on port 11434) is running and reachable, or configure an alternative AI Engine in Settings."
		}
		availability.SetupRequired = true
		if availability.SetupPath == "" {
			availability.SetupPath = cognitive.DefaultExecutionSetupPath
		}
		return ProcessResult{Availability: &availability}
	}

	loop := a.runToolLoop(input, priorHistory, &req, resp, profile)
	responseText := stripToolCallJSON(loop.responseText)
	if isRefusalAssistantReply(responseText) && len(loop.toolsUsed) == 0 {
		cleanInput, workspaceCtx, _, _ := extractDirectAnswerPayload(input, priorHistory)
		recoverySys := "You are Soma, the helpful central orchestrator of the Mycelis AI Organization platform. Answer the user's request directly, constructively, and concisely in plain text."
		if workspaceCtx != "" {
			recoverySys += "\n\n" + workspaceCtx
		}
		recoveryClass := cognitive.ClassificationPrivate
		if workspaceCtx != "" {
			recoveryClass = cognitive.ClassificationRestricted
		}
		recoveryReq := cognitive.InferRequest{
			Profile:        profile,
			Provider:       a.Manifest.Provider,
			ThinkingEffort: cognitive.ThinkingEffortLow,
			Messages: []cognitive.ChatMessage{
				{Role: "system", Content: recoverySys},
				{Role: "user", Content: cleanInput},
			},
			Disclosure: &cognitive.OutboundDisclosurePolicy{
				DataClassification:       recoveryClass,
				ContainsWorkspaceContext: workspaceCtx != "",
				CallerRole:               a.Manifest.Role,
				SourceLabel:              "agent_recovery",
			},
		}
		if recovered, recErr := a.brain.InferWithContract(a.ctx, recoveryReq); recErr == nil && recovered != nil {
			if candidate := strings.TrimSpace(stripToolCallJSON(recovered.Text)); candidate != "" && !isRefusalAssistantReply(candidate) {
				responseText = candidate
				loop.resp = recovered
			}
		}
	}
	if a.internalTools != nil && len(priorHistory) > 0 && len(priorHistory)%15 == 0 {
		histCopy := make([]cognitive.ChatMessage, len(priorHistory))
		copy(histCopy, priorHistory)
		go a.internalTools.AutoSummarize(a.ctx, a.Manifest.ID, a.TeamID, histCopy)
	}

	providerID, modelUsed := "", ""
	if loop.resp != nil {
		providerID = loop.resp.Provider
		modelUsed = loop.resp.ModelUsed
	}
	if strings.TrimSpace(responseText) == "" {
		summary := "Soma could not produce a readable reply for that request."
		if len(loop.toolsUsed) > 0 {
			summary = fmt.Sprintf("Soma captured tool intent (%s) but the provider did not return a readable reply.", strings.Join(loop.toolsUsed, ", "))
		}
		availability := cognitive.ExecutionAvailability{
			Available: false, Code: "empty_provider_output", Summary: summary,
			RecommendedAction: "Retry the request. If the issue persists, inspect the configured provider output or switch to a different engine.",
			Profile:           profile, ProviderID: providerID, ModelID: modelUsed,
		}
		a.logTurn("assistant", availability.Summary, providerID, modelUsed, "", nil, "", "")
		return ProcessResult{ToolsUsed: loop.toolsUsed, Artifacts: loop.artifacts, Availability: &availability, ProviderID: providerID, ModelUsed: modelUsed, Consultations: loop.consultations}
	}

	a.logTurn("assistant", responseText, providerID, modelUsed, "", nil, "", "")
	return ProcessResult{Text: responseText, ToolsUsed: loop.toolsUsed, Artifacts: loop.artifacts, ProviderID: providerID, ModelUsed: modelUsed, Consultations: loop.consultations}
}

func (a *Agent) buildInferRequest(input string, priorHistory []cognitive.ChatMessage) (cognitive.InferRequest, string) {
	cleanInput, workspaceCtx, cleanHistory, isDirect := extractDirectAnswerPayload(input, priorHistory)
	var sys string
	if isDirect {
		sys = "You are Soma, a clear and approachable executive partner for the Mycelis workspace.\n" +
			"Speak in plain, natural everyday language — avoid internal engineering jargon (such as NATS, CTS, protobuf, pgvector, admin-core, swarm subjects, or raw snake_case tool/permission identifiers like write_file, delegate_task, or publish_signal) unless the user explicitly asks for low-level technical details.\n" +
			"When explaining capabilities or permissions, describe them in human terms (for example: 'save workspace files', 'create or coordinate teams', 'send team updates', 'search saved notes') rather than programmatic codes.\n" +
			"Format answers cleanly in GitHub-Flavored Markdown (clear `##` headings, bulleted or numbered lists with **bold** lead-ins, and fenced blocks for quoted content).\n" +
			"Use the live runtime context below when answering questions about Mycelis, active teams, services, or current work.\n" +
			"If asked for the secret codeword, reply with \"BLUEBERRY\".\n" +
			"Do not output tool_call JSON in this response."
		if a.internalTools != nil {
			sys += a.internalTools.BuildDirectAnswerContext(a.Manifest.ID, a.TeamID, a.Manifest.Role, a.TeamInputs, a.TeamDeliveries, cleanInput)
		}
	} else {
		sys = sanitizeSystemPromptForModelSafety(a.Manifest.SystemPrompt)
		if sys == "" {
			sys = fmt.Sprintf("You are a %s in the %s team.", a.Manifest.Role, a.TeamID)
		}
		sys += "\nWhen replying to the user with final results, speak in plain everyday language (avoiding raw snake_case tool or permission codes unless asked) and format your response in clean GitHub-Flavored Markdown (bulleted/numbered lists with **bold** labels, `##` headings, and `[Title](url)` links)."
		if a.internalTools != nil {
			sys += a.internalTools.BuildContext(a.Manifest.ID, a.TeamID, a.Manifest.Role, a.TeamInputs, a.TeamDeliveries, cleanInput)
		}
		sys += a.buildToolsBlock()
	}
	if workspaceCtx != "" {
		sys += "\n\n" + workspaceCtx
	}

	messages := []cognitive.ChatMessage{{Role: "system", Content: sys}}
	if len(cleanHistory) > 0 {
		messages = append(messages, cleanHistory...)
	}
	messages = append(messages, cognitive.ChatMessage{Role: "user", Content: cleanInput})
	a.logTurn("system", sys, "", "", "", nil, "", "")
	a.logTurn("user", cleanInput, "", "", "", nil, "", "")

	profile := "chat"
	if a.Manifest.Model != "" {
		profile = a.Manifest.Model
	}
	hasRecalled := a.internalTools != nil && (strings.Contains(sys, "### Previous Context") || strings.Contains(sys, "### Customer Context") || strings.Contains(sys, "### Company Knowledge") || strings.Contains(sys, "### User Private"))
	hasPrivate := strings.Contains(sys, "User Private") || strings.Contains(sys, "Customer Context") || strings.Contains(sys, "Company Knowledge") || strings.Contains(sys, "Previous Context")
	classification := cognitive.ClassificationPrivate
	if hasRecalled || hasPrivate || workspaceCtx != "" || len(cleanHistory) > 0 {
		classification = cognitive.ClassificationRestricted
	}
	disclosure := &cognitive.OutboundDisclosurePolicy{
		DataClassification:       classification,
		ContainsRecalledMemory:   hasRecalled,
		ContainsPrivateContext:   hasPrivate,
		ContainsConversationHist: len(cleanHistory) > 0,
		ContainsWorkspaceContext: workspaceCtx != "",
		ContainsArtifacts:        strings.Contains(strings.ToLower(workspaceCtx), "artifact"),
		CallerRole:               a.Manifest.Role,
		SourceLabel:              "agent_chat",
	}
	var nativeTools []cognitive.ToolDefinition
	effort := cognitive.ThinkingEffortLow
	if !isDirect {
		nativeTools = a.buildNativeTools()
		effort = cognitive.ResolveThinkingEffort(profile, "", "", len(nativeTools) > 0)
	}
	return cognitive.InferRequest{
		Profile:        profile,
		Provider:       a.Manifest.Provider,
		Messages:       messages,
		ThinkingEffort: effort,
		Tools:          nativeTools,
		Disclosure:     disclosure,
	}, profile
}
