package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/mycelis/core/internal/exchange"
)

func TestExchangeAPI_FailClosedAuthRBACAndCrossTenantBlocking(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	s := newTestServer()
	s.Exchange = exchange.NewService(db, nil, nil)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/exchange/channels", s.handleListExchangeChannels)
	mux.HandleFunc("GET /api/v1/exchange/threads", s.handleListExchangeThreads)
	mux.HandleFunc("POST /api/v1/exchange/threads", s.handleCreateExchangeThread)
	mux.HandleFunc("GET /api/v1/exchange/items", s.handleListExchangeItems)
	mux.HandleFunc("POST /api/v1/exchange/items", s.handleCreateExchangeItem)
	mux.HandleFunc("GET /api/v1/exchange/search", s.handleSearchExchangeItems)

	viewer := &RequestIdentity{UserID: "u-v", Username: "viewer", TenantID: "tenant-a", Role: "viewer"}
	operator := &RequestIdentity{UserID: "u-o", Username: "erik", TenantID: "tenant-a", Role: "operator"}

	// 1. Unauthenticated callers get 401 fail-closed on exchange routes.
	for _, target := range []string{"/api/v1/exchange/channels", "/api/v1/exchange/threads", "/api/v1/exchange/items", "/api/v1/exchange/search?q=test"} {
		rr := httptest.NewRecorder()
		mux.ServeHTTP(rr, reqWithIdentity(http.MethodGet, target, "", nil))
		assertStatus(t, rr, http.StatusUnauthorized)
	}

	// 2. Viewer cannot create threads or publish items (403).
	rrViewerThread := httptest.NewRecorder()
	mux.ServeHTTP(rrViewerThread, reqWithIdentity(http.MethodPost, "/api/v1/exchange/threads", `{"ChannelName":"work","Title":"T"}`, viewer))
	assertStatus(t, rrViewerThread, http.StatusForbidden)

	rrViewerItem := httptest.NewRecorder()
	mux.ServeHTTP(rrViewerItem, reqWithIdentity(http.MethodPost, "/api/v1/exchange/items", `{"ChannelName":"work"}`, viewer))
	assertStatus(t, rrViewerItem, http.StatusForbidden)

	// 3. Cross-tenant ?tenant_id= spoofing rejected fail-closed (403).
	rrSpoof := httptest.NewRecorder()
	mux.ServeHTTP(rrSpoof, reqWithIdentity(http.MethodGet, "/api/v1/exchange/items?tenant_id=tenant-b", "", operator))
	assertStatus(t, rrSpoof, http.StatusForbidden)

	// 4. Authenticated caller for tenant-a pins RLS session to tenant-a and scopes SQL.
	now := time.Now().UTC()
	mock.ExpectBegin()
	mock.ExpectExec("SELECT set_config\\('app\\.current_tenant', \\$1, true\\)").
		WithArgs("tenant-a").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("FROM exchange_channels.*WHERE tenant_id = \\$1").
		WithArgs("tenant-a").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "name", "channel_type", "owner", "participants", "reviewers",
			"schema_id", "retention_policy", "visibility", "sensitivity_class",
			"description", "metadata", "created_at",
		}).AddRow(
			uuid.New().String(), "work", "work", "soma", `[]`, `[]`,
			"WorkItem", "30d", "default", "team_scoped", "Work", []byte(`{}`), now,
		))
	mock.ExpectCommit()

	rrOK := httptest.NewRecorder()
	mux.ServeHTTP(rrOK, reqWithIdentity(http.MethodGet, "/api/v1/exchange/channels", "", operator))
	assertStatus(t, rrOK, http.StatusOK)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql expectations: %v", err)
	}
}
