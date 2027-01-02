package server

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/mycelis/core/internal/cognitive"
	"github.com/mycelis/core/internal/memory"
	"github.com/mycelis/core/internal/projects"
)

func TestProjectContext_BlocksUnauthorizedCrossTenantAndArchivedProjects(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	s := newTestServer()
	s.Projects = projects.NewStore(db)
	s.Cognitive = &cognitive.Router{
		Config: &cognitive.BrainConfig{
			Providers: map[string]cognitive.ProviderConfig{
				"local": {Type: "mock", Location: "local", DataBoundary: cognitive.DataBoundaryLocalOnly, UsagePolicy: cognitive.UsagePolicyLocalFirst, Enabled: true},
			},
			Profiles: map[string]string{"chat": "local"},
		},
		Adapters: map[string]cognitive.LLMProvider{"local": &cognitive.MockAdapter{}},
	}

	projID := "88888888-8888-8888-8888-888888888888"
	operatorB := &RequestIdentity{UserID: "u-b", Username: "bob", TenantID: "tenant-b", Role: "operator"}

	// 1. Unauthenticated caller supplying project_id gets 401 fail-closed.
	rrUnauth := httptest.NewRecorder()
	s.HandleChatStream(rrUnauth, reqWithIdentity(http.MethodPost, "/api/v1/chat/stream", `{"project_id":"`+projID+`","prompt":"hello"}`, nil))
	assertStatus(t, rrUnauth, http.StatusUnauthorized)

	// 2. Cross-tenant caller gets 404 before streaming starts.
	mock.ExpectBegin()
	mock.ExpectExec("SELECT set_config").WithArgs("tenant-b").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("SELECT id, tenant_id.*FROM projects").WithArgs(projID, "tenant-b").WillReturnError(sql.ErrNoRows)
	mock.ExpectRollback()

	rrCross := httptest.NewRecorder()
	s.HandleChatStream(rrCross, reqWithIdentity(http.MethodPost, "/api/v1/chat/stream", `{"project_id":"`+projID+`","prompt":"leak"}`, operatorB))
	assertStatus(t, rrCross, http.StatusNotFound)

	// 3. Archived project returns 409 Conflict fail-closed.
	now := time.Now().UTC()
	cols := []string{"id", "tenant_id", "organization_id", "name", "purpose", "instructions", "status", "created_by", "created_at", "updated_at"}
	mock.ExpectBegin()
	mock.ExpectExec("SELECT set_config").WithArgs("tenant-b").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("SELECT id, tenant_id.*FROM projects").WithArgs(projID, "tenant-b").WillReturnRows(
		sqlmock.NewRows(cols).AddRow(projID, "tenant-b", "", "Old", "", "", "archived", "bob", now, now),
	)
	mock.ExpectCommit()

	rrArchived := httptest.NewRecorder()
	s.HandleChatStream(rrArchived, reqWithIdentity(http.MethodPost, "/api/v1/chat/stream", `{"project_id":"`+projID+`","prompt":"resume"}`, operatorB))
	assertStatus(t, rrArchived, http.StatusConflict)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql expectations: %v", err)
	}
}

func TestProjectContext_BuildsLabeledSubordinateBlockWithScopedRecall(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	s := newTestServer()
	s.Mem = memory.NewServiceWithDB(db)
	s.Cognitive = &cognitive.Router{
		Config:   &cognitive.BrainConfig{Profiles: map[string]string{"embed": "mock"}},
		Adapters: map[string]cognitive.LLMProvider{"mock": &stubEmbedAdapter{}},
	}

	projID := "99999999-9999-9999-9999-999999999999"
	now := time.Now().UTC()
	meta, _ := json.Marshal(map[string]any{
		"tenant_id":       "tenant-a",
		"project_id":      projID,
		"knowledge_class": "company_knowledge",
	})
	mock.ExpectBegin()
	mock.ExpectExec("SELECT set_config\\('app\\.current_tenant', \\$1, true\\)").
		WithArgs("tenant-a").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("SELECT id, content, metadata.*project_id").
		WithArgs(sqlmock.AnyArg(), "tenant-a", projID, 5).
		WillReturnRows(sqlmock.NewRows([]string{"id", "content", "metadata", "score", "created_at"}).
			AddRow("vec-p1", "Use Rancher Desktop with 2-image retention.", meta, 0.94, now))
	mock.ExpectCommit()

	pctx := &resolvedProjectContext{
		Project: &projects.Project{
			ID:           projID,
			TenantID:     "tenant-a",
			Name:         "Mycelis Development",
			Purpose:      "Sovereign kernel delivery",
			Instructions: "Keep every source file under 300 lines.",
			Status:       projects.StatusActive,
		},
		TenantID:     "tenant-a",
		CallerRole:   "operator",
		AllowPrivate: true,
	}

	block, recalled := s.buildScopedProjectContextBlock(t.Context(), pctx, "deployment retention policy")
	if recalled != 1 {
		t.Fatalf("expected 1 recalled project vector, got %d", recalled)
	}
	for _, want := range []string{
		"[PROJECT CONTEXT]",
		"Mycelis Development",
		"[PROJECT INSTRUCTIONS — SUBORDINATE TO SYSTEM GOVERNANCE",
		"Keep every source file under 300 lines.",
		"[PROJECT KNOWLEDGE — AUTHORIZED SCOPED RECALL]",
		"Use Rancher Desktop with 2-image retention.",
	} {
		if !strings.Contains(block, want) {
			t.Fatalf("expected %q in scoped context block:\n%s", want, block)
		}
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql expectations: %v", err)
	}
}
