package cognitive

import (
	"net/url"
	"os"
	"strconv"
	"strings"
)

// NormalizeThinkingEffort maps string effort levels ("low", "medium", "high")
// and converts legacy Qwen3 boolean strings ("true"/"false") into gpt-oss effort levels.
func NormalizeThinkingEffort(raw string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case ThinkingEffortLow, "false", "off", "minimal":
		return ThinkingEffortLow, true
	case ThinkingEffortMedium, "true", "default", "standard":
		return ThinkingEffortMedium, true
	case ThinkingEffortHigh, "max", "deep":
		return ThinkingEffortHigh, true
	default:
		return "", false
	}
}

// ResolveThinkingEffort selects the gpt-oss:20b reasoning effort level:
// routine NATS routing defaults to "low"/"medium", while complex MCP planning
// and architecture loops use "high".
func ResolveThinkingEffort(profile, reqEffort, cfgEffort string, hasTools bool) string {
	if norm, ok := NormalizeThinkingEffort(reqEffort); ok {
		return norm
	}
	p := strings.ToLower(strings.TrimSpace(profile))
	switch p {
	case "architect":
		return ThinkingEffortHigh
	case "admin":
		if hasTools {
			return ThinkingEffortHigh
		}
		return ThinkingEffortMedium
	case "coder":
		if hasTools {
			return ThinkingEffortMedium
		}
		return ThinkingEffortLow
	case "sentry", "overseer", "embed":
		return ThinkingEffortLow
	case "chat", "":
		if hasTools {
			return ThinkingEffortMedium
		}
		return ThinkingEffortLow
	}
	if norm, ok := NormalizeThinkingEffort(cfgEffort); ok {
		return norm
	}
	if hasTools {
		return ThinkingEffortMedium
	}
	return ThinkingEffortLow
}

// parseKeepAliveValue converts "-1" or integer strings into JSON integers
// and preserves duration strings such as "30m". Empty defaults to -1 (pinned).
func parseKeepAliveValue(raw string) any {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		trimmed = strings.TrimSpace(os.Getenv("OLLAMA_KEEP_ALIVE"))
	}
	if trimmed == "" {
		return -1
	}
	if n, err := strconv.Atoi(trimmed); err == nil {
		return n
	}
	return trimmed
}

func resolveOllamaContextLength(configured int) int {
	if configured > 0 {
		return configured
	}
	if raw := strings.TrimSpace(os.Getenv("OLLAMA_CONTEXT_LENGTH")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			return n
		}
	}
	return DefaultOllamaContextLength
}

func normalizeOllamaBaseURL(endpoint string) string {
	raw := strings.TrimSpace(endpoint)
	if raw == "" {
		return "http://127.0.0.1:11434"
	}
	trimmed := strings.TrimRight(raw, "/")
	if strings.HasSuffix(trimmed, "/v1") {
		trimmed = strings.TrimSuffix(trimmed, "/v1")
	}
	if strings.HasSuffix(trimmed, "/api") {
		trimmed = strings.TrimSuffix(trimmed, "/api")
	}
	if parsed, err := url.Parse(trimmed); err == nil && parsed.Scheme != "" && parsed.Host != "" {
		return strings.TrimRight(trimmed, "/")
	}
	return trimmed
}

func buildOllamaNativeTools(tools []ToolDefinition) []map[string]any {
	if len(tools) == 0 {
		return nil
	}
	out := make([]map[string]any, 0, len(tools))
	for _, t := range tools {
		name := strings.TrimSpace(t.Name)
		if name == "" {
			continue
		}
		params := t.Parameters
		if len(params) == 0 {
			params = map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			}
		}
		out = append(out, map[string]any{
			"type": "function",
			"function": map[string]any{
				"name":        name,
				"description": strings.TrimSpace(t.Description),
				"parameters":  params,
			},
		})
	}
	return out
}
