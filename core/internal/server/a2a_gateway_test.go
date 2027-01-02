package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/mycelis/core/internal/a2a"
	"github.com/mycelis/core/internal/cognitive"
	"github.com/mycelis/core/internal/events"
	"github.com/mycelis/core/internal/runs"
	"github.com/mycelis/core/internal/telemetry"
	"github.com/mycelis/core/pkg/protocol"
)

func TestA2AGateway_VersionAuthRBACAndTenantIsolation(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	s := newTestServer()
	s.Runs = runs.NewManager(db)
	s.Events = events.NewStore(db, nil)
	s.GenAI = telemetry.NewProjector(nil, 32)
	s.Cognitive = &cognitive.Router{
		Config: &cognitive.BrainConfig{
			Providers: map[string]cognitive.ProviderConfig{
				"local": {Type: "mock", ModelID: "mock-local", Location: "local", DataBoundary: cognitive.DataBoundaryLocalOnly, UsagePolicy: cognitive.UsagePolicyLocalFirst, Enabled: true},
			},
			Profiles: map[string]string{"chat": "local"},
		},
		Adapters: map[string]cognitive.LLMProvider{"local": &cognitive.MockAdapter{}},
	}
	mux := http.NewServeMux()
	s.RegisterRoutes(mux)

	viewerA := &RequestIdentity{UserID: "u-v", Username: "viewer", TenantID: "tenant-a", Role: "viewer"}
	operatorA := &RequestIdentity{UserID: "u-o", Username: "op", TenantID: "tenant-a", Role: "operator"}
	viewerB := &RequestIdentity{UserID: "u-b", Username: "bob", TenantID: "tenant-b", Role: "viewer"}

	// 1. Missing A2A-Version header fails closed with 400.
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, reqWithIdentity(http.MethodPost, "/api/v1/a2a/messages", `{"message":{"role":"user","parts":[{"kind":"text","text":"hi"}]}}`, operatorA))
	assertStatus(t, rr, http.StatusBadRequest)

	// 2. Viewer cannot call SendMessage (403).
	req := reqWithIdentity(http.MethodPost, "/api/v1/a2a/messages", `{"message":{"role":"user","parts":[{"kind":"text","text":"hi"}]}}`, viewerA)
	req.Header.Set(a2a.VersionHeader, a2a.SupportedVersion)
	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	assertStatus(t, rr, http.StatusForbidden)

	// 3. Operator SendMessage succeeds and returns COMPLETED Task.
	req = reqWithIdentity(http.MethodPost, "/api/v1/a2a/messages", `{"message":{"role":"user","parts":[{"kind":"text","text":"hello a2a"}]}}`, operatorA)
	req.Header.Set(a2a.VersionHeader, a2a.SupportedVersion)
	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	assertStatus(t, rr, http.StatusOK)
	var task a2a.Task
	if err := json.Unmarshal(rr.Body.Bytes(), &task); err != nil {
		t.Fatalf("decode task: %v", err)
	}
	if task.Status.State != "COMPLETED" || task.TenantID != "tenant-a" {
		t.Fatalf("unexpected A2A task: %+v", task)
	}

	// 4. Cross-tenant GetTask fails closed with 404 (tenant-b cannot read tenant-a run).
	now := time.Now().UTC()
	mock.ExpectQuery("SELECT id, mission_id, tenant_id.*FROM mission_runs").
		WithArgs("run-tenant-a").
		WillReturnRows(sqlmock.NewRows([]string{"id", "mission_id", "tenant_id", "status", "run_depth", "parent_run_id", "started_at", "completed_at"}).
			AddRow("run-tenant-a", "mission-1", "tenant-a", runs.StatusInputRequired, 0, "", now, nil))

	req = reqWithIdentity(http.MethodGet, "/api/v1/a2a/tasks/run-tenant-a", "", viewerB)
	req.Header.Set(a2a.VersionHeader, a2a.SupportedVersion)
	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	assertStatus(t, rr, http.StatusNotFound)

	// 5. Same-tenant GetTask returns canonical INPUT_REQUIRED state for CE-1 pause.
	mock.ExpectQuery("SELECT id, mission_id, tenant_id.*FROM mission_runs").
		WithArgs("run-tenant-a").
		WillReturnRows(sqlmock.NewRows([]string{"id", "mission_id", "tenant_id", "status", "run_depth", "parent_run_id", "started_at", "completed_at"}).
			AddRow("run-tenant-a", "mission-1", "tenant-a", runs.StatusInputRequired, 0, "", now, nil))
	mock.ExpectQuery("SELECT id, run_id, tenant_id.*FROM mission_events").
		WithArgs("run-tenant-a").
		WillReturnRows(sqlmock.NewRows([]string{"id", "run_id", "tenant_id", "event_type", "severity", "source_agent", "source_team", "payload", "audit_event_id", "emitted_at"}))

	req = reqWithIdentity(http.MethodGet, "/api/v1/a2a/tasks/run-tenant-a", "", viewerA)
	req.Header.Set(a2a.VersionHeader, a2a.SupportedVersion)
	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	assertStatus(t, rr, http.StatusOK)
	if !strings.Contains(rr.Body.String(), `"state":"INPUT_REQUIRED"`) {
		t.Fatalf("expected INPUT_REQUIRED task state, got %s", rr.Body.String())
	}

	// 5b. Same-tenant SubscribeToTask (:subscribe suffix) streams replayed SSE status updates.
	mock.ExpectQuery("SELECT id, mission_id, tenant_id.*FROM mission_runs").
		WithArgs("run-tenant-a").
		WillReturnRows(sqlmock.NewRows([]string{"id", "mission_id", "tenant_id", "status", "run_depth", "parent_run_id", "started_at", "completed_at"}).
			AddRow("run-tenant-a", "mission-1", "tenant-a", runs.StatusCompleted, 0, "", now, &now))
	mock.ExpectQuery("SELECT id, run_id, tenant_id.*FROM mission_events").
		WithArgs("run-tenant-a").
		WillReturnRows(sqlmock.NewRows([]string{"id", "run_id", "tenant_id", "event_type", "severity", "source_agent", "source_team", "payload", "audit_event_id", "emitted_at"}).
			AddRow("ev-1", "run-tenant-a", "tenant-a", string(protocol.EventMissionStarted), "info", "soma", "admin-core", []byte(`{}`), "", now).
			AddRow("ev-2", "run-tenant-a", "tenant-a", string(protocol.EventMissionCompleted), "info", "soma", "admin-core", []byte(`{}`), "", now))
	mock.ExpectQuery("SELECT id, run_id, tenant_id.*FROM mission_events").
		WithArgs("run-tenant-a").
		WillReturnRows(sqlmock.NewRows([]string{"id", "run_id", "tenant_id", "event_type", "severity", "source_agent", "source_team", "payload", "audit_event_id", "emitted_at"}).
			AddRow("ev-1", "run-tenant-a", "tenant-a", string(protocol.EventMissionStarted), "info", "soma", "admin-core", []byte(`{}`), "", now).
			AddRow("ev-2", "run-tenant-a", "tenant-a", string(protocol.EventMissionCompleted), "info", "soma", "admin-core", []byte(`{}`), "", now))

	req = reqWithIdentity(http.MethodGet, "/api/v1/a2a/tasks/run-tenant-a:subscribe?after=ev-1", "", viewerA)
	req.Header.Set(a2a.VersionHeader, a2a.SupportedVersion)
	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	assertStatus(t, rr, http.StatusOK)
	if !strings.Contains(rr.Body.String(), `"kind":"statusUpdate"`) || !strings.Contains(rr.Body.String(), `"ev-2"`) {
		t.Fatalf("expected replayed SSE update for ev-2, got %s", rr.Body.String())
	}

	// 6. Telemetry GenAI endpoint enforces tenant scoping & anti-spoofing.
	s.GenAI.HandleEvent(protocol.MissionEventEnvelope{
		ID: "ev-a", RunID: "run-a", TenantID: "tenant-a", EventType: protocol.EventMissionStarted, SourceAgent: "soma", EmittedAt: now,
	})
	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, reqWithIdentity(http.MethodGet, "/api/v1/telemetry/genai?tenant_id=tenant-a", "", viewerB))
	assertStatus(t, rr, http.StatusForbidden)

	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, reqWithIdentity(http.MethodGet, "/api/v1/telemetry/genai", "", viewerA))
	assertStatus(t, rr, http.StatusOK)
	if !strings.Contains(rr.Body.String(), `"ev-a"`) {
		t.Fatalf("expected tenant-a GenAI span in response: %s", rr.Body.String())
	}

	// 7. Agent Card serves valid JSON with supportedInterfaces and bearerAuth securityScheme.
	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, reqWithIdentity(http.MethodGet, "/.well-known/agent-card.json", "", viewerA))
	assertStatus(t, rr, http.StatusOK)
	if !strings.Contains(rr.Body.String(), `"JSONRPC"`) || !strings.Contains(rr.Body.String(), `"bearerAuth"`) {
		t.Fatalf("unexpected Agent Card JSON: %s", rr.Body.String())
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql expectations: %v", err)
	}
}
