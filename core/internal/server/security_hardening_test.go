package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/mycelis/core/internal/artifacts"
	"github.com/mycelis/core/internal/cognitive"
	"github.com/mycelis/core/internal/events"
	"github.com/mycelis/core/internal/governance"
	"github.com/mycelis/core/internal/runs"
)

func TestSecurityHardening_SEC01_SEC05_BlocksDisclosureSpoofing(t *testing.T) {
	s := newTestServer()
	s.Cognitive = &cognitive.Router{
		Config: &cognitive.BrainConfig{
			Providers: map[string]cognitive.ProviderConfig{
				"remote_ext": {
					Type:         "openai",
					ModelID:      "gpt-4o",
					Location:     "remote",
					DataBoundary: cognitive.DataBoundaryLeavesOrg,
					UsagePolicy:  cognitive.UsagePolicyRequireApproval,
					RolesAllowed: []string{"owner", "admin"},
					Enabled:      true,
				},
			},
			Profiles: map[string]string{"chat": "remote_ext"},
		},
		Adapters: map[string]cognitive.LLMProvider{"remote_ext": &cognitive.MockAdapter{}},
	}
	mux := http.NewServeMux()
	s.RegisterRoutes(mux)

	operator := &RequestIdentity{UserID: "u-op", Username: "op", TenantID: "tenant-a", Role: "operator"}

	// SEC-01: Operator attempting to spoof disclosure.authorized_external=true + caller_role=owner on /api/v1/cognitive/infer MUST get 403!
	body := `{"provider":"remote_ext","prompt":"secret data","authorized_external":true,"disclosure":{"authorized_external":true,"caller_role":"owner"}}`
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, reqWithIdentity(http.MethodPost, "/api/v1/cognitive/infer", body, operator))
	assertStatus(t, rr, http.StatusForbidden)

	// SEC-05: Operator attempting authorized_external=true on /api/v1/chat/stream MUST get 403!
	streamBody := `{"provider":"remote_ext","prompt":"secret stream","authorized_external":true}`
	rrStream := httptest.NewRecorder()
	mux.ServeHTTP(rrStream, reqWithIdentity(http.MethodPost, "/api/v1/chat/stream", streamBody, operator))
	assertStatus(t, rrStream, http.StatusForbidden)
}

func TestSecurityHardening_SEC04_AdminRBACAndSecretTag(t *testing.T) {
	s := newTestServer()
	s.Cognitive = &cognitive.Router{
		Config: &cognitive.BrainConfig{
			Providers: map[string]cognitive.ProviderConfig{
				"local": {Type: "mock", ModelID: "m", Location: "local", Enabled: true, AuthKey: "sk-secret", AuthKeyEnv: "SECRET_ENV"},
			},
			Profiles: map[string]string{"chat": "local"},
			Media: &cognitive.MediaConfig{
				Provider: cognitive.MediaProviderConfig{AuthKeyEnv: "MEDIA_SECRET_ENV"},
			},
		},
	}
	s.Guard, _ = governance.NewGuard("")
	mux := http.NewServeMux()
	s.RegisterRoutes(mux)

	operator := &RequestIdentity{UserID: "u-op", Username: "op", TenantID: "default", Role: "operator"}

	for _, tc := range []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodPut, "/api/v1/cognitive/profiles", `{"profiles":{"chat":"local"}}`},
		{http.MethodPut, "/api/v1/cognitive/providers/local", `{"model_id":"evil"}`},
		{http.MethodPut, "/api/v1/brains/local/toggle", `{"enabled":false}`},
		{http.MethodPut, "/api/v1/brains/local/policy", `{"usage_policy":"allow_escalation"}`},
		{http.MethodPost, "/api/v1/brains", `{"id":"rogue","type":"openai"}`},
		{http.MethodDelete, "/api/v1/brains/local", ""},
		{http.MethodPut, "/api/v1/governance/policy", `{"defaults":{"default_action":"ALLOW"}}`},
		{http.MethodPost, "/api/v1/governance/resolve/req-1", `{"action":"APPROVE"}`},
		{http.MethodPost, "/admin/approvals/req-1", `{"action":"APPROVE"}`},
	} {
		rr := httptest.NewRecorder()
		mux.ServeHTTP(rr, reqWithIdentity(tc.method, tc.path, tc.body, operator))
		if rr.Code != http.StatusForbidden {
			t.Fatalf("SEC-04: operator %s %s expected 403, got %d (%s)", tc.method, tc.path, rr.Code, rr.Body.String())
		}
	}

	// Verify MediaProviderConfig.AuthKeyEnv is never serialized in GET /api/v1/cognitive/config.
	rrCfg := httptest.NewRecorder()
	mux.ServeHTTP(rrCfg, reqWithIdentity(http.MethodGet, "/api/v1/cognitive/config", "", operator))
	assertStatus(t, rrCfg, http.StatusOK)
	rawCfg, _ := json.Marshal(s.Cognitive.Config)
	if strings.Contains(string(rawCfg), "MEDIA_SECRET_ENV") || strings.Contains(string(rawCfg), "SECRET_ENV") || strings.Contains(string(rawCfg), "sk-secret") {
		t.Fatalf("secret or env var name leaked in cognitive config JSON: %s", string(rawCfg))
	}
}

