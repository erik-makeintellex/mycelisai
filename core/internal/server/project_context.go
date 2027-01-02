package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/mycelis/core/internal/conversations"
	"github.com/mycelis/core/internal/memory"
	"github.com/mycelis/core/internal/projects"
	"github.com/mycelis/core/pkg/protocol"
)

type resolvedProjectContext struct {
	Project       *projects.Project
	TenantID      string
	CallerRole    string
	CallerUser    string
	AllowPrivate  bool
	ContextBlock  string
	RecalledCount int
}

// resolveValidatedProjectContext validates an operator-supplied project_id
// fail-closed against the caller's verified tenant before any chat or stream runs.
// Returns (nil, true) when rawProjectID is empty so legacy unscoped chats work unchanged.
func (s *AdminServer) resolveValidatedProjectContext(w http.ResponseWriter, r *http.Request, rawProjectID, queryText string) (*resolvedProjectContext, bool) {
	projectID := strings.TrimSpace(rawProjectID)
	if projectID == "" {
		return nil, true
	}

	identity, tenantID, ok := requireProjectCaller(w, r, "viewer")
	if !ok {
		return nil, false
	}
	if s.Projects == nil {
		respondProjectError(w, projects.ErrStoreUnavailable)
		return nil, false
	}

	proj, err := s.Projects.Get(r.Context(), tenantID, projectID)
	if err != nil {
		respondProjectError(w, err)
		return nil, false
	}
	if proj.Status == projects.StatusArchived {
		respondAPIError(w, projects.ErrProjectArchived.Error(), http.StatusConflict)
		return nil, false
	}

	callerUser := strings.TrimSpace(identity.Username)
	if callerUser == "" {
		callerUser = identity.UserID
	}
	resolved := &resolvedProjectContext{
		Project:      proj,
		TenantID:     tenantID,
		CallerRole:   identity.Role,
		CallerUser:   callerUser,
		AllowPrivate: HasMinimumRole(identity, "operator"),
	}
	if strings.TrimSpace(queryText) != "" {
		resolved.ContextBlock, resolved.RecalledCount = s.buildScopedProjectContextBlock(r.Context(), resolved, queryText)
	}
	return resolved, true
}

// buildScopedProjectContextBlock assembles labeled, token-aware project context
// keeping project instructions strictly subordinate to runtime governance and
// retrieving project-only vectors via pre-retrieval Authorization + Arbitration.
func (s *AdminServer) buildScopedProjectContextBlock(ctx context.Context, pctx *resolvedProjectContext, queryText string) (string, int) {
	if pctx == nil || pctx.Project == nil {
		return "", 0
	}
	proj := pctx.Project
	var sections []string

	var metaLines []string
	metaLines = append(metaLines, "[PROJECT CONTEXT]")
	metaLines = append(metaLines, fmt.Sprintf("Project: %s (id: %s).", normalizeChatWorkspaceName(proj.Name), proj.ID))
	if purpose := normalizeChatWorkspaceName(proj.Purpose); purpose != "" {
		metaLines = append(metaLines, fmt.Sprintf("Project purpose: %s.", purpose))
	}
	sections = append(sections, strings.Join(metaLines, "\n"))

	if instr := strings.TrimSpace(proj.Instructions); instr != "" {
		if len(instr) > 1200 {
			instr = instr[:1200] + "..."
		}
		sections = append(sections,
			"[PROJECT INSTRUCTIONS — SUBORDINATE TO SYSTEM GOVERNANCE, TOOL CONTRACTS, AUTHORIZATION, AND DISCLOSURE POLICY]\n"+instr)
	}

	recalled := s.recallScopedProjectKnowledge(ctx, pctx, queryText)
	if len(recalled) > 0 {
		lines := make([]string, 0, len(recalled)+1)
		lines = append(lines, "[PROJECT KNOWLEDGE — AUTHORIZED SCOPED RECALL]")
		for _, item := range recalled {
			snippet := strings.Join(strings.Fields(strings.TrimSpace(item.Content)), " ")
			if len(snippet) > 260 {
				snippet = snippet[:260] + "..."
			}
			if snippet != "" {
				lines = append(lines, fmt.Sprintf("- [%s] %s", item.ID, snippet))
			}
		}
		if len(lines) > 1 {
			sections = append(sections, strings.Join(lines, "\n"))
		}
	}

	sharedRecalled := s.recallSubscribedSharedChannelKnowledge(ctx, pctx, queryText)
	if sharedSection := formatSubscribedSharedChannelSection(sharedRecalled); sharedSection != "" {
		sections = append(sections, sharedSection)
	}

	return strings.Join(sections, "\n\n"), len(recalled) + len(sharedRecalled)
}

