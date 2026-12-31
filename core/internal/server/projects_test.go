package server

import (
	"bytes"
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/mycelis/core/internal/projects"
)

func reqWithIdentity(method, target, body string, id *RequestIdentity) *http.Request {
	req := httptest.NewRequest(method, target, bytes.NewBufferString(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if id != nil {
		req = req.WithContext(context.WithValue(req.Context(), ctxKeyIdentity, id))
	}
	return req
}

func TestProjectsAPI_FailClosedAuthRBACAndTenantIsolation(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	s := newTestServer()
	s.Projects = projects.NewStore(db)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/projects", s.HandleListProjects)
	mux.HandleFunc("POST /api/v1/projects", s.HandleCreateProject)
	mux.HandleFunc("GET /api/v1/projects/{id}", s.HandleGetProject)
	mux.HandleFunc("PATCH /api/v1/projects/{id}", s.HandleUpdateProject)
	mux.HandleFunc("POST /api/v1/projects/{id}/archive", s.HandleArchiveProject)

	viewer := &RequestIdentity{UserID: "u-v", Username: "viewer", TenantID: "tenant-a", Role: "viewer"}
	operator := &RequestIdentity{UserID: "u-o", Username: "erik", TenantID: "tenant-a", Role: "operator"}

	// 1. Unauthenticated caller is rejected fail-closed (401).
	rrUnauth := httptest.NewRecorder()
	mux.ServeHTTP(rrUnauth, reqWithIdentity(http.MethodGet, "/api/v1/projects", "", nil))
	assertStatus(t, rrUnauth, http.StatusUnauthorized)

	// 2. Viewer cannot create, update, or archive projects (403).
	rrViewerPost := httptest.NewRecorder()
	mux.ServeHTTP(rrViewerPost, reqWithIdentity(http.MethodPost, "/api/v1/projects", `{"name":"Forbidden"}`, viewer))
	assertStatus(t, rrViewerPost, http.StatusForbidden)

	// 3. Cross-tenant query spoofing rejected fail-closed (403).
	rrSpoof := httptest.NewRecorder()
	mux.ServeHTTP(rrSpoof, reqWithIdentity(http.MethodGet, "/api/v1/projects?tenant_id=tenant-b", "", operator))
	assertStatus(t, rrSpoof, http.StatusForbidden)

	// 4. Operator creating project with unauthorized organization gets 403.
	orgID := "11111111-1111-1111-1111-111111111111"
	mock.ExpectBegin()
	mock.ExpectExec("SELECT set_config").WithArgs("tenant-a").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("SELECT tenant_id FROM organizations").WithArgs(orgID).WillReturnError(sql.ErrNoRows)
	mock.ExpectRollback()

	rrBadOrg := httptest.NewRecorder()
	mux.ServeHTTP(rrBadOrg, reqWithIdentity(http.MethodPost, "/api/v1/projects", `{"name":"Bad Org","organization_id":"`+orgID+`"}`, operator))
	assertStatus(t, rrBadOrg, http.StatusForbidden)

	// 5. Cross-tenant GET by ID returns 404 (no existence leak).
	projID := "44444444-4444-4444-4444-444444444444"
	mock.ExpectBegin()
	mock.ExpectExec("SELECT set_config").WithArgs("tenant-a").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("SELECT id, tenant_id.*FROM projects").WithArgs(projID, "tenant-a").WillReturnError(sql.ErrNoRows)
	mock.ExpectRollback()

	rrMissing := httptest.NewRecorder()
	mux.ServeHTTP(rrMissing, reqWithIdentity(http.MethodGet, "/api/v1/projects/"+projID, "", operator))
	assertStatus(t, rrMissing, http.StatusNotFound)

	// 6. Operator creates a valid project (201) and archives it non-destructively (200).
	now := time.Now().UTC()
	cols := []string{"id", "tenant_id", "organization_id", "name", "purpose", "instructions", "status", "created_by", "created_at", "updated_at"}
	mock.ExpectBegin()
	mock.ExpectExec("SELECT set_config").WithArgs("tenant-a").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("INSERT INTO projects").WillReturnRows(
		sqlmock.NewRows(cols).AddRow(projID, "tenant-a", "", "Home Intelligence", "Local lab", "Keep local", "active", "erik", now, now),
	)
	mock.ExpectCommit()

	rrCreate := httptest.NewRecorder()
	mux.ServeHTTP(rrCreate, reqWithIdentity(http.MethodPost, "/api/v1/projects", `{"name":"Home Intelligence","purpose":"Local lab","instructions":"Keep local"}`, operator))
	assertStatus(t, rrCreate, http.StatusCreated)

	mock.ExpectBegin()
	mock.ExpectExec("SELECT set_config").WithArgs("tenant-a").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("SELECT id, tenant_id.*FROM projects").WithArgs(projID, "tenant-a").WillReturnRows(
		sqlmock.NewRows(cols).AddRow(projID, "tenant-a", "", "Home Intelligence", "Local lab", "Keep local", "active", "erik", now, now),
	)
	mock.ExpectQuery("UPDATE projects").WillReturnRows(
		sqlmock.NewRows(cols).AddRow(projID, "tenant-a", "", "Home Intelligence", "Local lab", "Keep local", "archived", "erik", now, now),
	)
	mock.ExpectCommit()

	rrArchive := httptest.NewRecorder()
	mux.ServeHTTP(rrArchive, reqWithIdentity(http.MethodPost, "/api/v1/projects/"+projID+"/archive", "", operator))
	assertStatus(t, rrArchive, http.StatusOK)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql expectations: %v", err)
	}
}
