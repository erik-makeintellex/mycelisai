package cognitive

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// OllamaAdapter talks directly to Ollama's native /api/chat, /api/embed, and /api/tags
// endpoints so gpt-oss:20b receives string thinking effort levels ("low"|"medium"|"high"),
// pinned keep_alive (-1 / "30m"), num_ctx budgeting, and native Harmony tool schemas.
type OllamaAdapter struct {
	client         *http.Client
	baseURL        string
	model          string
	keepAlive      any
	contextLength  int
	thinkingEffort string
}

var (
	_ LLMProvider   = (*OllamaAdapter)(nil)
	_ EmbedProvider = (*OllamaAdapter)(nil)
)

// NewOllamaAdapter constructs a native Ollama /api/chat adapter from ProviderConfig.
func NewOllamaAdapter(config ProviderConfig) (*OllamaAdapter, error) {
	model := strings.TrimSpace(config.ModelID)
	if model == "" {
		model = "gpt-oss:20b"
	}
	effort, _ := NormalizeThinkingEffort(config.ThinkingEffort)
	return &OllamaAdapter{
		client:         &http.Client{Timeout: 180 * time.Second},
		baseURL:        normalizeOllamaBaseURL(config.Endpoint),
		model:          model,
		keepAlive:      parseKeepAliveValue(config.KeepAlive),
		contextLength:  resolveOllamaContextLength(config.ContextLength),
		thinkingEffort: effort,
	}, nil
}

type ollamaChatRequest struct {
	Model     string           `json:"model"`
	Messages  []ChatMessage    `json:"messages"`
	Stream    bool             `json:"stream"`
	Think     string           `json:"think,omitempty"`
	KeepAlive any              `json:"keep_alive"`
	Options   map[string]any   `json:"options,omitempty"`
	Tools     []map[string]any `json:"tools,omitempty"`
}

type ollamaToolCall struct {
	Function struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	} `json:"function"`
}

type ollamaChatResponse struct {
	Model   string `json:"model"`
	Message struct {
		Role      string           `json:"role"`
		Content   string           `json:"content"`
		Thinking  string           `json:"thinking,omitempty"`
		ToolCalls []ollamaToolCall `json:"tool_calls,omitempty"`
	} `json:"message"`
	PromptEvalCount int    `json:"prompt_eval_count"`
	EvalCount       int    `json:"eval_count"`
	Error           string `json:"error,omitempty"`
}

// Infer executes a native Ollama /api/chat turn with string effort level, keep_alive,
// num_ctx option, and native Harmony tools when provided.
func (a *OllamaAdapter) Infer(ctx context.Context, prompt string, opts InferOptions) (*InferResponse, error) {
	messages := opts.Messages
	if len(messages) == 0 {
		messages = []ChatMessage{{Role: "user", Content: prompt}}
	}

	effort := ResolveThinkingEffort("", opts.ThinkingEffort, a.thinkingEffort, len(opts.Tools) > 0)
	options := map[string]any{
		"num_ctx": a.contextLength,
	}
	if opts.Temperature > 0 {
		options["temperature"] = opts.Temperature
	}
	if opts.MaxTokens > 0 {
		options["num_predict"] = opts.MaxTokens
	}
	if len(opts.Stop) > 0 {
		options["stop"] = opts.Stop
	}

	reqBody := ollamaChatRequest{
		Model:     a.model,
		Messages:  messages,
		Stream:    false,
		Think:     effort,
		KeepAlive: a.keepAlive,
		Options:   options,
		Tools:     buildOllamaNativeTools(opts.Tools),
	}

	resp, err := a.postChat(ctx, reqBody)
	if err != nil && isModelNotFoundError(err) {
		if fallback := a.resolveAvailableFallbackModel(ctx); fallback != "" && fallback != a.model {
			a.model = fallback
			reqBody.Model = fallback
			resp, err = a.postChat(ctx, reqBody)
		}
	}
	if err != nil {
		return nil, fmt.Errorf("ollama inference failed: %w", err)
	}

	text := normalizeOllamaMessage(resp)
	return &InferResponse{
		Text:       text,
		ModelUsed:  a.model,
		Provider:   "ollama",
		TokensUsed: resp.PromptEvalCount + resp.EvalCount,
	}, nil
}

