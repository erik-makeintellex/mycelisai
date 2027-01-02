// Package learning implements Slice D5 Governed Learning Evaluation and
// Reusable Specialist Procedure Formation over real run outcomes.
package learning

import (
	"time"

	"github.com/mycelis/core/internal/memory"
)

// CandidateClassification categorizes a learning candidate for governed review.
type CandidateClassification string

const (
	ClassificationSpecialistProcedure CandidateClassification = "specialist_procedure"
	ClassificationFailureMitigation   CandidateClassification = "failure_mitigation"
	ClassificationVerifiedPattern     CandidateClassification = "verified_pattern"
	ClassificationOpenHypothesis      CandidateClassification = "open_hypothesis"
)

// ProcedureStatus tracks the review-gated lifecycle of a specialist procedure.
type ProcedureStatus string

const (
	ProcedureCandidate ProcedureStatus = "candidate"
	ProcedurePromoted  ProcedureStatus = "promoted"
	ProcedureRejected  ProcedureStatus = "rejected"
)

// RunOutcomeSample captures verifiable execution evidence from a mission run
// or recorded review-loop outcome for governed learning evaluation.
type RunOutcomeSample struct {
	RunID        string    `json:"run_id"`
	MissionID    string    `json:"mission_id,omitempty"`
	TeamID       string    `json:"team_id,omitempty"`
	AgentID      string    `json:"agent_id,omitempty"`
	Status       string    `json:"status"` // completed | failed | canceled | rejected | running | input_required
	StepCount    int       `json:"step_count,omitempty"`
	ToolSequence []string  `json:"tool_sequence,omitempty"`
	FailedTools  []string  `json:"failed_tools,omitempty"`
	ErrorSummary string    `json:"error_summary,omitempty"`
	CompletedAt  time.Time `json:"completed_at,omitempty"`
}

// EvaluationInput bundles organization context and observed execution outcomes.
type EvaluationInput struct {
	OrganizationID          string
	OrganizationName        string
	LoopID                  string
	LoopName                string
	LoopDescription         string
	OwnerType               string
	OwnerID                 string
	OwnerName               string
	OwnerHelpsWith          string
	DepartmentCount         int
	SpecialistCount         int
	AIEngineSummary         string
	ResponseContractSummary string
	Samples                 []RunOutcomeSample
}

// ProcedureProposal represents a promotable reusable procedure bound to a specialist role.
// Every newly formed procedure starts as ProcedureCandidate with ReviewRequired=true.
type ProcedureProposal struct {
	ID                 string          `json:"id"`
	OrganizationID     string          `json:"organization_id"`
	Name               string          `json:"name"`
	Summary            string          `json:"summary"`
	SpecialistRole     string          `json:"specialist_role"`
	TeamID             string          `json:"team_id,omitempty"`
	Preconditions      []string        `json:"preconditions,omitempty"`
	Steps              []string        `json:"steps"`
	VerificationChecks []string        `json:"verification_checks,omitempty"`
	EvidenceRunIDs     []string        `json:"evidence_run_ids"`
	Confidence         float64         `json:"confidence"`
	ReviewRequired     bool            `json:"review_required"`
	Status             ProcedureStatus `json:"status"`
	PromotedBy         string          `json:"promoted_by,omitempty"`
	PromotedAt         string          `json:"promoted_at,omitempty"`
	RejectedReason     string          `json:"rejected_reason,omitempty"`
	CreatedAt          string          `json:"created_at"`
}

// LearningCandidate conforms to the canonical Managed Exchange LearningCandidate schema
// (`organization.learning.candidates`) while carrying epistemic record_kind metadata.
type LearningCandidate struct {
	ID                   string                  `json:"id"`
	Summary              string                  `json:"summary"`
	Status               string                  `json:"status"` // candidate | attention_needed
	Classification       CandidateClassification `json:"classification"`
	ClassificationReason string                  `json:"classification_reason"`
	MemoryLayer          memory.MemoryLayer      `json:"memory_layer"`
	RecordKind           memory.RecordKind       `json:"record_kind"`
	Confidence           float64                 `json:"confidence"`
	ReviewRequired       bool                    `json:"review_required"`
	Tags                 []string                `json:"tags"`
	ContinuityKey        string                  `json:"continuity_key"`
	PromotionTarget      string                  `json:"promotion_target,omitempty"`
	EvidenceRefs         []string                `json:"evidence_refs,omitempty"`
	SourceRole           string                  `json:"source_role,omitempty"`
	TargetRole           string                  `json:"target_role,omitempty"`
	Procedure            *ProcedureProposal      `json:"procedure,omitempty"`
	CreatedAt            string                  `json:"created_at"`
}

// EvaluationReport is the structured output of evaluating real execution outcomes.
type EvaluationReport struct {
	OrganizationID string              `json:"organization_id"`
	EvaluatedRuns  int                 `json:"evaluated_runs"`
	SucceededRuns  int                 `json:"succeeded_runs"`
	FailedRuns     int                 `json:"failed_runs"`
	SuccessRate    float64             `json:"success_rate"`
	Status         string              `json:"status"` // healthy | attention_needed
	FlaggedItems   int                 `json:"flagged_items"`
	Findings       []string            `json:"findings"`
	Suggestions    []string            `json:"suggestions"`
	Candidates     []LearningCandidate `json:"candidates,omitempty"`
	Procedures     []ProcedureProposal `json:"procedures,omitempty"`
}
