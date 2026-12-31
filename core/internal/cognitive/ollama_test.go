package cognitive

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestResolveThinkingEffort_RoutesRoutineLowAndPlanningHigh(t *testing.T) {
	if got := ResolveThinkingEffort("chat", "", "", false); got != ThinkingEffortLow {
		t.Fatalf("routine chat = %q, want low", got)
	}
	if got := ResolveThinkingEffort("sentry", "", "", false); got != ThinkingEffortLow {
		t.Fatalf("sentry = %q, want low", got)
	}
	if got := ResolveThinkingEffort("chat", "", "", true); got != ThinkingEffortMedium {
		t.Fatalf("chat with tools = %q, want medium", got)
	}
	if got := ResolveThinkingEffort("admin", "", "", true); got != ThinkingEffortHigh {
		t.Fatalf("admin MCP planning loop = %q, want high", got)
	}
	if got := ResolveThinkingEffort("architect", "", "", false); got != ThinkingEffortHigh {
		t.Fatalf("architect = %q, want high", got)
	}
	// Legacy Qwen3 boolean strings normalize cleanly to gpt-oss string effort levels.
	if got := ResolveThinkingEffort("chat", "true", "", false); got != ThinkingEffortMedium {
		t.Fatalf("legacy true = %q, want medium", got)
	}
	if got := ResolveThinkingEffort("architect", "false", "", true); got != ThinkingEffortLow {
		t.Fatalf("legacy false = %q, want low", got)
	}
}

func TestOllamaAdapter_NativeChatEffortKeepAliveNumCtxAndHarmonyTools(t *testing.T) {
	var capturedPath string
	var capturedPayload map[string]any

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		if r.URL.Path != "/api/chat" {
			http.NotFound(w, r)
			return
		}
		if err := json.NewDecoder(r.Body).Decode(&capturedPayload); err != nil {
			t.Fatalf("decode payload: %v", err)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"model": "gpt-oss:20b",
			"message": map[string]any{
				"role":    "assistant",
				"content": "",
				"tool_calls": []map[string]any{
					{
						"function": map[string]any{
							"name":      "list_available_tools",
							"arguments": map[string]any{"scope": "mcp"},
						},
					},
				},
			},
			"prompt_eval_count": 120,
			"eval_count":        28,
		})
	}))
	defer srv.Close()

	adapter, err := NewOllamaAdapter(ProviderConfig{
		Type:           "ollama",
		Endpoint:       srv.URL + "/v1", // verifies /v1 normalization to native /api/chat
		ModelID:        "gpt-oss:20b",
		KeepAlive:      "-1",
		ContextLength:  16384,
		ThinkingEffort: ThinkingEffortMedium,
	})
	if err != nil {
		t.Fatalf("NewOllamaAdapter: %v", err)
	}

	resp, err := adapter.Infer(context.Background(), "", InferOptions{
		Temperature:    0.7,
		MaxTokens:      2048,
		ThinkingEffort: ThinkingEffortHigh,
		Messages:       []ChatMessage{{Role: "user", Content: "Inspect MCP tools"}},
		Tools: []ToolDefinition{{
			Name:        "list_available_tools",
			Description: "List installed internal and MCP tools.",
			Parameters: map[string]any{
				"type":       "object",
				"properties": map[string]any{"scope": map[string]any{"type": "string"}},
			},
		}},
	})
	if err != nil {
		t.Fatalf("Infer: %v", err)
	}

	if capturedPath != "/api/chat" {
		t.Fatalf("path = %q, want /api/chat", capturedPath)
	}
	if capturedPayload["model"] != "gpt-oss:20b" {
		t.Fatalf("model = %v, want gpt-oss:20b", capturedPayload["model"])
	}
	if think, ok := capturedPayload["think"].(string); !ok || think != "high" {
		t.Fatalf("think = %#v (%T), want string \"high\"", capturedPayload["think"], capturedPayload["think"])
	}
	if ka, ok := capturedPayload["keep_alive"].(float64); !ok || int(ka) != -1 {
		t.Fatalf("keep_alive = %#v, want -1", capturedPayload["keep_alive"])
	}
	optsMap, _ := capturedPayload["options"].(map[string]any)
	if int(optsMap["num_ctx"].(float64)) != 16384 {
		t.Fatalf("options.num_ctx = %v, want 16384", optsMap["num_ctx"])
	}
	toolsArr, _ := capturedPayload["tools"].([]any)
	if len(toolsArr) != 1 {
		t.Fatalf("expected 1 native Harmony tool, got %#v", capturedPayload["tools"])
	}
	if !strings.Contains(resp.Text, `"tool_call"`) || !strings.Contains(resp.Text, `"list_available_tools"`) || !strings.Contains(resp.Text, `"mcp"`) {
		t.Fatalf("expected normalized tool_call JSON from Harmony response, got %q", resp.Text)
	}
	if resp.TokensUsed != 148 || resp.Provider != "ollama" {
		t.Fatalf("unexpected response metadata: %+v", resp)
	}
}

func TestOllamaAdapter_KeepAliveDurationAndEmbedAndProbe(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/tags":
			_ = json.NewEncoder(w).Encode(map[string]any{"models": []map[string]any{{"name": "gpt-oss:20b"}}})
		case "/api/embed":
			_ = json.NewEncoder(w).Encode(map[string]any{"embeddings": [][]float64{{0.1, 0.2, 0.3}}})
		case "/api/chat":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body["keep_alive"] != "30m" {
				t.Errorf("keep_alive = %#v, want \"30m\"", body["keep_alive"])
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"model":   "gpt-oss:20b",
				"message": map[string]any{"role": "assistant", "content": "OK"},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	adapter, err := NewOllamaAdapter(ProviderConfig{
		Type:      "ollama",
		Endpoint:  srv.URL,
		ModelID:   "gpt-oss:20b",
		KeepAlive: "30m",
	})
	if err != nil {
		t.Fatalf("NewOllamaAdapter: %v", err)
	}

	if ok, err := adapter.Probe(context.Background()); err != nil || !ok {
		t.Fatalf("Probe: ok=%v err=%v", ok, err)
	}
	vec, err := adapter.Embed(context.Background(), "hello", "")
	if err != nil || len(vec) != 3 {
		t.Fatalf("Embed: vec=%v err=%v", vec, err)
	}
	resp, err := adapter.Infer(context.Background(), "ping", InferOptions{ThinkingEffort: ThinkingEffortLow})
	if err != nil || resp.Text != "OK" {
		t.Fatalf("Infer: resp=%+v err=%v", resp, err)
	}
}