func (a *OllamaAdapter) postChat(ctx context.Context, payload ollamaChatRequest) (*ollamaChatResponse, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.baseURL+"/api/chat", bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	res, err := a.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	var parsed ollamaChatResponse
	_ = json.Unmarshal(body, &parsed)
	if res.StatusCode >= 400 {
		if parsed.Error != "" {
			return nil, fmt.Errorf("HTTP %d: %s", res.StatusCode, parsed.Error)
		}
		return nil, fmt.Errorf("HTTP %d: %s", res.StatusCode, strings.TrimSpace(string(body)))
	}
	if parsed.Error != "" {
		return nil, fmt.Errorf("%s", parsed.Error)
	}
	return &parsed, nil
}

func normalizeOllamaMessage(resp *ollamaChatResponse) string {
	if resp == nil {
		return ""
	}
	if len(resp.Message.ToolCalls) > 0 {
		tc := resp.Message.ToolCalls[0]
		if payload, ok := synthesizeToolCallPayload(tc.Function.Name, string(tc.Function.Arguments)); ok {
			return payload
		}
	}
	return resp.Message.Content
}

// Embed generates vector embeddings via Ollama's /api/embed endpoint (with /api/embeddings fallback).
func (a *OllamaAdapter) Embed(ctx context.Context, text string, model string) ([]float64, error) {
	if strings.TrimSpace(model) == "" {
		model = DefaultEmbedModel
	}
	body, err := json.Marshal(map[string]any{
		"model": model,
		"input": text,
	})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.baseURL+"/api/embed", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := a.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("ollama embed failed: %w", err)
	}
	defer res.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	if res.StatusCode >= 400 {
		return nil, fmt.Errorf("ollama embed HTTP %d: %s", res.StatusCode, strings.TrimSpace(string(raw)))
	}
	var parsed struct {
		Embeddings [][]float64 `json:"embeddings"`
		Embedding  []float64   `json:"embedding"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, fmt.Errorf("decode ollama embed: %w", err)
	}
	if len(parsed.Embeddings) > 0 && len(parsed.Embeddings[0]) > 0 {
		return parsed.Embeddings[0], nil
	}
	if len(parsed.Embedding) > 0 {
		return parsed.Embedding, nil
	}
	return nil, fmt.Errorf("no embedding returned by ollama")
}

// Probe verifies Ollama reachability via GET /api/tags.
func (a *OllamaAdapter) Probe(ctx context.Context) (bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.baseURL+"/api/tags", nil)
	if err != nil {
		return false, err
	}
	res, err := a.client.Do(req)
	if err != nil {
		return false, err
	}
	defer res.Body.Close()
	if res.StatusCode >= 400 {
		return false, fmt.Errorf("ollama /api/tags returned HTTP %d", res.StatusCode)
	}
	return true, nil
}

func (a *OllamaAdapter) resolveAvailableFallbackModel(ctx context.Context) string {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.baseURL+"/api/tags", nil)
	if err != nil {
		return ""
	}
	res, err := a.client.Do(req)
	if err != nil {
		return ""
	}
	defer res.Body.Close()
	var payload struct {
		Models []struct {
			Name string `json:"name"`
		} `json:"models"`
	}
	if err := json.NewDecoder(res.Body).Decode(&payload); err != nil {
		return ""
	}
	preferredPrefixes := []string{"gpt-oss:20b", "gpt-oss", "qwen3", "qwen2.5-coder:7b-instruct", "qwen2.5-coder", "llama3"}
	for _, prefix := range preferredPrefixes {
		for _, m := range payload.Models {
			id := strings.TrimSpace(m.Name)
			if strings.HasPrefix(strings.ToLower(id), prefix) {
				return id
			}
		}
	}
	for _, m := range payload.Models {
		id := strings.TrimSpace(m.Name)
		lower := strings.ToLower(id)
		if id != "" && !strings.Contains(lower, "embed") && !strings.Contains(lower, "llava") {
			return id
		}
	}
	return ""
}
