package server

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mycelis/core/internal/triggers"
)

func TestHandleCreateTrigger_AutoExecuteRequiresAdminRole(t *testing.T) {
	t.Setenv("MYCELIS_OPERATOR_API_KEY", "op-key-123")
	s := &AdminServer{Triggers: triggers.NewStore(nil)}
	wrapped := AuthMiddleware("owner-key-000", http.HandlerFunc(s.HandleCreateTrigger))

	body := `{"name":"Auto Deploy","event_pattern":"mission.completed","target_mission_id":"00000000-0000-0000-0000-000000000001","mode":"auto_execute","condition":{"severity":"error"}}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/triggers", bytes.NewBufferString(body))
	req.Header.Set("Authorization", "Bearer op-key-123")
	rr := httptest.NewRecorder()
	wrapped.ServeHTTP(rr, req)
	if rr.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for operator creating auto_execute trigger, got %d: %s", rr.Code, rr.Body.String())
	}
}

func TestHandleUpdateTrigger_AutoExecuteRequiresAdminRole(t *testing.T) {
	t.Setenv("MYCELIS_OPERATOR_API_KEY", "op-key-123")
	s := &AdminServer{Triggers: triggers.NewStore(nil)}
	wrapped := AuthMiddleware("owner-key-000", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.SetPathValue("id", "rule-1")
		s.HandleUpdateTrigger(w, r)
	}))

	body := `{"name":"Auto Deploy","event_pattern":"mission.completed","target_mission_id":"00000000-0000-0000-0000-000000000001","mode":"auto_execute"}`
	req := httptest.NewRequest(http.MethodPut, "/api/v1/triggers/rule-1", bytes.NewBufferString(body))
	req.Header.Set("Authorization", "Bearer op-key-123")
	rr := httptest.NewRecorder()
	wrapped.ServeHTTP(rr, req)
	if rr.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for operator updating auto_execute trigger, got %d: %s", rr.Code, rr.Body.String())
	}
}

func TestHandleCreateAndUpdateTrigger_RejectInvalidCondition(t *testing.T) {
	s := &AdminServer{Triggers: triggers.NewStore(nil)}
	body := `{"name":"Bad Condition","event_pattern":"mission.failed","target_mission_id":"00000000-0000-0000-0000-000000000001","mode":"propose","condition":{"severity":{"op":"regex","value":".*"}}}`

	req := httptest.NewRequest(http.MethodPost, "/api/v1/triggers", bytes.NewBufferString(body))
	rr := httptest.NewRecorder()
	s.HandleCreateTrigger(rr, req)
	if rr.Code != http.StatusBadRequest || !strings.Contains(rr.Body.String(), "unsupported condition operator") {
		t.Fatalf("expected 400 unsupported operator on create, got %d: %s", rr.Code, rr.Body.String())
	}

	reqPut := httptest.NewRequest(http.MethodPut, "/api/v1/triggers/rule-1", bytes.NewBufferString(body))
	reqPut.SetPathValue("id", "rule-1")
	rrPut := httptest.NewRecorder()
	s.HandleUpdateTrigger(rrPut, reqPut)
	if rrPut.Code != http.StatusBadRequest || !strings.Contains(rrPut.Body.String(), "unsupported condition operator") {
		t.Fatalf("expected 400 unsupported operator on update, got %d: %s", rrPut.Code, rrPut.Body.String())
	}
}
