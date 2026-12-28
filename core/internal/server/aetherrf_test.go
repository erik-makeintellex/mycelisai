package server

import (
	"net/http"
	"strings"
	"testing"

	"github.com/mycelis/core/internal/aetherrf"
)

func TestAetherRFHTTPStatusUnconfiguredAndEventState(t *testing.T) {
	s := newTestServer()
	s.AetherRF = aetherrf.NewService(aetherrf.Config{}, nil, nil, nil)
	mux := setupMux(t, "GET /api/v1/aetherrf/status", s.HandleAetherRFStatus)
	mux.HandleFunc("GET /api/v1/aetherrf/events/state", s.HandleAetherRFEventState)
	mux.HandleFunc("POST /api/v1/aetherrf/ask", s.HandleAetherRFAsk)

	rr := doRequest(t, mux, http.MethodGet, "/api/v1/aetherrf/status", "")
	assertStatus(t, rr, http.StatusOK)
	if !strings.Contains(rr.Body.String(), `"configured":false`) || !strings.Contains(rr.Body.String(), `"receive_only":true`) {
		t.Fatalf("unexpected unconfigured status payload: %s", rr.Body.String())
	}

	rrEvents := doRequest(t, mux, http.MethodGet, "/api/v1/aetherrf/events/state", "")
	assertStatus(t, rrEvents, http.StatusOK)
	if !strings.Contains(rrEvents.Body.String(), `"gaps_recorded":0`) {
		t.Fatalf("unexpected events state payload: %s", rrEvents.Body.String())
	}

	rrAsk := doRequest(t, mux, http.MethodPost, "/api/v1/aetherrf/ask", `{"question":"Status?"}`)
	assertStatus(t, rrAsk, http.StatusServiceUnavailable)
}
