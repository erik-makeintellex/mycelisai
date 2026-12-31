package cognitive

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestOllamaAdapter_InferStreamTokensThinkingAndToolCalls(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/chat" {
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/x-ndjson")
		fmt.Fprintln(w, `{"model":"gpt-oss:20b","message":{"role":"assistant","thinking":"checking tools"},"done":false}`)
		fmt.Fprintln(w, `{"model":"gpt-oss:20b","message":{"role":"assistant","content":"Hello "},"done":false}`)
		fmt.Fprintln(w, `{"model":"gpt-oss:20b","message":{"role":"assistant","content":"Soma!"},"done":false}`)
		fmt.Fprintln(w, `{"model":"gpt-oss:20b","message":{"role":"assistant","tool_calls":[{"function":{"name":"search_memory","arguments":{"query":"arch"}}}]},"done":false}`)
		fmt.Fprintln(w, `{"model":"gpt-oss:20b","message":{"role":"assistant","content":""},"done":true,"prompt_eval_count":12,"eval_count":8}`)
	}))
	t.Cleanup(srv.Close)

	adapter, err := NewOllamaAdapter(ProviderConfig{
		Type:     "ollama",
		Endpoint: srv.URL,
		ModelID:  "gpt-oss:20b",
	})
	if err != nil {
		t.Fatalf("NewOllamaAdapter: %v", err)
	}

	var chunks []StreamChunk
	resp, err := adapter.InferStream(context.Background(), "hello", InferOptions{}, func(c StreamChunk) error {
		chunks = append(chunks, c)
		return nil
	})
	if err != nil {
		t.Fatalf("InferStream: %v", err)
	}
	if resp.TokensUsed != 20 {
		t.Fatalf("expected 20 tokens, got %d", resp.TokensUsed)
	}
	if !strings.Contains(resp.Text, `"search_memory"`) {
		t.Fatalf("expected synthesized tool_call payload, got %s", resp.Text)
	}

	var sawThinking, sawToken, sawTool, sawDone bool
	for _, c := range chunks {
		switch c.Kind {
		case StreamEventThinking:
			sawThinking = true
		case StreamEventToken:
			sawToken = true
		case StreamEventToolCall:
			sawTool = c.ToolCall != nil && c.ToolCall.Name == "search_memory"
		case StreamEventDone:
			sawDone = c.Done
		}
	}
	if !sawThinking || !sawToken || !sawTool || !sawDone {
		t.Fatalf("missing stream events: thinking=%v token=%v tool=%v done=%v", sawThinking, sawToken, sawTool, sawDone)
	}
}

func TestOpenAIAdapter_InferStreamTokensAndToolCalls(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprintln(w, `data: {"id":"1","object":"chat.completion.chunk","model":"gpt-4o","choices":[{"index":0,"delta":{"content":"Working "}}]}`)
		fmt.Fprintln(w, "")
		fmt.Fprintln(w, `data: {"id":"1","object":"chat.completion.chunk","model":"gpt-4o","choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"id":"call_1","type":"function","function":{"name":"read_file","arguments":"{\"path\":"}}]}}]}`)
		fmt.Fprintln(w, "")
		fmt.Fprintln(w, `data: {"id":"1","object":"chat.completion.chunk","model":"gpt-4o","choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"function":{"arguments":"\"README.md\"}"}}]}}]}`)
		fmt.Fprintln(w, "")
		fmt.Fprintln(w, `data: [DONE]`)
		fmt.Fprintln(w, "")
	}))
	t.Cleanup(srv.Close)

	adapter, err := NewOpenAIAdapter(ProviderConfig{
		Type:     "openai_compatible",
		Endpoint: srv.URL,
		ModelID:  "gpt-4o",
		AuthKey:  "test",
	})
	if err != nil {
		t.Fatalf("NewOpenAIAdapter: %v", err)
	}

	var toolDetected string
	var tokens strings.Builder
	resp, err := adapter.InferStream(context.Background(), "inspect readme", InferOptions{}, func(c StreamChunk) error {
		if c.Kind == StreamEventToken {
			tokens.WriteString(c.Delta)
		}
		if c.Kind == StreamEventToolCall && c.ToolCall != nil {
			toolDetected = c.ToolCall.Name
		}
		return nil
	})
	if err != nil {
		t.Fatalf("OpenAI InferStream: %v", err)
	}
	if tokens.String() != "Working " {
		t.Fatalf("unexpected token stream: %q", tokens.String())
	}
	if toolDetected != "read_file" {
		t.Fatalf("expected toolDetected=read_file, got %q", toolDetected)
	}
	if !strings.Contains(resp.Text, `"README.md"`) {
		t.Fatalf("expected accumulated tool args in resp.Text, got %s", resp.Text)
	}
}

func TestRouter_InferStreamWithContract_EnforcesDisclosureBoundaryAndFallback(t *testing.T) {
	router := &Router{
		Config: &BrainConfig{
			Providers: map[string]ProviderConfig{
				"remote": {
					Type:         "openai",
					Location:     "remote",
					DataBoundary: DataBoundaryLeavesOrg,
					UsagePolicy:  UsagePolicyRequireApproval,
					ModelID:      "gpt-4o",
					Enabled:      true,
				},
				"local": {
					Type:         "mock",
					Location:     "local",
					DataBoundary: DataBoundaryLocalOnly,
					UsagePolicy:  UsagePolicyLocalFirst,
					ModelID:      "mock-local",
					Enabled:      true,
				},
			},
			Profiles: map[string]string{"chat": "local"},
		},
		Adapters: map[string]LLMProvider{
			"remote": &MockAdapter{},
			"local":  &MockAdapter{},
		},
	}

	// Restricted context to remote provider without authorization must fail closed BEFORE streaming.
	_, err := router.InferStreamWithContract(context.Background(), InferRequest{
		Profile:  "chat",
		Provider: "remote",
		Prompt:   "private financial report",
		Disclosure: &OutboundDisclosurePolicy{
			DataClassification:     ClassificationRestricted,
			ContainsPrivateContext: true,
			AuthorizedExternal:     false,
		},
	}, nil)
	if _, blocked := IsDisclosureBlocked(err); !blocked {
		t.Fatalf("expected DisclosureBlockedError on unauthorized remote stream, got %v", err)
	}

	// Local fallback streaming on non-streaming MockAdapter emits token + done chunks.
	var kinds []StreamEventKind
	resp, err := router.InferStreamWithContract(context.Background(), InferRequest{
		Profile: "chat",
		Prompt:  "hello local",
	}, func(c StreamChunk) error {
		kinds = append(kinds, c.Kind)
		return nil
	})
	if err != nil {
		t.Fatalf("local fallback stream failed: %v", err)
	}
	if resp == nil || resp.Text == "" {
		t.Fatalf("expected non-empty fallback response")
	}
	if len(kinds) < 2 || kinds[len(kinds)-1] != StreamEventDone {
		t.Fatalf("expected token + done stream chunks, got %v", kinds)
	}
}
