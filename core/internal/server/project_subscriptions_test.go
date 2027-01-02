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

func TestProjectChannelsAPI_RBACAndCrossTenantIsolation(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	s := newTestServer()
	s.Projects = projects.NewStore(db)
	mux := http.NewServeMux()
	s.RegisterRoutes(mux)

	projID := "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"
	chanID := "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb"
	viewer := &RequestIdentity{UserID: "u-v", Username: "viewer", TenantID: "tenant-a", Role: "viewer"}
	operator := &RequestIdentity{UserID: "u-o", Username: "op", TenantID: "tenant-a", Role: "operator"}

	// 1. Unauthenticated caller gets 401.
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, reqWithIdentity(http.MethodGet, "/api/v1/projects/"+projID+"/channels", "", nil))
	assertStatus(t, rr, http.StatusUnauthorized)

	// 2. Viewer cannot subscribe or revoke (403).
	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, reqWithIdentity(http.MethodPost, "/api/v1/projects/"+projID+"/channels", `{"channel_id":"`+chanID+`"}`, viewer))
	assertStatus(t, rr, http.StatusForbidden)

	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, reqWithIdentity(http.MethodDelete, "/api/v1/projects/"+projID+"/channels/"+chanID, "", viewer))
	assertStatus(t, rr, http.StatusForbidden)

	// 3. Cross-tenant query spoofing blocked with 403.
	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, reqWithIdentity(http.MethodGet, "/api/v1/projects/"+projID+"/channels?tenant_id=tenant-b", "", operator))
	assertStatus(t, rr, http.StatusForbidden)

	// 4. Operator subscribing cross-tenant channel fails closed with 403.
	now := time.Now().UTC()
	pcols := []string{"id", "tenant_id", "organization_id", "name", "purpose", "instructions", "status", "created_by", "created_at", "updated_at"}
	mock.ExpectBegin()
	mock.ExpectExec("SELECT set_config").WithArgs("tenant-a").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("SELECT id, tenant_id.*FROM projects").WithArgs(projID, "tenant-a").WillReturnRows(
		sqlmock.NewRows(pcols).AddRow(projID, "tenant-a", "", "Alpha", "", "", "active", "op", now, now),
	)
	mock.ExpectQuery("SELECT name, type, visibility.*FROM exchange_channels").WithArgs(chanID, "tenant-a").WillReturnError(sql.ErrNoRows)
	mock.ExpectRollback()

	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, reqWithIdentity(http.MethodPost, "/api/v1/projects/"+projID+"/channels", `{"channel_id":"`+chanID+`"}`, operator))
	assertStatus(t, rr, http.StatusForbidden)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql expectations: %v", err)
	}
}

func TestProjectContext_SharedChannelRecallAndImmediateRevocation(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	s := newTestServer()
	s.Projects = projects.NewStore(db)
	s.Mem = memory.NewServiceWithDB(db)
	s.Cognitive = &cognitive.Router{
		Config:   &cognitive.BrainConfig{Profiles: map[string]string{"embed": "mock"}},
		Adapters: map[string]cognitive.LLMProvider{"mock": &stubEmbedAdapter{}},
	}

	projID := "cccccccc-cccc-cccc-cccc-cccccccccccc"
	chanID := "dddddddd-dddd-dddd-dddd-dddddddddddd"
	now := time.Now().UTC()

	// 1. Project-scoped recall returns empty; server-derived ActiveChannelIDs returns [chanID].
	mock.ExpectBegin()
	mock.ExpectExec("SELECT set_config").WithArgs("tenant-a").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("SELECT id, content, metadata.*project_id").
		WithArgs(sqlmock.AnyArg(), "tenant-a", projID, 5).
		WillReturnRows(sqlmock.NewRows([]string{"id", "content", "metadata", "score", "created_at"}))
	mock.ExpectCommit()

	mock.ExpectBegin()
	mock.ExpectExec("SELECT set_config").WithArgs("tenant-a").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("SELECT s\\.channel_id::text.*FROM project_channel_subscriptions").
		WithArgs("tenant-a", projID).
		WillReturnRows(sqlmock.NewRows([]string{"channel_id"}).AddRow(chanID))
	mock.ExpectCommit()

	sharedMeta, _ := json.Marshal(map[string]any{
		"tenant_id":         "tenant-a",
		"channel_id":        chanID,
		"channel_name":      "architecture.decisions",
		"visibility":        "advanced",
		"sensitivity_class": "operational",
		"knowledge_class":   "company_knowledge",
	})
	mock.ExpectBegin()
	mock.ExpectExec("SELECT set_config").WithArgs("tenant-a").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("SELECT id, content, metadata.*channel_id").
		WithArgs(sqlmock.AnyArg(), "tenant-a", chanID, 5).
		WillReturnRows(sqlmock.NewRows([]string{"id", "content", "metadata", "score", "created_at"}).
			AddRow("vec-ch1", "All services enforce PostgreSQL FORCE ROW LEVEL SECURITY.", sharedMeta, 0.91, now))
	mock.ExpectCommit()

	pctx := &resolvedProjectContext{
		Project: &projects.Project{
			ID:       projID,
			TenantID: "tenant-a",
			Name:     "Security Audit",
			Status:   projects.StatusActive,
		},
		TenantID:     "tenant-a",
		CallerRole:   "viewer",
		AllowPrivate: false,
	}

	block, recalled := s.buildScopedProjectContextBlock(t.Context(), pctx, "RLS standard")
	if recalled != 1 {
		t.Fatalf("expected 1 shared channel recall hit, got %d", recalled)
	}
	for _, want := range []string{
		"[SHARED CHANNEL KNOWLEDGE — EXPLICITLY SUBSCRIBED CHANNELS]",
		"vector:vec-ch1",
		"channel:architecture.decisions",
		"visibility:advanced",
		"FORCE ROW LEVEL SECURITY",
	} {
		if !strings.Contains(block, want) {
			t.Fatalf("expected %q in context block:\n%s", want, block)
		}
	}

	// 2. After revocation, ActiveChannelIDs is empty -> NO shared recall query runs and section disappears.
	mock.ExpectBegin()
	mock.ExpectExec("SELECT set_config").WithArgs("tenant-a").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("SELECT id, content, metadata.*project_id").
		WithArgs(sqlmock.AnyArg(), "tenant-a", projID, 5).
		WillReturnRows(sqlmock.NewRows([]string{"id", "content", "metadata", "score", "created_at"}))
	mock.ExpectCommit()

	mock.ExpectBegin()
	mock.ExpectExec("SELECT set_config").WithArgs("tenant-a").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("SELECT s\\.channel_id::text.*FROM project_channel_subscriptions").
		WithArgs("tenant-a", projID).
		WillReturnRows(sqlmock.NewRows([]string{"channel_id"}))
	mock.ExpectCommit()

	blockAfterRevoke, recalledAfterRevoke := s.buildScopedProjectContextBlock(t.Context(), pctx, "RLS standard")
	if recalledAfterRevoke != 0 {
		t.Fatalf("expected 0 recalled hits after revocation, got %d", recalledAfterRevoke)
	}
	if strings.Contains(blockAfterRevoke, "SHARED CHANNEL KNOWLEDGE") || strings.Contains(blockAfterRevoke, "FORCE ROW LEVEL SECURITY") {
		t.Fatalf("revoked channel leaked into context block:\n%s", blockAfterRevoke)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql expectations: %v", err)
	}
}
