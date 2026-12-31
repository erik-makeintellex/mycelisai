package server

import (
	"net/http"
	"strings"
	"testing"

	"github.com/mycelis/core/internal/cognitive"
)

func TestHandleChatStream_StreamsSSEFramesAndBlocksUnauthorizedRemote(t *testing.T) {
	s := newTestServer()
	s.Cognitive = &cognitive.Router{
		Config: &cognitive.BrainConfig{
			Providers: map[string]cognitive.ProviderConfig{
				"local": {
					Type:         "mock",
					Location:     "local",
					DataBoundary: cognitive.DataBoundaryLocalOnly,
					UsagePolicy:  cognitive.UsagePolicyLocalFirst,
					ModelID:      "mock-local",
					Enabled:      true,
				},
				"remote": {
					Type:         "openai",
					Location:     "remote",
					DataBoundary: cognitive.DataBoundaryLeavesOrg,
					UsagePolicy:  cognitive.UsagePolicyRequireApproval,
					ModelID:      "gpt-4o",
					Enabled:      true,
				},
			},
			Profiles: map[string]string{"chat": "local"},
		},
		Adapters: map[string]cognitive.LLMProvider{
			"local":  &cognitive.MockAdapter{},
			"remote": &cognitive.MockAdapter{},
		},
	}

	// 1. Authorized local streaming returns text/event-stream with token + done events.
	rr := doRequest(t, http.HandlerFunc(s.HandleChatStream), http.MethodPost, "/api/v1/chat/stream", `{"prompt":"hello stream"}`)
	assertStatus(t, rr, http.StatusOK)
	if ct := rr.Header().Get("Content-Type"); !strings.Contains(ct, "text/event-stream") {
		t.Fatalf("expected text/event-stream, got %q", ct)
	}
	body := rr.Body.String()
	if !strings.Contains(body, "event: token") || !strings.Contains(body, "event: done") {
		t.Fatalf("expected token and done SSE events, got: %s", body)
	}

	// 2. Unauthorized remote streaming fails closed with 403 Forbidden BEFORE sending SSE headers.
	rrBlocked := doRequest(t, http.HandlerFunc(s.HandleChatStream), http.MethodPost, "/api/v1/chat/stream", `{"provider":"remote","prompt":"private context"}`)
	assertStatus(t, rrBlocked, http.StatusForbidden)
}
