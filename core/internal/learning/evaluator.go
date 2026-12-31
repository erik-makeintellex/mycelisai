package learning

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/mycelis/core/internal/memory"
)

// Evaluator turns real mission run outcomes into classified LearningCandidate
// records and review-gated specialist ProcedureProposals.
type Evaluator struct {
	now func() time.Time
}

// NewEvaluator constructs a deterministic learning evaluator.
func NewEvaluator() *Evaluator {
	return &Evaluator{now: func() time.Time { return time.Now().UTC() }}
}

// Evaluate inspects observed RunOutcomeSamples and produces evidence-backed
// findings, classified LearningCandidates, and candidate ProcedureProposals.
func (e *Evaluator) Evaluate(in EvaluationInput) EvaluationReport {
	nowRFC3339 := e.now().UTC().Format(time.RFC3339)
	loopName := strings.TrimSpace(in.LoopName)
	if loopName == "" {
		loopName = "Learning synthesis"
	}
	orgName := strings.TrimSpace(in.OrganizationName)
	if orgName == "" {
		orgName = in.OrganizationID
	}
	targetRole := strings.TrimSpace(in.OwnerName)
	if targetRole == "" {
		targetRole = "specialist"
	}

	report := EvaluationReport{
		OrganizationID: in.OrganizationID,
		EvaluatedRuns:  len(in.Samples),
		Status:         "healthy",
		Findings:       []string{},
		Suggestions: []string{
			"Keep learning pattern candidates review-gated until an operator approves promotion.",
		},
	}

	succeeded := make([]RunOutcomeSample, 0, len(in.Samples))
	failed := make([]RunOutcomeSample, 0, len(in.Samples))
	for _, s := range in.Samples {
		switch strings.ToLower(strings.TrimSpace(s.Status)) {
		case "completed", "succeeded":
			succeeded = append(succeeded, s)
		case "failed", "rejected":
			failed = append(failed, s)
		}
	}
	report.SucceededRuns = len(succeeded)
	report.FailedRuns = len(failed)
	if report.EvaluatedRuns > 0 {
		report.SuccessRate = float64(report.SucceededRuns) / float64(report.EvaluatedRuns)
	}

	report.Findings = append(report.Findings,
		fmt.Sprintf("%s evaluated %d observed run(s) for %s (%d succeeded, %d failed) across %d Department(s) and %d Specialist(s).",
			loopName, report.EvaluatedRuns, orgName, report.SucceededRuns, report.FailedRuns, in.DepartmentCount, in.SpecialistCount),
		fmt.Sprintf("%s is the active learning owner for this candidate synthesis.", targetRole),
	)
	if desc := strings.TrimSpace(in.LoopDescription); desc != "" {
		report.Findings = append(report.Findings, fmt.Sprintf("Learning focus: %s", desc))
	}

	if in.DepartmentCount == 0 || in.SpecialistCount == 0 {
		report.Status = "attention_needed"
		report.FlaggedItems++
		report.Findings = append(report.Findings, "Recurring execution signal is sparse because Departments or Specialists are not fully staffed yet.")
		report.Suggestions = append(report.Suggestions, "Establish at least one staffed Department lane before promoting reusable procedures.")
	} else if summary := strings.TrimSpace(in.AIEngineSummary); summary != "" {
		report.Findings = append(report.Findings, fmt.Sprintf("Candidate patterns align with the %s AI Engine posture and %s Response Style.", summary, strings.TrimSpace(in.ResponseContractSummary)))
	}

	// 1. Identify repeatable successful tool sequences -> specialist ProcedureProposals.
	seqRuns := make(map[string][]string)
	seqSteps := make(map[string][]string)
	for _, s := range succeeded {
		steps := cleanToolSequence(s.ToolSequence)
		if len(steps) == 0 {
			continue
		}
		key := strings.Join(steps, " -> ")
		seqRuns[key] = append(seqRuns[key], s.RunID)
		seqSteps[key] = steps
	}

	seqKeys := make([]string, 0, len(seqRuns))
	for k := range seqRuns {
		seqKeys = append(seqKeys, k)
	}
	sort.Strings(seqKeys)

	for _, key := range seqKeys {
		runIDs := seqRuns[key]
		steps := seqSteps[key]
		conf := 0.55
		class := ClassificationOpenHypothesis
		if len(runIDs) >= 2 {
			conf = 0.78
			if len(runIDs) >= 3 {
				conf = 0.88
			}
			class = ClassificationSpecialistProcedure
		}

		proc := ProcedureProposal{
			ID:             uuid.NewString(),
			OrganizationID: in.OrganizationID,
			Name:           fmt.Sprintf("%s procedure: %s", targetRole, key),
			Summary:        fmt.Sprintf("Observed %d successful run(s) completing via %s.", len(runIDs), key),
			SpecialistRole: targetRole,
			TeamID:         in.OwnerID,
			Preconditions:  []string{"Operator intent verified", "Required tool capabilities allowed by policy"},
			Steps:          steps,
			VerificationChecks: []string{
				"Confirm output proof envelope before marking complete",
				"Confirm CE-1 approval for any mutating tool step",
			},
			EvidenceRunIDs: runIDs,
			Confidence:     conf,
			ReviewRequired: true,
			Status:         ProcedureCandidate,
			CreatedAt:      nowRFC3339,
		}
		report.Procedures = append(report.Procedures, proc)
		report.Candidates = append(report.Candidates, LearningCandidate{
			ID:                   uuid.NewString(),
			Summary:              proc.Summary,
			Status:               "candidate",
			Classification:       class,
			ClassificationReason: fmt.Sprintf("Derived from %d completed run outcome(s) with matching tool chain.", len(runIDs)),
			MemoryLayer:          memory.LayerReflectionMemory,
			RecordKind:           memory.RecordKindHypothesis,
			Confidence:           conf,
			ReviewRequired:       true,
			Tags:                 []string{"learning", "procedure_candidate", strings.ToLower(strings.ReplaceAll(targetRole, " ", "_"))},
			ContinuityKey:        fmt.Sprintf("org:%s:loop:%s", in.OrganizationID, in.LoopID),
			PromotionTarget:      string(memory.LayerProjectMemory),
			EvidenceRefs:         runIDs,
			SourceRole:           "learning_evaluator",
			TargetRole:           targetRole,
			Procedure:            &proc,
			CreatedAt:            nowRFC3339,
		})
		report.Findings = append(report.Findings, fmt.Sprintf("Candidate specialist procedure for %s: %s (%d supporting run(s)).", targetRole, key, len(runIDs)))
		report.Suggestions = append(report.Suggestions, fmt.Sprintf("Candidate promotion: review and promote '%s' for %s via /learning-procedures.", proc.Name, targetRole))
	}

	// 2. Identify recurring failures -> failure_mitigation LearningCandidates.
	failedToolRuns := make(map[string][]string)
	for _, s := range failed {
		if len(s.FailedTools) == 0 {
			failedToolRuns["execution_error"] = append(failedToolRuns["execution_error"], s.RunID)
			continue
		}
		for _, tool := range s.FailedTools {
			tName := strings.TrimSpace(tool)
			if tName == "" {
				tName = "execution_error"
			}
			failedToolRuns[tName] = append(failedToolRuns[tName], s.RunID)
		}
	}
	failKeys := make([]string, 0, len(failedToolRuns))
	for k := range failedToolRuns {
		failKeys = append(failKeys, k)
	}
	sort.Strings(failKeys)

	for _, toolName := range failKeys {
		runIDs := failedToolRuns[toolName]
		report.Status = "attention_needed"
		report.FlaggedItems++
		summary := fmt.Sprintf("Observed %d failed run(s) involving %s; add preflight guard before retrying.", len(runIDs), toolName)
		report.Candidates = append(report.Candidates, LearningCandidate{
			ID:                   uuid.NewString(),
			Summary:              summary,
			Status:               "attention_needed",
			Classification:       ClassificationFailureMitigation,
			ClassificationReason: fmt.Sprintf("Observed across %d failed run(s).", len(runIDs)),
			MemoryLayer:          memory.LayerReflectionMemory,
			RecordKind:           memory.RecordKindObservation,
			Confidence:           0.80,
			ReviewRequired:       true,
			Tags:                 []string{"learning", "failure_mitigation", toolName},
			ContinuityKey:        fmt.Sprintf("org:%s:loop:%s:fail:%s", in.OrganizationID, in.LoopID, toolName),
			PromotionTarget:      string(memory.LayerProjectMemory),
			EvidenceRefs:         runIDs,
			SourceRole:           "learning_evaluator",
			TargetRole:           targetRole,
			CreatedAt:            nowRFC3339,
		})
		report.Findings = append(report.Findings, summary)
		report.Suggestions = append(report.Suggestions, fmt.Sprintf("Inspect failing tool %q across runs [%s] before widening automation.", toolName, strings.Join(runIDs, ", ")))
	}

	// 3. Preserve clear bounded guidance when zero run outcomes exist yet.
	if report.EvaluatedRuns == 0 {
		report.Findings = append(report.Findings, fmt.Sprintf("No completed runs recorded yet for %s; awaiting real execution outcomes before forming specialist procedures.", targetRole))
		report.Suggestions = append(report.Suggestions, fmt.Sprintf("Candidate promotion: capture repeatable %s procedures once observed across completed runs.", targetRole))
	}

	return report
}

// ToExchangePayload converts a LearningCandidate into a Managed Exchange payload
// satisfying the canonical LearningCandidate schema on organization.learning.candidates.
func ToExchangePayload(c LearningCandidate) map[string]any {
	payload := map[string]any{
		"summary":               c.Summary,
		"status":                c.Status,
		"classification":        string(c.Classification),
		"classification_reason": c.ClassificationReason,
		"memory_layer":          string(c.MemoryLayer),
		"record_kind":           string(c.RecordKind),
		"confidence":            c.Confidence,
		"review_required":       c.ReviewRequired,
		"tags":                  c.Tags,
		"continuity_key":        c.ContinuityKey,
		"created_at":            c.CreatedAt,
	}
	if c.PromotionTarget != "" {
		payload["promotion_target"] = c.PromotionTarget
	}
	if len(c.EvidenceRefs) > 0 {
		payload["evidence_refs"] = c.EvidenceRefs
	}
	if c.SourceRole != "" {
		payload["source_role"] = c.SourceRole
	}
	if c.TargetRole != "" {
		payload["target_role"] = c.TargetRole
	}
	return payload
}

func cleanToolSequence(raw []string) []string {
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		trimmed := strings.TrimSpace(item)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
