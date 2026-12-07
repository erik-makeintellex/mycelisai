package server

import (
	"slices"
	"testing"

	"github.com/mycelis/core/pkg/protocol"
)

func TestBuildApprovalPolicy_DeterministicRoleAndRiskSteps(t *testing.T) {
	t.Run("low risk auto allowed uses operator_review only", func(t *testing.T) {
		profile := userGovernanceProfile{
			Role:                 "owner",
			CostSensitivity:      "low",
			ReviewStrictness:     "light",
			AutomationTolerance:  "aggressive",
			EscalationPreference: "notify",
		}
		policy := buildApprovalPolicy(profile, []protocol.PlannedToolCall{{Name: "generate_blueprint"}}, nil)
		if policy == nil {
			t.Fatal("expected approval policy")
		}
		wantSteps := []string{"operator_review"}
		if !slices.Equal(policy.ApprovalSteps, wantSteps) {
			t.Fatalf("ApprovalSteps = %v, want %v", policy.ApprovalSteps, wantSteps)
		}
		if slices.Contains(policy.ApprovalSteps, "future_role_gate") {
			t.Fatalf("unexpected placeholder future_role_gate in %v", policy.ApprovalSteps)
		}
	})

	t.Run("medium risk for operator uses team_lead_approval", func(t *testing.T) {
		profile := userGovernanceProfile{
			Role:                 "operator",
			CostSensitivity:      "balanced",
			ReviewStrictness:     "standard",
			AutomationTolerance:  "balanced",
			EscalationPreference: "ask",
		}
		policy := buildApprovalPolicy(profile, []protocol.PlannedToolCall{{Name: "write_file", Arguments: map[string]any{"path": "notes.md", "content": "ok"}}}, nil)
		if policy == nil {
			t.Fatal("expected approval policy")
		}
		if policy.RequiredApproverRole != "operator" {
			t.Fatalf("RequiredApproverRole = %q, want operator", policy.RequiredApproverRole)
		}
		wantSteps := []string{"operator_review", "team_lead_approval"}
		if !slices.Equal(policy.ApprovalSteps, wantSteps) {
			t.Fatalf("ApprovalSteps = %v, want %v", policy.ApprovalSteps, wantSteps)
		}
	})

	t.Run("high risk escalates operator and viewer to admin_approval", func(t *testing.T) {
		for _, callerRole := range []string{"operator", "viewer"} {
			profile := userGovernanceProfile{
				Role:                 callerRole,
				CostSensitivity:      "balanced",
				ReviewStrictness:     "standard",
				AutomationTolerance:  "balanced",
				EscalationPreference: "ask",
			}
			policy := buildApprovalPolicy(profile, []protocol.PlannedToolCall{{Name: "publish_signal", Arguments: map[string]any{"subject": "swarm.global.broadcast"}}}, nil)
			if policy == nil {
				t.Fatalf("role %s: expected approval policy", callerRole)
			}
			if !policy.ApprovalRequired {
				t.Fatalf("role %s: expected ApprovalRequired=true", callerRole)
			}
			if policy.RequiredApproverRole != "admin" {
				t.Fatalf("role %s: RequiredApproverRole = %q, want admin", callerRole, policy.RequiredApproverRole)
			}
			wantSteps := []string{"operator_review", "admin_approval"}
			if !slices.Equal(policy.ApprovalSteps, wantSteps) {
				t.Fatalf("role %s: ApprovalSteps = %v, want %v", callerRole, policy.ApprovalSteps, wantSteps)
			}
		}
	})

	t.Run("high risk for owner includes owner_approval", func(t *testing.T) {
		profile := userGovernanceProfile{
			Role:                 "owner",
			CostSensitivity:      "balanced",
			ReviewStrictness:     "standard",
			AutomationTolerance:  "balanced",
			EscalationPreference: "ask",
		}
		policy := buildApprovalPolicy(profile, []protocol.PlannedToolCall{{Name: "publish_signal", Arguments: map[string]any{"subject": "swarm.global.broadcast"}}}, nil)
		if policy == nil {
			t.Fatal("expected approval policy")
		}
		if policy.RequiredApproverRole != "owner" {
			t.Fatalf("RequiredApproverRole = %q, want owner", policy.RequiredApproverRole)
		}
		wantSteps := []string{"operator_review", "admin_approval", "owner_approval"}
		if !slices.Equal(policy.ApprovalSteps, wantSteps) {
			t.Fatalf("ApprovalSteps = %v, want %v", policy.ApprovalSteps, wantSteps)
		}
	})
}
