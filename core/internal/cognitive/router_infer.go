package cognitive

import (
	"context"
	"fmt"
)

// InferWithContract executes the request against the configured profile/provider.
func (r *Router) InferWithContract(ctx context.Context, req InferRequest) (*InferResponse, error) {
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

	resp, err := adapter.Infer(ctx, req.Prompt, opts)
	if err == nil && resp != nil {
		r.recordResponseTokens(resp)
		return resp, nil
	}
	if err != nil {
		return r.recoverAndRetryInfer(ctx, providerID, adapter, req, opts, err)
	}
	return resp, nil
}

// recordResponseTokens updates telemetry counters using provider usage or a conservative estimate.
func (r *Router) recordResponseTokens(resp *InferResponse) {
	tokens := resp.TokensUsed
	if tokens == 0 && resp.Text != "" {
		tokens = len(resp.Text) / 4
		if tokens < 1 {
			tokens = 1
		}
	}
	r.RecordTokens(tokens)
}

// Deprecated: Infer is an alias for InferWithContract.
func (r *Router) Infer(req InferRequest) (*InferResponse, error) {
	return r.InferWithContract(context.Background(), req)
}

// Embed generates a text embedding vector using the first available EmbedProvider.
// Resolution order: "embed" profile -> enabled "ollama" -> enabled adapters -> fallback adapter.
func (r *Router) Embed(ctx context.Context, text string, model string) ([]float64, error) {
	if model == "" {
		model = DefaultEmbedModel
	}

	embedReq := InferRequest{
		Profile: "embed",
		Prompt:  text,
		Disclosure: &OutboundDisclosurePolicy{
			DataClassification:     ClassificationRestricted,
			ContainsRecalledMemory: true,
			SourceLabel:            "memory_embed",
		},
	}

	var lastErr error
	tryProvider := func(providerID string) ([]float64, bool) {
		if ep, ok := r.Adapters[providerID].(EmbedProvider); ok {
			if err := r.evaluateOutboundDisclosure(providerID, embedReq); err != nil {
				lastErr = err
				return nil, false
			}
			vec, err := ep.Embed(ctx, text, model)
			if err == nil {
				return vec, true
			}
			lastErr = err
		}
		return nil, false
	}
	if providerID, ok := r.Config.Profiles["embed"]; ok {
		if vec, ok := tryProvider(providerID); ok {
			return vec, nil
		}
	}
	if r.Config.Providers["ollama"].Enabled {
		if vec, ok := tryProvider("ollama"); ok {
			return vec, nil
		}
	}
	for id := range r.Adapters {
		if r.Config.Providers[id].Enabled {
			if vec, ok := tryProvider(id); ok {
				return vec, nil
			}
		}
	}
	for id := range r.Adapters {
		if vec, ok := tryProvider(id); ok {
			return vec, nil
		}
	}
	if lastErr != nil {
		return nil, lastErr
	}
	return nil, fmt.Errorf("no embedding provider available (need OpenAI-compatible adapter)")
}
