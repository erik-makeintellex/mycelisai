// Package telemetry projects Mycelis mission_events onto OpenTelemetry GenAI
// semantic convention spans without exporting raw prompts, private memory,
// conversation contents, or tool payloads by default.
package telemetry

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// Canonical OpenTelemetry GenAI Semantic Convention attribute keys.
const (
	AttrGenAIOperationName              = "gen_ai.operation.name"
	AttrGenAIProviderName               = "gen_ai.provider.name"
	AttrGenAIRequestModel               = "gen_ai.request.model"
	AttrGenAIUsageInputTokens           = "gen_ai.usage.input_tokens"
	AttrGenAIUsageOutputTokens          = "gen_ai.usage.output_tokens"
	AttrGenAIUsageReasoningOutputTokens = "gen_ai.usage.reasoning.output_tokens"
	AttrGenAIAgentName                  = "gen_ai.agent.name"
	AttrGenAIToolName                   = "gen_ai.tool.name"
	AttrMCPMethodName                   = "mcp.method.name"

	// Governed Mycelis drill-down link attributes (references only, no content).
	AttrMycelisEventID    = "mycelis.event_id"
	AttrMycelisRunID      = "mycelis.run_id"
	AttrMycelisTenantID   = "mycelis.tenant_id"
	AttrMycelisProjectID  = "mycelis.project_id"
	AttrMycelisSourceTeam = "mycelis.source_team"
	AttrMycelisEventType  = "mycelis.event_type"
)

// GenAISpan is an OpenTelemetry GenAI semantic convention span projected from a
// persisted MissionEventEnvelope.
type GenAISpan struct {
	TraceID      string         `json:"trace_id"`
	SpanID       string         `json:"span_id"`
	ParentSpanID string         `json:"parent_span_id,omitempty"`
	Name         string         `json:"name"`
	Kind         string         `json:"kind"` // INTERNAL | CLIENT | SERVER
	StartTime    time.Time      `json:"start_time"`
	EndTime      time.Time      `json:"end_time"`
	StatusCode   string         `json:"status_code"` // OK | ERROR
	Attributes   map[string]any `json:"attributes"`
}

// SpanExporter delivers projected GenAI spans to an OTLP collector or test sink.
type SpanExporter interface {
	Export(ctx context.Context, span GenAISpan) error
}

// SanitizePayloadAttributes extracts ONLY allowlisted non-sensitive telemetry
// metadata from a MissionEventEnvelope payload. Raw prompts, messages, memory
// contents, conversation transcripts, tool inputs/outputs, and credentials are
// strictly excluded by default.
func SanitizePayloadAttributes(payload map[string]any) map[string]any {
	out := make(map[string]any)
	if len(payload) == 0 {
		return out
	}

	if v := firstString(payload, "provider", "provider_id", "gen_ai.provider.name"); v != "" {
		out[AttrGenAIProviderName] = v
	}
	if v := firstString(payload, "model", "model_used", "gen_ai.request.model"); v != "" {
		out[AttrGenAIRequestModel] = v
	}
	if v := firstString(payload, "tool", "tool_name", "gen_ai.tool.name"); v != "" {
		out[AttrGenAIToolName] = v
	}
	if v := firstString(payload, "mcp_method", "mcp.method.name"); v != "" {
		out[AttrMCPMethodName] = v
	} else if server := firstString(payload, "mcp_server"); server != "" {
		if tool := firstString(payload, "tool", "tool_name"); tool != "" {
			out[AttrMCPMethodName] = fmt.Sprintf("tools/call:%s/%s", server, tool)
		} else {
			out[AttrMCPMethodName] = "tools/call:" + server
		}
	}
	if v := firstString(payload, "project_id", "mycelis.project_id"); v != "" {
		out[AttrMycelisProjectID] = v
	}
	if n, ok := firstInt64(payload, "input_tokens", "prompt_tokens", "gen_ai.usage.input_tokens"); ok {
		out[AttrGenAIUsageInputTokens] = n
	}
	if n, ok := firstInt64(payload, "output_tokens", "completion_tokens", "gen_ai.usage.output_tokens"); ok {
		out[AttrGenAIUsageOutputTokens] = n
	}
	if n, ok := firstInt64(payload, "reasoning_tokens", "reasoning_output_tokens", "gen_ai.usage.reasoning.output_tokens"); ok {
		out[AttrGenAIUsageReasoningOutputTokens] = n
	}
	return out
}

func firstString(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if raw, ok := m[k]; ok && raw != nil {
			if s, ok := raw.(string); ok && strings.TrimSpace(s) != "" {
				return strings.TrimSpace(s)
			}
		}
	}
	return ""
}

func firstInt64(m map[string]any, keys ...string) (int64, bool) {
	for _, k := range keys {
		raw, ok := m[k]
		if !ok || raw == nil {
			continue
		}
		switch v := raw.(type) {
		case int:
			return int64(v), true
		case int64:
			return v, true
		case float64:
			return int64(v), true
		}
	}
	return 0, false
}
