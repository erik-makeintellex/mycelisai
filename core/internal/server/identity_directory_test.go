package server

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/mycelis/core/internal/identity"
)

const (
	dirTestAccountID = "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"
	dirTestUserID    = "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb"
	dirTestRoleID    = "cccccccc-cccc-cccc-cccc-cccccccccccc"
	dirTestAdminID   = "00000000-0000-0000-0000-000000000001"
)

var (
	dirUserCols       = []string{"id", "account_id", "username", "email", "display_name", "status", "external_subject", "created_at", "updated_at", "last_login_at"}
	dirMembershipCols = []string{"id", "account_id", "user_id", "group_id", "role_id", "status", "created_at", "updated_at", "expires_at"}
	dirAuditCols      = []string{"id", "account_id", "actor_user_id", "actor_session_id", "event_type", "target_kind", "target_id", "source_kind", "source_channel", "payload", "created_at"}
)

func setupIdentityDirectoryMux(t *testing.T, db *sql.DB) http.Handler {
	t.Helper()
	t.Setenv("MYCELIS_OPERATOR_API_KEY", "op-key-123")
	t.Setenv("MYCELIS_VIEWER_API_KEY", "view-key-456")
	t.Setenv("MYCELIS_LOCAL_ADMIN_USER_ID", dirTestAdminID)

	var idStore *identity.Store
	if db != nil {
		idStore = identity.NewStore(db)
	}
	s := &AdminServer{DB: db, Identity: idStore}
	mux := http.NewServeMux()
	s.RegisterRoutes(mux)
	return AuthMiddleware("owner-key-000", mux)
}

func execIdentityReq(h http.Handler, method, path, token, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	return rr
}

func expectDefaultAccount(mock sqlmock.Sqlmock, now time.Time) {
	mock.ExpectQuery("SELECT id, tenant_id, slug, name, status").
		WillReturnRows(sqlmock.NewRows([]string{"id", "tenant_id", "slug", "name", "status", "settings", "created_at", "updated_at"}).
			AddRow(dirTestAccountID, "default", "default", "Default Account", "active", "{}", now, now))
}

func expectAuditExec(mock sqlmock.Sqlmock, eventType string) {
	mock.ExpectExec(`INSERT INTO identity_audit_events .*SELECT id FROM users WHERE id = NULLIF\(\$3, ''\)::uuid`).
		WithArgs(sqlmock.AnyArg(), dirTestAccountID, dirTestAdminID, eventType, "user", dirTestUserID, "web_api", "identity.directory", sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))
}

func TestIdentityDirectory_Returns503WhenDBUnavailable(t *testing.T) {
	h := setupIdentityDirectoryMux(t, nil)
	cases := []struct{ method, path, body string }{
		{http.MethodGet, "/api/v1/identity/users", ""},
		{http.MethodPost, "/api/v1/identity/users", `{"name":"Alice","email":"alice@acme.test"}`},
		{http.MethodPatch, "/api/v1/identity/users/" + dirTestUserID, `{"role":"operator"}`},
		{http.MethodDelete, "/api/v1/identity/users/" + dirTestUserID, ""},
		{http.MethodGet, "/api/v1/identity/audit", ""},
	}
	for _, tc := range cases {
		rr := execIdentityReq(h, tc.method, tc.path, "owner-key-000", tc.body)
		if rr.Code != http.StatusServiceUnavailable {
			t.Fatalf("%s %s: expected 503 when DB unavailable, got %d (%s)", tc.method, tc.path, rr.Code, rr.Body.String())
		}
	}
}

func TestIdentityDirectory_EnforcesAdminRBACOnMutationsAndAudit(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()
	h := setupIdentityDirectoryMux(t, db)

	restricted := []struct{ method, path, body string }{
		{http.MethodPost, "/api/v1/identity/users", `{"name":"Bob","email":"bob@acme.test","role":"viewer"}`},
		{http.MethodPatch, "/api/v1/identity/users/" + dirTestUserID, `{"role":"operator"}`},
		{http.MethodDelete, "/api/v1/identity/users/" + dirTestUserID, ""},
		{http.MethodGet, "/api/v1/identity/audit", ""},
	}
	for _, token := range []string{"view-key-456", "op-key-123"} {
		for _, tc := range restricted {
			rr := execIdentityReq(h, tc.method, tc.path, token, tc.body)
			if rr.Code != http.StatusForbidden {
				t.Fatalf("token %s %s %s: expected 403, got %d (%s)", token, tc.method, tc.path, rr.Code, rr.Body.String())
			}
		}
	}
}