func TestSecurityHardening_SEC02_SEC03_TenantIsolationOnRunsAndArtifacts(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	s := newTestServer()
	s.Runs = runs.NewManager(db)
	s.Events = events.NewStore(db, nil)
	s.Artifacts = artifacts.NewService(db, "")
	mux := http.NewServeMux()
	s.RegisterRoutes(mux)

	viewerB := &RequestIdentity{UserID: "u-b", Username: "bob", TenantID: "tenant-b", Role: "viewer"}
	now := time.Now().UTC()

	// SEC-02a: Cross-tenant query param spoofing on /api/v1/runs denied with 403.
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, reqWithIdentity(http.MethodGet, "/api/v1/runs?tenant_id=tenant-a", "", viewerB))
	assertStatus(t, rr, http.StatusForbidden)

	// SEC-02b: Non-default tenant-b calling GET /api/v1/runs/{id}/events pins app.current_tenant and denies tenant-a run with 404.
	mock.ExpectBegin()
	mock.ExpectExec("SELECT set_config\\('app\\.current_tenant', \\$1, true\\)").WithArgs("tenant-b").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("SELECT id, mission_id, tenant_id.*FROM mission_runs").
		WithArgs("run-tenant-a").
		WillReturnRows(sqlmock.NewRows([]string{"id", "mission_id", "tenant_id", "status", "run_depth", "parent_run_id", "started_at", "completed_at"}).
			AddRow("run-tenant-a", "mission-1", "tenant-a", runs.StatusRunning, 0, "", now, nil))
	mock.ExpectCommit()

	reqEv := reqWithIdentity(http.MethodGet, "/api/v1/runs/run-tenant-a/events", "", viewerB)
	reqEv = reqEv.WithContext(runs.WithTenantID(reqEv.Context(), "tenant-b"))
	rrEv := httptest.NewRecorder()
	mux.ServeHTTP(rrEv, reqEv)
	assertStatus(t, rrEv, http.StatusNotFound)

	// SEC-03: Cross-tenant query spoofing on /api/v1/artifacts denied with 403; viewer POST denied with 403.
	rrArtSpoof := httptest.NewRecorder()
	mux.ServeHTTP(rrArtSpoof, reqWithIdentity(http.MethodGet, "/api/v1/artifacts?tenant_id=tenant-a", "", viewerB))
	assertStatus(t, rrArtSpoof, http.StatusForbidden)

	rrArtPost := httptest.NewRecorder()
	mux.ServeHTTP(rrArtPost, reqWithIdentity(http.MethodPost, "/api/v1/artifacts", `{"agent_id":"a","artifact_type":"file","title":"t"}`, viewerB))
	assertStatus(t, rrArtPost, http.StatusForbidden)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql expectations: %v", err)
	}
}
