package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/mycelis/core/internal/memory"
	"github.com/mycelis/core/internal/projects"
	"github.com/mycelis/core/pkg/protocol"
)

// GET /api/v1/projects/{id}/channels
func (s *AdminServer) HandleListProjectChannels(w http.ResponseWriter, r *http.Request) {
	_, tenantID, ok := requireProjectCaller(w, r, "viewer")
	if !ok {
		return
	}
	if s.Projects == nil {
		respondProjectError(w, projects.ErrStoreUnavailable)
		return
	}
	includeRevoked := strings.EqualFold(strings.TrimSpace(r.URL.Query().Get("include_revoked")), "true")
	subs, err := s.Projects.ListChannelSubscriptions(r.Context(), tenantID, strings.TrimSpace(r.PathValue("id")), includeRevoked)
	if err != nil {
		respondProjectError(w, err)
		return
	}
	respondAPIJSON(w, http.StatusOK, protocol.NewAPISuccess(map[string]any{
		"subscriptions": subs,
		"count":         len(subs),
	}))
}

// POST /api/v1/projects/{id}/channels
func (s *AdminServer) HandleSubscribeProjectChannel(w http.ResponseWriter, r *http.Request) {
	identity, tenantID, ok := requireProjectCaller(w, r, "operator")
	if !ok {
		return
	}
	if s.Projects == nil {
		respondProjectError(w, projects.ErrStoreUnavailable)
		return
	}
	var input projects.SubscribeChannelInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respondAPIError(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}
	actor := strings.TrimSpace(identity.Username)
	if actor == "" {
		actor = identity.UserID
	}
	sub, err := s.Projects.SubscribeChannel(r.Context(), tenantID, strings.TrimSpace(r.PathValue("id")), input.ChannelID, actor)
	if err != nil {
		respondProjectError(w, err)
		return
	}
	respondAPIJSON(w, http.StatusCreated, protocol.NewAPISuccess(map[string]any{
		"subscription": sub,
	}))
}

// DELETE /api/v1/projects/{id}/channels/{channelId}
func (s *AdminServer) HandleRevokeProjectChannel(w http.ResponseWriter, r *http.Request) {
	identity, tenantID, ok := requireProjectCaller(w, r, "operator")
	if !ok {
		return
	}
	if s.Projects == nil {
		respondProjectError(w, projects.ErrStoreUnavailable)
		return
	}
	actor := strings.TrimSpace(identity.Username)
	if actor == "" {
		actor = identity.UserID
	}
	revoked, err := s.Projects.RevokeChannelSubscription(
		r.Context(),
		tenantID,
		strings.TrimSpace(r.PathValue("id")),
		strings.TrimSpace(r.PathValue("channelId")),
		actor,
	)
	if err != nil {
		respondProjectError(w, err)
		return
	}
	respondAPIJSON(w, http.StatusOK, protocol.NewAPISuccess(map[string]any{
		"subscription": revoked,
	}))
}

// recallSubscribedSharedChannelKnowledge derives AllowedChannelIDs strictly
// server-side from active project_channel_subscriptions and queries referenced
// Managed Exchange vectors without duplicating records or weakening original
// visibility/sensitivity boundaries.
func (s *AdminServer) recallSubscribedSharedChannelKnowledge(ctx context.Context, pctx *resolvedProjectContext, queryText string) []memory.VectorResult {
	if s.Projects == nil || s.Mem == nil || s.Cognitive == nil || pctx == nil || pctx.Project == nil || strings.TrimSpace(queryText) == "" {
		return nil
	}
	allowedChannelIDs, err := s.Projects.ActiveChannelIDs(ctx, pctx.TenantID, pctx.Project.ID)
	if err != nil || len(allowedChannelIDs) == 0 {
		return nil
	}

	scope := memory.RetrievalScope{
		TenantID:          pctx.TenantID,
		CallerRole:        pctx.CallerRole,
		AllowedChannelIDs: allowedChannelIDs,
		AllowGlobal:       false,
		AllowPrivate:      pctx.AllowPrivate,
	}
	opts, err := memory.AuthorizeRetrievalOptions(scope, memory.SemanticSearchOptions{
		Limit:               5,
		TenantID:            pctx.TenantID,
		AllowedChannelIDs:   allowedChannelIDs,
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

	allowedSet := make(map[string]struct{}, len(allowedChannelIDs))
	for _, id := range allowedChannelIDs {
		allowedSet[id] = struct{}{}
	}
	verified := make([]memory.VectorResult, 0, len(raw))
	for _, item := range raw {
		chID := strings.TrimSpace(fmt.Sprintf("%v", item.Metadata["channel_id"]))
		if _, ok := allowedSet[chID]; !ok {
			continue
		}
		if !pctx.AllowPrivate {
			vis := strings.ToLower(strings.TrimSpace(fmt.Sprintf("%v", item.Metadata["visibility"])))
			sens := strings.ToLower(strings.TrimSpace(fmt.Sprintf("%v", item.Metadata["sensitivity_class"])))
			if vis == "private" || sens == "restricted" {
				continue
			}
		}
		verified = append(verified, item)
	}
	if len(verified) == 0 {
		return nil
	}
	arbitrated, _ := memory.ArbitrateVectorResults(verified, 5, 3)
	return arbitrated
}

func formatSubscribedSharedChannelSection(items []memory.VectorResult) string {
	if len(items) == 0 {
		return ""
	}
	lines := make([]string, 0, len(items)+1)
	lines = append(lines, "[SHARED CHANNEL KNOWLEDGE — EXPLICITLY SUBSCRIBED CHANNELS]")
	for _, item := range items {
		snippet := strings.Join(strings.Fields(strings.TrimSpace(item.Content)), " ")
		if len(snippet) > 260 {
			snippet = snippet[:260] + "..."
		}
		if snippet == "" {
			continue
		}
		channelLabel := strings.TrimSpace(fmt.Sprintf("%v", item.Metadata["channel_name"]))
		if channelLabel == "" || channelLabel == "<nil>" {
			channelLabel = strings.TrimSpace(fmt.Sprintf("%v", item.Metadata["channel_id"]))
		}
		vis := strings.TrimSpace(fmt.Sprintf("%v", item.Metadata["visibility"]))
		if vis == "" || vis == "<nil>" {
			vis = "shared"
		}
		lines = append(lines, fmt.Sprintf("- [vector:%s | channel:%s | visibility:%s] %s", item.ID, channelLabel, vis, snippet))
	}
	if len(lines) <= 1 {
		return ""
	}
	return strings.Join(lines, "\n")
}