func (s *AdminServer) recallScopedProjectKnowledge(ctx context.Context, pctx *resolvedProjectContext, queryText string) []memory.VectorResult {
	if s.Mem == nil || s.Cognitive == nil || pctx == nil || pctx.Project == nil || strings.TrimSpace(queryText) == "" {
		return nil
	}
	scope := memory.RetrievalScope{
		TenantID:     pctx.TenantID,
		CallerRole:   pctx.CallerRole,
		ProjectID:    pctx.Project.ID,
		AllowGlobal:  false,
		AllowPrivate: pctx.AllowPrivate,
	}
	opts, err := memory.AuthorizeRetrievalOptions(scope, memory.SemanticSearchOptions{
		Limit:               5,
		TenantID:            pctx.TenantID,
		ProjectID:           pctx.Project.ID,
		AllowGlobal:         false,
		AllowLegacyUnscoped: false,
	})
	if err != nil {
		return nil
	}
	vec, err := s.Cognitive.Embed(ctx, queryText, "")
	if err != nil {
		return nil
	}
	raw, err := s.Mem.SemanticSearchWithOptions(ctx, vec, opts)
	if err != nil || len(raw) == 0 {
		return nil
	}
	arbitrated, _ := memory.ArbitrateVectorResults(raw, 5, 3)
	return arbitrated
}

func (s *AdminServer) loadPriorSessionTurnsForScope(ctx context.Context, pctx *resolvedProjectContext, sessionID string) ([]conversations.ConversationTurn, error) {
	if s.Conversations == nil || sessionID == "" {
		return nil, nil
	}
	if pctx != nil && pctx.Project != nil {
		return s.Conversations.GetProjectSessionTurns(ctx, pctx.TenantID, pctx.Project.ID, sessionID)
	}
	return s.Conversations.GetSessionTurns(ctx, sessionID)
}

func (s *AdminServer) persistChatTurnForScope(ctx context.Context, pctx *resolvedProjectContext, sessionID string, index int, role, content string, agentResult chatAgentResult) {
	if s.Conversations == nil || sessionID == "" || strings.TrimSpace(content) == "" {
		return
	}
	if pctx == nil || pctx.Project == nil {
		logSomaConversationTurn(ctx, s.Conversations, sessionID, index, role, content, agentResult)
		return
	}
	if role == "user" && s.Projects != nil {
		title := strings.TrimSpace(content)
		if len(title) > 72 {
			title = title[:72]
		}
		_, _ = s.Projects.EnsureThread(ctx, pctx.TenantID, pctx.Project.ID, pctx.CallerUser, projects.CreateThreadInput{
			Title:     title,
			SessionID: sessionID,
		})
	}
	if _, err := s.Conversations.LogProjectTurn(ctx, pctx.Project.ID, protocol.ConversationTurnData{
		SessionID:  sessionID,
		TenantID:   pctx.TenantID,
		AgentID:    "admin",
		TeamID:     "admin-core",
		TurnIndex:  index,
		Role:       role,
		Content:    content,
		ProviderID: agentResult.ProviderID,
		ModelUsed:  agentResult.ModelUsed,
	}); err != nil {
		log.Printf("[chat] project conversation turn persistence failed: %v", err)
	}
}

// GET /api/v1/projects/{id}/threads
func (s *AdminServer) HandleListProjectThreads(w http.ResponseWriter, r *http.Request) {
	_, tenantID, ok := requireProjectCaller(w, r, "viewer")
	if !ok {
		return
	}
	if s.Projects == nil {
		respondProjectError(w, projects.ErrStoreUnavailable)
		return
	}
	limit := 30
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			limit = parsed
		}
	}
	threads, err := s.Projects.ListThreads(r.Context(), tenantID, strings.TrimSpace(r.PathValue("id")), limit)
	if err != nil {
		respondProjectError(w, err)
		return
	}
	respondAPIJSON(w, http.StatusOK, protocol.NewAPISuccess(map[string]any{
		"threads": threads,
		"count":   len(threads),
	}))
}

// POST /api/v1/projects/{id}/threads
func (s *AdminServer) HandleCreateProjectThread(w http.ResponseWriter, r *http.Request) {
	identity, tenantID, ok := requireProjectCaller(w, r, "operator")
	if !ok {
		return
	}
	if s.Projects == nil {
		respondProjectError(w, projects.ErrStoreUnavailable)
		return
	}
	var input projects.CreateThreadInput
	if r.Body != nil && r.ContentLength != 0 {
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			respondAPIError(w, "Invalid JSON payload", http.StatusBadRequest)
			return
		}
	}
	createdBy := strings.TrimSpace(identity.Username)
	if createdBy == "" {
		createdBy = identity.UserID
	}
	thread, err := s.Projects.EnsureThread(r.Context(), tenantID, strings.TrimSpace(r.PathValue("id")), createdBy, input)
	if err != nil {
		if errors.Is(err, projects.ErrProjectArchived) {
			respondAPIError(w, err.Error(), http.StatusConflict)
			return
		}
		respondProjectError(w, err)
		return
	}
	respondAPIJSON(w, http.StatusCreated, protocol.NewAPISuccess(map[string]any{
		"thread": thread,
	}))
}