func TestIdentityDirectory_RejectsBadPayloadsInvalidUUIDAndSelfDelete(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()
	h := setupIdentityDirectoryMux(t, db)

	badCases := []struct{ method, path, body string }{
		{http.MethodPost, "/api/v1/identity/users", `{bad-json`},
		{http.MethodPost, "/api/v1/identity/users", `{"email":"alice@acme.test"}`},
		{http.MethodPost, "/api/v1/identity/users", `{"name":"Alice","email":"not-an-email"}`},
		{http.MethodPost, "/api/v1/identity/users", `{"name":"Alice","email":"alice@acme.test","role":"superuser"}`},
		{http.MethodPost, "/api/v1/identity/users", `{"name":"Alice","email":"alice@acme.test","status":"deleted"}`},
		{http.MethodPatch, "/api/v1/identity/users/not-a-uuid", `{"role":"operator"}`},
		{http.MethodPatch, "/api/v1/identity/users/" + dirTestUserID, `{}`},
		{http.MethodPatch, "/api/v1/identity/users/" + dirTestUserID, `{"role":"root"}`},
		{http.MethodPatch, "/api/v1/identity/users/" + dirTestUserID, `{"status":"deleted"}`},
		{http.MethodDelete, "/api/v1/identity/users/not-a-uuid", ""},
		{http.MethodDelete, "/api/v1/identity/users/" + dirTestAdminID, ""},
		{http.MethodGet, "/api/v1/identity/audit?limit=-5", ""},
	}
	for _, tc := range badCases {
		rr := execIdentityReq(h, tc.method, tc.path, "owner-key-000", tc.body)
		if rr.Code != http.StatusBadRequest {
			t.Fatalf("%s %s %s: expected 400, got %d (%s)", tc.method, tc.path, tc.body, rr.Code, rr.Body.String())
		}
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("expected no DB queries on invalid payloads/UUIDs: %v", err)
	}
}

