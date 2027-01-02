package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/mycelis/core/internal/cognitive"
	"github.com/mycelis/core/internal/memory"
	"github.com/mycelis/core/internal/runs"
)

func TestHandleMemorySearch_CrossTenantQueryRejected403(t *testing.T) {
	db, _, err := sqlmock.New()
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

	req := httptest.NewRequest(http.MethodGet, "/api/v1/memory/search?q=secrets&tenant_id=tenant-other", nil)
	ctx := context.WithValue(req.Context(), ctxKeyIdentity, &RequestIdentity{
		UserID:   "u-alpha",
		Username: "alpha-op",
		TenantID: "tenant-alpha",
		Role:     "operator",
	})
	ctx = runs.WithTenantID(ctx, "tenant-alpha")
	req = req.WithContext(ctx)

	rr := httptest.NewRecorder()
	s.HandleMemorySearch(rr, req)
	assertStatus(t, rr, http.StatusForbidden)
}

func TestHandleMemorySearch_PropagatesTenantAndViewerRestriction(t *testing.T) {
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

	now := time.Now().UTC()
	rows := sqlmock.NewRows([]string{"id", "content", "metadata", "score", "created_at"}).
		AddRow("vec-1", "Shared project knowledge", `{"tenant_id":"tenant-alpha","project_id":"proj-1","knowledge_class":"company_knowledge"}`, 0.91, now)

	mock.ExpectBegin()
	mock.ExpectExec("SELECT set_config\\('app\\.current_tenant', \\$1, true\\)").
		WithArgs("tenant-alpha").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("SELECT id, content, metadata.*sensitivity_class").
		WithArgs(sqlmock.AnyArg(), "tenant-alpha", "proj-1", 5).
		WillReturnRows(rows)
	mock.ExpectCommit()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/memory/search?q=plan&project_id=proj-1", nil)
	ctx := context.WithValue(req.Context(), ctxKeyIdentity, &RequestIdentity{
		UserID:   "u-viewer",
		Username: "alpha-viewer",
		TenantID: "tenant-alpha",
		Role:     "viewer",
	})
	ctx = runs.WithTenantID(ctx, "tenant-alpha")
	req = req.WithContext(ctx)

	rr := httptest.NewRecorder()
	s.HandleMemorySearch(rr, req)
	assertStatus(t, rr, http.StatusOK)

	var resp struct {
		Scope map[string]any `json:"scope"`
		Count int            `json:"count"`
	}
	assertJSON(t, rr, &resp)
	if resp.Scope["tenant_id"] != "tenant-alpha" || resp.Scope["project_id"] != "proj-1" {
		t.Fatalf("unexpected scope in response: %+v", resp.Scope)
	}
	if resp.Scope["exclude_restricted"] != true {
		t.Fatalf("expected exclude_restricted=true for viewer, got %+v", resp.Scope)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql expectations: %v", err)
	}
}

func TestHandleMemorySearch_ViewerCannotRequestPrivateVisibility(t *testing.T) {
	db, _, err := sqlmock.New()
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

	req := httptest.NewRequest(http.MethodGet, "/api/v1/memory/search?q=notes&visibility=private", nil)
	ctx := context.WithValue(req.Context(), ctxKeyIdentity, &RequestIdentity{
		UserID:   "u-viewer",
		Username: "viewer",
		TenantID: "default",
		Role:     "viewer",
	})
	req = req.WithContext(ctx)

	rr := httptest.NewRecorder()
	s.HandleMemorySearch(rr, req)
	assertStatus(t, rr, http.StatusForbidden)
}

func TestAuthMiddleware_PropagatesTenantIntoRunContext(t *testing.T) {
	var seenTenant string
	handler := AuthMiddleware("test-secret-key", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenTenant = runs.TenantIDFromContext(r.Context())
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/status", nil)
	req.Header.Set("Authorization", "Bearer test-secret-key")
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	assertStatus(t, rr, http.StatusOK)
	if seenTenant != "default" {
		t.Fatalf("expected default tenant propagated to runs context, got %q", seenTenant)
	}
}
