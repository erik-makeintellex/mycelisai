package cognitive

import (
	"context"
	"fmt"
	"strings"
)

// StreamEventKind classifies incremental events emitted by the Streaming Cognitive Router.
type StreamEventKind string

const (
	StreamEventToken      StreamEventKind = "token"
	StreamEventThinking   StreamEventKind = "thinking"
	StreamEventToolCall   StreamEventKind = "tool_call"
	StreamEventToolStatus StreamEventKind = "tool_status"
	StreamEventDone       StreamEventKind = "done"
	StreamEventError      StreamEventKind = "error"
)

// StreamToolCall captures a tool call detected mid-stream before full turn completion.
type StreamToolCall struct {
	Index        int            `json:"index"`
	Name         string         `json:"name"`
	Arguments    map[string]any `json:"arguments,omitempty"`
	RawArguments string         `json:"raw_arguments,omitempty"`
}

// StreamChunk is a single incremental SSE / callback frame emitted during streaming inference.
type StreamChunk struct {
	Kind          StreamEventKind `json:"kind"`
	Delta         string          `json:"delta,omitempty"`
	ThinkingDelta string          `json:"thinking_delta,omitempty"`
	ToolCall      *StreamToolCall `json:"tool_call,omitempty"`
	Provider      string          `json:"provider,omitempty"`
	ModelUsed     string          `json:"model_used,omitempty"`
	TokensUsed    int             `json:"tokens_used,omitempty"`
	Done          bool            `json:"done,omitempty"`
	Error         string          `json:"error,omitempty"`
}

// StreamCallback receives each incremental StreamChunk. Returning an error cancels streaming.
type StreamCallback func(chunk StreamChunk) error

// StreamingLLMProvider is implemented by adapters supporting incremental token and
// mid-stream tool-call streaming (Ollama, OpenAI/vLLM, etc.).
type StreamingLLMProvider interface {
	LLMProvider
	InferStream(ctx context.Context, prompt string, opts InferOptions, onChunk StreamCallback) (*InferResponse, error)
}

// InferStreamWithContract executes streaming inference against the resolved provider
// while enforcing the exact same fail-closed Outbound Disclosure Guard as InferWithContract.
// Adapters that do not natively stream fall back transparently to Infer + synthetic chunks.
func (r *Router) InferStreamWithContract(ctx context.Context, req InferRequest, onChunk StreamCallback) (*InferResponse, error) {
	resolution := r.resolveExecutionProvider(req.Profile, req.Provider)
	if !resolution.Available {
		return nil, fmt.Errorf("%s", resolution.Summary)
	}
	providerID := resolution.ProviderID

	adapter, ok := r.Adapters[providerID]
	if !ok {
		return nil, fmt.Errorf("provider '%s' is not initialized at runtime", providerID)
	}
	if err := r.evaluateOutboundDisclosure(providerID, req); err != nil {
		return nil, err
	}

	providerCfg := NormalizeProviderTokenDefaults(r.Config.Providers[providerID])
	opts := InferOptions{
		Temperature:    0.7,
		MaxTokens:      providerCfg.MaxOutputTokens,
		Messages:       req.Messages,
		ThinkingEffort: ResolveThinkingEffort(req.Profile, req.ThinkingEffort, providerCfg.ThinkingEffort, len(req.Tools) > 0),
		Tools:          req.Tools,
	}

	emit := func(chunk StreamChunk) error {
		if onChunk == nil {
			return nil
		}
		if chunk.Provider == "" {
			chunk.Provider = providerID
		}
		return onChunk(chunk)
	}

	if streamer, ok := adapter.(StreamingLLMProvider); ok {
		resp, err := streamer.InferStream(ctx, req.Prompt, opts, emit)
		if err != nil {
			_ = emit(StreamChunk{Kind: StreamEventError, Error: err.Error(), Done: true})
			return nil, err
		}
		if resp != nil {
			if resp.Provider == "" {
				resp.Provider = providerID
			}
			r.recordResponseTokens(resp)
		}
		return resp, nil
	}

	// Graceful fallback for non-streaming adapters (Anthropic/Google/Mock):
	resp, err := adapter.Infer(ctx, req.Prompt, opts)
	if err != nil {
		_ = emit(StreamChunk{Kind: StreamEventError, Error: err.Error(), Done: true})
		return nil, err
	}
	if resp == nil {
		return nil, fmt.Errorf("provider '%s' returned empty response", providerID)
	}
	if resp.Provider == "" {
		resp.Provider = providerID
	}
	r.recordResponseTokens(resp)

	if strings.TrimSpace(resp.Text) != "" {
		if cbErr := emit(StreamChunk{
			Kind:      StreamEventToken,
			Delta:     resp.Text,
			Provider:  resp.Provider,
			ModelUsed: resp.ModelUsed,
		}); cbErr != nil {
			return nil, cbErr
		}
	}
	if cbErr := emit(StreamChunk{
		Kind:       StreamEventDone,
		Provider:   resp.Provider,
		ModelUsed:  resp.ModelUsed,
		TokensUsed: resp.TokensUsed,
		Done:       true,
	}); cbErr != nil {
		return nil, cbErr
	}
	return resp, nil
}