func TestIdentityDirectory_ListAllowsViewerAndReturnsDatabaseEnvelope(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()
	h := setupIdentityDirectoryMux(t, db)

	now := time.Now()
	expectDefaultAccount(mock, now)
	mock.ExpectQuery("SELECT u.id, u.account_id, u.username").WithArgs(dirTestAccountID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "account_id", "username", "display_name", "email", "role", "status", "external_subject", "created_at", "updated_at", "last_login_at",
		}).AddRow(dirTestUserID, dirTestAccountID, "alice", "Alice", "alice@acme.test", "operator", "active", "", now, now, nil))

	rr := execIdentityReq(h, http.MethodGet, "/api/v1/identity/users", "view-key-456", "")
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 for viewer list, got %d: %s", rr.Code, rr.Body.String())
	}
	var env struct {
		OK   bool `json:"ok"`
		Data struct {
			AccountID   string                   `json:"account_id"`
			Persistence string                   `json:"persistence"`
			Users       []identity.DirectoryUser `json:"users"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !env.OK || env.Data.AccountID != dirTestAccountID || env.Data.Persistence != "database" || len(env.Data.Users) != 1 {
		t.Fatalf("unexpected envelope: %+v", env)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestIdentityDirectory_CreateUpdateDeleteAndAuditHappyPaths(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()
	h := setupIdentityDirectoryMux(t, db)
	now := time.Now()

	// 1. POST /api/v1/identity/users -> 201 Created
	expectDefaultAccount(mock, now)
	mock.ExpectBegin()
	mock.ExpectQuery("INSERT INTO users").
		WithArgs(sqlmock.AnyArg(), dirTestAccountID, "alice.ops", "alice.ops@acme.test", "Alice Ops", "invited", "").
		WillReturnRows(sqlmock.NewRows(dirUserCols).AddRow(dirTestUserID, dirTestAccountID, "alice.ops", "alice.ops@acme.test", "Alice Ops", "invited", "", now, now, nil))
	mock.ExpectQuery("INSERT INTO roles").WithArgs(sqlmock.AnyArg(), "operator", "Operator", sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(dirTestRoleID))
	mock.ExpectQuery("INSERT INTO org_memberships").WithArgs(sqlmock.AnyArg(), dirTestAccountID, dirTestUserID, "", dirTestRoleID, "active", nil).
		WillReturnRows(sqlmock.NewRows(dirMembershipCols).AddRow("ffffffff-ffff-ffff-ffff-ffffffffffff", dirTestAccountID, dirTestUserID, "", dirTestRoleID, "active", now, now, nil))
	expectAuditExec(mock, "user.upserted")
	mock.ExpectCommit()

	rrCreate := execIdentityReq(h, http.MethodPost, "/api/v1/identity/users", "owner-key-000",
		`{"name":"Alice Ops","email":"alice.ops@acme.test","role":"operator"}`)
	if rrCreate.Code != http.StatusCreated {
		t.Fatalf("POST expected 201, got %d: %s", rrCreate.Code, rrCreate.Body.String())
	}

	// 2. PATCH /api/v1/identity/users/{id} -> 200 OK
	expectDefaultAccount(mock, now)
	mock.ExpectBegin()
	mock.ExpectQuery("UPDATE users SET display_name").WithArgs(dirTestAccountID, dirTestUserID, "Alice Lead", "active").
		WillReturnRows(sqlmock.NewRows(dirUserCols).AddRow(dirTestUserID, dirTestAccountID, "alice.ops", "alice.ops@acme.test", "Alice Lead", "active", "", now, now, nil))
	mock.ExpectQuery("INSERT INTO roles").WithArgs(sqlmock.AnyArg(), "admin", "Admin", sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(dirTestRoleID))
	mock.ExpectExec("UPDATE org_memberships SET status = 'disabled'").WithArgs(dirTestAccountID, dirTestUserID, dirTestRoleID).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("INSERT INTO org_memberships").WithArgs(sqlmock.AnyArg(), dirTestAccountID, dirTestUserID, "", dirTestRoleID, "active", nil).
		WillReturnRows(sqlmock.NewRows(dirMembershipCols).AddRow("ffffffff-ffff-ffff-ffff-ffffffffffff", dirTestAccountID, dirTestUserID, "", dirTestRoleID, "active", now, now, nil))
	expectAuditExec(mock, "user.updated")
	mock.ExpectCommit()

	rrPatch := execIdentityReq(h, http.MethodPatch, "/api/v1/identity/users/"+dirTestUserID, "owner-key-000",
		`{"display_name":"Alice Lead","status":"active","role":"admin"}`)
	if rrPatch.Code != http.StatusOK {
		t.Fatalf("PATCH expected 200, got %d: %s", rrPatch.Code, rrPatch.Body.String())
	}

	// 3. DELETE /api/v1/identity/users/{id} -> 200 OK
	expectDefaultAccount(mock, now)
	mock.ExpectBegin()
	mock.ExpectExec("UPDATE users SET status = 'deleted'").WithArgs(dirTestAccountID, dirTestUserID).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("UPDATE org_memberships SET status = 'disabled'").WithArgs(dirTestAccountID, dirTestUserID).WillReturnResult(sqlmock.NewResult(0, 1))
	expectAuditExec(mock, "user.deleted")
	mock.ExpectCommit()

	rrDel := execIdentityReq(h, http.MethodDelete, "/api/v1/identity/users/"+dirTestUserID, "owner-key-000", "")
	if rrDel.Code != http.StatusOK {
		t.Fatalf("DELETE expected 200, got %d: %s", rrDel.Code, rrDel.Body.String())
	}

	// 4. GET /api/v1/identity/audit -> 200 OK
	expectDefaultAccount(mock, now)
	mock.ExpectQuery("SELECT id, account_id, COALESCE\\(actor_user_id::text").WithArgs(dirTestAccountID, 10).
		WillReturnRows(sqlmock.NewRows(dirAuditCols).
			AddRow("99999999-9999-9999-9999-999999999993", dirTestAccountID, dirTestAdminID, "", "user.deleted", "user", dirTestUserID, "web_api", "identity.directory", `{"status":"deleted"}`, now))

	rrAudit := execIdentityReq(h, http.MethodGet, "/api/v1/identity/audit?limit=10", "owner-key-000", "")
	if rrAudit.Code != http.StatusOK {
		t.Fatalf("GET audit expected 200, got %d: %s", rrAudit.Code, rrAudit.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestIdentityDirectory_Returns404WhenUserMissing(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()
	h := setupIdentityDirectoryMux(t, db)
	now := time.Now()

	expectDefaultAccount(mock, now)
	mock.ExpectBegin()
	mock.ExpectQuery("UPDATE users SET display_name").WithArgs(dirTestAccountID, dirTestUserID, "Ghost", "").WillReturnError(sql.ErrNoRows)
	mock.ExpectRollback()
	rrPatch := execIdentityReq(h, http.MethodPatch, "/api/v1/identity/users/"+dirTestUserID, "owner-key-000", `{"name":"Ghost"}`)
	if rrPatch.Code != http.StatusNotFound {
		t.Fatalf("PATCH missing user expected 404, got %d: %s", rrPatch.Code, rrPatch.Body.String())
	}

	expectDefaultAccount(mock, now)
	mock.ExpectBegin()
	mock.ExpectExec("UPDATE users SET status = 'deleted'").WithArgs(dirTestAccountID, dirTestUserID).WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectRollback()
	rrDel := execIdentityReq(h, http.MethodDelete, "/api/v1/identity/users/"+dirTestUserID, "owner-key-000", "")
	if rrDel.Code != http.StatusNotFound {
		t.Fatalf("DELETE missing user expected 404, got %d: %s", rrDel.Code, rrDel.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}
