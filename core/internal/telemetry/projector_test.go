package telemetry

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/mycelis/core/pkg/protocol"
)

func TestProjector_NestingSemanticConventionsAndStrictRedaction(t *testing.T) {
	now := time.Now().UTC()
	proj := NewProjector(nil, 32)

	// 1. Root Soma mission.started -> root invoke_agent span.
	proj.HandleEvent(protocol.MissionEventEnvelope{
		ID:          "ev-root",
		RunID:       "run-otel-1",
		TenantID:    "tenant-a",
		EventType:   protocol.EventMissionStarted,
		Severity:    protocol.SeverityInfo,
		SourceAgent: "soma",
		EmittedAt:   now,
	})

	// 2. Council delegation -> child invoke_agent nested under Soma root span.
	proj.HandleEvent(protocol.MissionEventEnvelope{
		ID:          "ev-council",
		RunID:       "run-otel-1",
		TenantID:    "tenant-a",
		EventType:   protocol.EventAgentStarted,
		Severity:    protocol.SeverityInfo,
		SourceAgent: "council-architect",
		SourceTeam:  "council",
		EmittedAt:   now,
	})

	// 3. Chat step with usage tokens PLUS sensitive fields that MUST be redacted!
	proj.HandleEvent(protocol.MissionEventEnvelope{
		ID:          "ev-chat",
		RunID:       "run-otel-1",
		TenantID:    "tenant-a",
		EventType:   protocol.EventStepRecorded,
		Severity:    protocol.SeverityInfo,
		SourceAgent: "soma",
		Payload: map[string]any{
			"kind":             "llm",
			"provider":         "ollama",
			"model":            "gpt-oss:20b",
			"input_tokens":     1200,
			"output_tokens":    340,
			"reasoning_tokens": 180,
			"project_id":       "proj-123",
			// Sensitive payload data that MUST NEVER appear in OTel spans:
			"prompt":         "TOP_SECRET_USER_PROMPT",
			"memory_content": "PRIVATE_MEMORY_RECORD",
			"tool_output":    "RAW_TOOL_SECRET",
			"api_key":        "sk-live-secret",
		},
		EmittedAt: now,
	})

	// 4. MCP tool execution span.
	proj.HandleEvent(protocol.MissionEventEnvelope{
		ID:          "ev-tool",
		RunID:       "run-otel-1",
		TenantID:    "tenant-a",
		EventType:   protocol.EventToolCompleted,
		Severity:    protocol.SeverityInfo,
		SourceAgent: "council-architect",
		Payload: map[string]any{
			"mcp_server": "aetherrf",
			"tool_name":  "aetherrf_read_observations",
			"tool_args":  map[string]any{"secret_token": "DO_NOT_LEAK"},
		},
		EmittedAt: now,
	})

	// Cross-tenant query must return 0 spans!
	if leaked := proj.RecentSpans("tenant-b", "", 20); len(leaked) != 0 {
		t.Fatalf("expected 0 spans for tenant-b, got %d", len(leaked))
	}

	spans := proj.RecentSpans("tenant-a", "run-otel-1", 20)
	if len(spans) != 4 {
		t.Fatalf("expected 4 spans for tenant-a, got %d", len(spans))
	}

	byEvent := map[string]GenAISpan{}
	for _, sp := range spans {
		evID, _ := sp.Attributes[AttrMycelisEventID].(string)
		byEvent[evID] = sp
	}

	root := byEvent["ev-root"]
	council := byEvent["ev-council"]
	chat := byEvent["ev-chat"]
	tool := byEvent["ev-tool"]

	if root.ParentSpanID != "" {
		t.Fatalf("expected Soma root span to have empty ParentSpanID, got %q", root.ParentSpanID)
	}
	if council.ParentSpanID != root.SpanID || council.TraceID != root.TraceID {
		t.Fatalf("expected council invoke_agent nested under Soma root (%s), got parent=%s", root.SpanID, council.ParentSpanID)
	}
	if chat.Attributes[AttrGenAIOperationName] != "chat" ||
		chat.Attributes[AttrGenAIProviderName] != "ollama" ||
		chat.Attributes[AttrGenAIRequestModel] != "gpt-oss:20b" ||
		chat.Attributes[AttrGenAIUsageReasoningOutputTokens] != int64(180) {
		t.Fatalf("unexpected chat GenAI attributes: %+v", chat.Attributes)
	}
	if tool.Attributes[AttrGenAIOperationName] != "execute_tool" ||
		tool.Attributes[AttrMCPMethodName] != "tools/call:aetherrf/aetherrf_read_observations" {
		t.Fatalf("unexpected MCP tool span attributes: %+v", tool.Attributes)
	}

	// Verify ZERO sensitive fields leaked anywhere in serialized spans!
	rawJSON, _ := json.Marshal(spans)
	serialized := string(rawJSON)
	for _, forbidden := range []string{"TOP_SECRET_USER_PROMPT", "PRIVATE_MEMORY_RECORD", "RAW_TOOL_SECRET", "sk-live-secret", "DO_NOT_LEAK"} {
		if strings.Contains(serialized, forbidden) {
			t.Fatalf("sensitive payload %q leaked into OTel span JSON: %s", forbidden, serialized)
		}
	}
}

func TestOTLPHTTPExporter_PostsStandardResourceSpans(t *testing.T) {
	var receivedBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/traces" || r.Method != http.MethodPost {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		b, _ := io.ReadAll(r.Body)
		receivedBody = string(b)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	exp := &OTLPHTTPExporter{Endpoint: srv.URL, ServiceName: "mycelis-test", Client: srv.Client()}
	proj := NewProjector(exp, 8)
	span := proj.ProjectEvent(protocol.MissionEventEnvelope{
		ID:          "ev-otlp",
		RunID:       "run-otlp",
		TenantID:    "default",
		EventType:   protocol.EventStepRecorded,
		SourceAgent: "soma",
		Payload:     map[string]any{"kind": "llm", "provider": "ollama", "model": "gpt-oss:20b", "input_tokens": 50, "prompt": "NEVER_EXPORT"},
		EmittedAt:   time.Now().UTC(),
	})
	if err := exp.Export(context.Background(), span); err != nil {
		t.Fatalf("OTLP export failed: %v", err)
	}
	if !strings.Contains(receivedBody, `"resourceSpans"`) || !strings.Contains(receivedBody, `"gen_ai.operation.name"`) {
		t.Fatalf("unexpected OTLP body: %s", receivedBody)
	}
	if strings.Contains(receivedBody, "NEVER_EXPORT") {
		t.Fatalf("raw prompt leaked into OTLP export payload")
	}
}
