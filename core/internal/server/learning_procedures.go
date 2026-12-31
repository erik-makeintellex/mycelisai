package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/mycelis/core/internal/exchange"
	"github.com/mycelis/core/internal/learning"
	"github.com/mycelis/core/internal/memory"
	"github.com/mycelis/core/pkg/protocol"
)

func (s *AdminServer) procedureStore() *learning.ProcedureStore {
	if s.LearningProcedures == nil {
		s.LearningProcedures = learning.NewProcedureStore()
	}
	return s.LearningProcedures
}

func (s *AdminServer) collectRunOutcomeSamples(ctx context.Context, orgID string) []learning.RunOutcomeSample {
	var samples []learning.RunOutcomeSample
	if s.Runs != nil {
		if recent, err := s.Runs.ListRecentRuns(ctx, "default", 25); err == nil {
			for _, r := range recent {
				sample := learning.RunOutcomeSample{
					RunID:     r.ID,
					MissionID: r.MissionID,
					Status:    r.Status,
				}
				if r.CompletedAt != nil {
					sample.CompletedAt = *r.CompletedAt
				}
				samples = append(samples, sample)
			}
		}
	}
	// Supplement with prior review/learning loop outcomes for this organization when run DB has no rows.
	if len(samples) == 0 {
		for _, prev := range s.loopResultStore().List(orgID) {
			status := "completed"
			var failedTools []string
			if prev.ActivityStatus == LoopActivityStatusFailed {
				status = "failed"
				failedTools = []string{prev.LoopID}
			}
			samples = append(samples, learning.RunOutcomeSample{
				RunID:       prev.ID,
				TeamID:      prev.Owner.ID,
				Status:      status,
				FailedTools: failedTools,
			})
		}
	}
	return samples
}

func (s *AdminServer) evaluateLearningLoop(home OrganizationHomePayload, profile LoopProfile, owner LoopOwnerResolution) ReviewLoopStructuredOutput {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	report := learning.NewEvaluator().Evaluate(learning.EvaluationInput{
		OrganizationID:          home.ID,
		OrganizationName:        safeOrganizationName(home.Name),
		LoopID:                  profile.ID,
		LoopName:                profile.Name,
		LoopDescription:         profile.Description,
		OwnerType:               string(owner.Type),
		OwnerID:                 owner.ID,
		OwnerName:               owner.Name,
		OwnerHelpsWith:          owner.HelpsWith,
		DepartmentCount:         home.DepartmentCount,
		SpecialistCount:         home.SpecialistCount,
		AIEngineSummary:         home.AIEngineSettingsSummary,
		ResponseContractSummary: home.ResponseContractSummary,
		Samples:                 s.collectRunOutcomeSamples(ctx, home.ID),
	})

	store := s.procedureStore()
	for _, proc := range report.Procedures {
		store.RecordCandidate(home.ID, proc)
	}
	if s.Exchange != nil {
		for _, cand := range report.Candidates {
			_, _ = s.Exchange.Publish(ctx, exchange.PublishInput{
				ChannelName:      "organization.learning.candidates",
				SchemaID:         "LearningCandidate",
				Payload:          learning.ToExchangePayload(cand),
				CreatedBy:        "automation",
				Visibility:       "advanced",
				SensitivityClass: "team_scoped",
				SourceRole:       "automation",
				TargetRole:       cand.TargetRole,
				CapabilityID:     "learning",
				TrustClass:       "bounded_external",
				ReviewRequired:   true,
				Summary:          cand.Summary,
			})
		}
	}

	return ReviewLoopStructuredOutput{
		Status:       report.Status,
		FlaggedItems: report.FlaggedItems,
		Findings:     report.Findings,
		Suggestions:  report.Suggestions,
	}
}

func (s *AdminServer) handleListLearningProcedures(w http.ResponseWriter, r *http.Request) {
	orgID := strings.TrimSpace(r.PathValue("id"))
	if _, ok := s.organizationStore().Get(orgID); !ok {
		respondAPIError(w, "organization not found", http.StatusNotFound)
		return
	}
	roleFilter := strings.TrimSpace(r.URL.Query().Get("role"))
	items := s.procedureStore().List(orgID, roleFilter)
	respondAPIJSON(w, http.StatusOK, protocol.NewAPISuccess(items))
}

func (s *AdminServer) handlePromoteLearningProcedure(w http.ResponseWriter, r *http.Request) {
	if IdentityFromContext(r.Context()) != nil {
		if _, ok := RequireMinimumRole(w, r, "admin", "learning:promote"); !ok {
			return
		}
	}
	orgID := strings.TrimSpace(r.PathValue("id"))
	procID := strings.TrimSpace(r.PathValue("procedureId"))
	if _, ok := s.organizationStore().Get(orgID); !ok {
		respondAPIError(w, "organization not found", http.StatusNotFound)
		return
	}

	actor := "admin"
	if id := IdentityFromContext(r.Context()); id != nil && strings.TrimSpace(id.Username) != "" {
		actor = id.Username
	}
	promoted, err := s.procedureStore().Promote(orgID, procID, actor)
	if err != nil {
		switch {
		case errors.Is(err, learning.ErrProcedureNotFound):
			respondAPIError(w, err.Error(), http.StatusNotFound)
		case errors.Is(err, learning.ErrProcedureRejected):
			respondAPIError(w, err.Error(), http.StatusConflict)
		default:
			respondAPIError(w, err.Error(), http.StatusBadRequest)
		}
		return
	}

	// Best-effort durable persistence into PROJECT_MEMORY as a verified operational decision.
	if s.Mem != nil && s.Cognitive != nil {
		content := promoted.Name + ": " + promoted.Summary + " Steps: " + strings.Join(promoted.Steps, " -> ")
		if vec, embErr := s.Cognitive.Embed(r.Context(), content, ""); embErr == nil && len(vec) > 0 {
			_ = s.Mem.StoreVector(r.Context(), content, vec, map[string]any{
				"memory_layer":        string(memory.LayerProjectMemory),
				"record_kind":         string(memory.RecordKindDecision),
				"verification_status": string(memory.VerificationVerified),
				"trust_class":         "trusted_internal",
				"specialist_role":     promoted.SpecialistRole,
				"organization_id":     orgID,
				"procedure_id":        promoted.ID,
				"promoted_by":         promoted.PromotedBy,
			})
		}
	}

	respondAPIJSON(w, http.StatusOK, protocol.NewAPISuccess(promoted))
}

func (s *AdminServer) handleRejectLearningProcedure(w http.ResponseWriter, r *http.Request) {
	if IdentityFromContext(r.Context()) != nil {
		if _, ok := RequireMinimumRole(w, r, "admin", "learning:reject"); !ok {
			return
		}
	}
	orgID := strings.TrimSpace(r.PathValue("id"))
	procID := strings.TrimSpace(r.PathValue("procedureId"))
	if _, ok := s.organizationStore().Get(orgID); !ok {
		respondAPIError(w, "organization not found", http.StatusNotFound)
		return
	}
	var req struct {
		Reason string `json:"reason"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)

	rejected, err := s.procedureStore().Reject(orgID, procID, req.Reason)
	if err != nil {
		if errors.Is(err, learning.ErrProcedureNotFound) {
			respondAPIError(w, err.Error(), http.StatusNotFound)
			return
		}
		respondAPIError(w, err.Error(), http.StatusBadRequest)
		return
	}
	respondAPIJSON(w, http.StatusOK, protocol.NewAPISuccess(rejected))
}
