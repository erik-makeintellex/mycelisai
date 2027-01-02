package learning

import (
	"testing"

	"github.com/mycelis/core/internal/memory"
)

func TestEvaluator_FormsClassifiedProceduresAndFailureMitigationsFromRealRuns(t *testing.T) {
	ev := NewEvaluator()
	report := ev.Evaluate(EvaluationInput{
		OrganizationID:   "org-1",
		OrganizationName: "Northstar Labs",
		LoopID:           "eng-learning",
		LoopName:         "Engineering lesson synthesis",
		OwnerType:        "agent_type",
		OwnerID:          "coder",
		OwnerName:        "Coder",
		DepartmentCount:  2,
		SpecialistCount:  4,
		Samples: []RunOutcomeSample{
			{RunID: "run-1", Status: "completed", ToolSequence: []string{"read_file", "local_command", "write_file"}},
			{RunID: "run-2", Status: "completed", ToolSequence: []string{"read_file", "local_command", "write_file"}},
			{RunID: "run-3", Status: "failed", FailedTools: []string{"mcp_fetch"}},
		},
	})

	if report.EvaluatedRuns != 3 || report.SucceededRuns != 2 || report.FailedRuns != 1 {
		t.Fatalf("unexpected run counts: %+v", report)
	}
	if report.Status != "attention_needed" || report.FlaggedItems != 1 {
		t.Fatalf("expected failure mitigation to flag attention_needed, got status=%q flagged=%d", report.Status, report.FlaggedItems)
	}
	if len(report.Procedures) != 1 {
		t.Fatalf("expected 1 specialist procedure proposal, got %d", len(report.Procedures))
	}
	proc := report.Procedures[0]
	if proc.Status != ProcedureCandidate || !proc.ReviewRequired {
		t.Fatalf("procedure must remain review-gated candidate: %+v", proc)
	}
	if proc.SpecialistRole != "Coder" || len(proc.EvidenceRunIDs) != 2 {
		t.Fatalf("unexpected procedure metadata: %+v", proc)
	}
	if len(report.Candidates) != 2 {
		t.Fatalf("expected 2 classified LearningCandidates (procedure + failure mitigation), got %d", len(report.Candidates))
	}

	var sawProc, sawMit bool
	for _, cand := range report.Candidates {
		if !cand.ReviewRequired {
			t.Fatalf("candidate %+v must require review", cand)
		}
		if cand.MemoryLayer != memory.LayerReflectionMemory {
			t.Fatalf("candidate must target REFLECTION_MEMORY first, got %s", cand.MemoryLayer)
		}
		payload := ToExchangePayload(cand)
		for _, reqField := range []string{"summary", "status", "classification", "memory_layer", "confidence", "review_required", "tags", "continuity_key", "created_at"} {
			if _, ok := payload[reqField]; !ok {
				t.Fatalf("exchange payload missing required LearningCandidate field %q", reqField)
			}
		}
		if cand.Classification == ClassificationSpecialistProcedure && cand.RecordKind == memory.RecordKindHypothesis {
			sawProc = true
		}
		if cand.Classification == ClassificationFailureMitigation && cand.RecordKind == memory.RecordKindObservation {
			sawMit = true
		}
	}
	if !sawProc || !sawMit {
		t.Fatalf("expected both specialist_procedure (hypothesis) and failure_mitigation (observation), got %+v", report.Candidates)
	}
}

func TestProcedureStore_EnforcesReviewGatedPromotionAndRejection(t *testing.T) {
	store := NewProcedureStore()
	cand := store.RecordCandidate("org-1", ProcedureProposal{
		ID:             "proc-1",
		Name:           "Coder procedure: read -> test -> write",
		Summary:        "Observed across 2 runs",
		SpecialistRole: "Coder",
		Steps:          []string{"read_file", "local_command", "write_file"},
		EvidenceRunIDs: []string{"run-1", "run-2"},
		Confidence:     0.8,
	})
	if cand.Status != ProcedureCandidate || !cand.ReviewRequired {
		t.Fatalf("expected candidate status with review_required, got %+v", cand)
	}

	// Empty actor must fail closed.
	if _, err := store.Promote("org-1", "proc-1", ""); err == nil {
		t.Fatal("expected promotion without actor to fail closed")
	}

	promoted, err := store.Promote("org-1", "proc-1", "admin")
	if err != nil {
		t.Fatalf("Promote failed: %v", err)
	}
	if promoted.Status != ProcedurePromoted || promoted.PromotedBy != "admin" {
		t.Fatalf("unexpected promoted procedure: %+v", promoted)
	}

	// Rejected procedure cannot be promoted or silently re-activated.
	store.RecordCandidate("org-1", ProcedureProposal{
		ID: "proc-2", Name: "Risky shortcut", SpecialistRole: "Planner", Steps: []string{"skip_review"},
	})
	if _, err := store.Reject("org-1", "proc-2", "violates CE-1"); err != nil {
		t.Fatalf("Reject failed: %v", err)
	}
	if _, err := store.Promote("org-1", "proc-2", "admin"); err != ErrProcedureRejected {
		t.Fatalf("expected ErrProcedureRejected, got %v", err)
	}
	stillRejected := store.RecordCandidate("org-1", ProcedureProposal{
		ID: "proc-2-dup", Name: "Risky shortcut", SpecialistRole: "Planner", Steps: []string{"skip_review"},
	})
	if stillRejected.Status != ProcedureRejected {
		t.Fatalf("rejected procedure must not be silently re-activated, got %+v", stillRejected)
	}
}
