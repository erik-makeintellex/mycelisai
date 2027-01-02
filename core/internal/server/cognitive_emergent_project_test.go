package server

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/mycelis/core/internal/projects"
	"github.com/mycelis/core/internal/runs"
	"github.com/mycelis/core/pkg/protocol"
)

func TestSliceP4_ProjectFormationIntentAndExploratoryBoundary(t *testing.T) {
	// Exploratory prompts stay in State 2 Collaborative Understanding (zero false proposals).
	for _, prompt := range []string{
		"Help me think through how to structure our upcoming projects",
		"Let's explore options and compare tradeoffs before committing",
	} {
		if hasProjectFormationIntent(prompt) {
			t.Fatalf("exploratory prompt %q should NOT trigger project formation", prompt)
		}
		if tools := inferMutationToolsFromText(prompt); len(tools) != 0 {
			t.Fatalf("exploratory prompt %q triggered mutation tools %v", prompt, tools)
		}
	}

	// File-generation prompts referencing "project files" must NOT be misclassified as create_project.
	if hasProjectFormationIntent("Create project files in workspace/demo/app.ts") {
		t.Fatalf("file creation prompt should not trigger create_project")
	}

	// Explicit intent-driven project formation prompts trigger deterministic create_project CE-1 proposals.
	for _, tc := range []struct {
		prompt   string
		wantName string
	}{
		{"Create a durable project called Stellar Perception for RF observation tracking", "Stellar Perception"},
		{"Turn this into a project named \"Home Intelligence\"", "Home Intelligence"},
		{"Start a new project for sovereign kernel verification", "Sovereign Kernel Verification"},
	} {
		tools := inferMutationToolsFromText(tc.prompt)
		if len(tools) != 1 || tools[0] != "create_project" {
			t.Fatalf("inferMutationToolsFromText(%q) = %v, want [create_project]", tc.prompt, tools)
		}
		call, ok := inferCreateProjectPlanCallFromRequest(tc.prompt, "")
		if !ok || call.Name != "create_project" {
			t.Fatalf("expected create_project plan call for %q, got %+v (ok=%v)", tc.prompt, call, ok)
		}
		if gotName := firstNonEmptyString(call.Arguments["name"]); gotName != tc.wantName {
			t.Fatalf("project name for %q = %q, want %q", tc.prompt, gotName, tc.wantName)
		}
		display := buildProposalDisplayContract([]protocol.PlannedToolCall{call}, tc.prompt, tools)
		if !strings.Contains(display.OperatorSummary, tc.wantName) {
			t.Fatalf("expected %q in proposal OperatorSummary, got %q", tc.wantName, display.OperatorSummary)
		}
	}
}

func TestSliceP4_ExecuteCreateProjectPlannedCall_EnforcesTenantRLS(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	s := newTestServer()
	s.Projects = projects.NewStore(db)
	now := time.Now().UTC()
	projID := "12345678-1234-1234-1234-1234567890ab"

	mock.ExpectBegin()
	mock.ExpectExec("SELECT set_config\\('app\\.current_tenant', \\$1, true\\)").
		WithArgs("tenant-a").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("INSERT INTO projects").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "tenant_id", "organization_id", "name", "purpose", "instructions", "status", "created_by", "created_at", "updated_at",
		}).AddRow(projID, "tenant-a", "", "Stellar Perception", "RF observation continuity", "", "active", "erik", now, now))
	mock.ExpectCommit()

	ctx := runs.WithTenantID(context.Background(), "tenant-a")
	outcome, err := s.executePlannedToolCallsOutcome(ctx, nil, &protocol.ScopeValidation{
		Tools: []string{"create_project"},
		PlannedToolCalls: []protocol.PlannedToolCall{{
			Name: "create_project",
			Arguments: map[string]any{
				"name":    "Stellar Perception",
				"purpose": "RF observation continuity",
			},
		}},
	}, "erik", "run-p4", "proof-p4")
	if err != nil {
		t.Fatalf("executePlannedToolCallsOutcome(create_project): %v", err)
	}
	if outcome.Project == nil || outcome.Project.ID != projID || outcome.Project.TenantID != "tenant-a" {
		t.Fatalf("unexpected formed project: %+v", outcome.Project)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql expectations: %v", err)
	}
}
