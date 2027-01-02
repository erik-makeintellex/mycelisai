package telemetry

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

// OTLPHTTPExporter ships GenAISpan records to a standard OpenTelemetry
// OTLP/HTTP JSON endpoint (`POST <endpoint>/v1/traces`).
type OTLPHTTPExporter struct {
	Endpoint    string
	ServiceName string
	Client      *http.Client
}

// NewOTLPHTTPExporterFromEnv creates an exporter when OTEL_EXPORTER_OTLP_ENDPOINT
// is configured; returns nil when telemetry export is disabled.
func NewOTLPHTTPExporterFromEnv() *OTLPHTTPExporter {
	endpoint := strings.TrimRight(strings.TrimSpace(os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT")), "/")
	if endpoint == "" {
		return nil
	}
	service := strings.TrimSpace(os.Getenv("OTEL_SERVICE_NAME"))
	if service == "" {
		service = "mycelis-core"
	}
	return &OTLPHTTPExporter{
		Endpoint:    endpoint,
		ServiceName: service,
		Client:      &http.Client{Timeout: 5 * time.Second},
	}
}

// Export marshals span into the standard OTLP/HTTP JSON ExportTraceServiceRequest
// schema and POSTs it to <Endpoint>/v1/traces.
func (e *OTLPHTTPExporter) Export(ctx context.Context, span GenAISpan) error {
	if e == nil || strings.TrimSpace(e.Endpoint) == "" {
		return nil
	}
	payload := MarshalOTLPJSON(e.ServiceName, []GenAISpan{span})
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	target := strings.TrimRight(e.Endpoint, "/")
	if !strings.HasSuffix(target, "/v1/traces") {
		target += "/v1/traces"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	client := e.Client
	if client == nil {
		client = &http.Client{Timeout: 5 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("otlp export HTTP %d", resp.StatusCode)
	}
	return nil
}

// MarshalOTLPJSON encodes GenAISpans into standard OTLP JSON resourceSpans.
func MarshalOTLPJSON(serviceName string, spans []GenAISpan) map[string]any {
	if strings.TrimSpace(serviceName) == "" {
		serviceName = "mycelis-core"
	}
	otlpSpans := make([]map[string]any, 0, len(spans))
	for _, sp := range spans {
		entry := map[string]any{
			"traceId":           sp.TraceID,
			"spanId":            sp.SpanID,
			"name":              sp.Name,
			"kind":              otlpKindInt(sp.Kind),
			"startTimeUnixNano": fmt.Sprintf("%d", sp.StartTime.UnixNano()),
			"endTimeUnixNano":   fmt.Sprintf("%d", sp.EndTime.UnixNano()),
			"attributes":        encodeOTLPAttributes(sp.Attributes),
			"status":            map[string]any{"code": otlpStatusInt(sp.StatusCode)},
		}
		if sp.ParentSpanID != "" {
			entry["parentSpanId"] = sp.ParentSpanID
		}
		otlpSpans = append(otlpSpans, entry)
	}

	return map[string]any{
		"resourceSpans": []map[string]any{{
			"resource": map[string]any{
				"attributes": []map[string]any{
					{"key": "service.name", "value": map[string]any{"stringValue": serviceName}},
				},
			},
			"scopeSpans": []map[string]any{{
				"scope": map[string]any{
					"name":    "github.com/mycelis/core/internal/telemetry",
					"version": "1.0.0",
				},
				"spans": otlpSpans,
			}},
		}},
	}
}

func encodeOTLPAttributes(attrs map[string]any) []map[string]any {
	out := make([]map[string]any, 0, len(attrs))
	for k, v := range attrs {
		switch typed := v.(type) {
		case string:
			out = append(out, map[string]any{"key": k, "value": map[string]any{"stringValue": typed}})
		case int64:
			out = append(out, map[string]any{"key": k, "value": map[string]any{"intValue": fmt.Sprintf("%d", typed)}})
		case int:
			out = append(out, map[string]any{"key": k, "value": map[string]any{"intValue": fmt.Sprintf("%d", typed)}})
		case bool:
			out = append(out, map[string]any{"key": k, "value": map[string]any{"boolValue": typed}})
		}
	}
	return out
}

func otlpKindInt(kind string) int {
	switch strings.ToUpper(strings.TrimSpace(kind)) {
	case "SERVER":
		return 2
	case "CLIENT":
		return 3
	default:
		return 1 // INTERNAL
	}
}

func otlpStatusInt(code string) int {
	if strings.EqualFold(strings.TrimSpace(code), "ERROR") {
		return 2
	}
	return 1 // OK
}
