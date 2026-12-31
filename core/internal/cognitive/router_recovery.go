package cognitive

import (
	"context"
	"fmt"
)

// recoverAndRetryInfer probes a failed provider, triggers auto-recalibration if
// dead, and retries once on a newly resolved healthy provider.
func (r *Router) recoverAndRetryInfer(
	ctx context.Context,
	providerID string,
	adapter LLMProvider,
	req InferRequest,
	opts InferOptions,
	origErr error,
) (*InferResponse, error) {
	fmt.Printf("⚠️ Inference failed on '%s': %v. Attempting Self-Recovery...\n", providerID, origErr)

	healthy, probeErr := adapter.Probe(ctx)
	if healthy {
		return nil, origErr
	}

	fmt.Printf("❌ Provider '%s' confirmed DEAD (%v). Re-calibrating Matrix...\n", providerID, probeErr)
	r.AutoConfigure(ctx)

	recovered := r.resolveExecutionProvider(req.Profile, req.Provider)
	if !recovered.Available {
		return nil, fmt.Errorf("recovery failed: %s", recovered.Summary)
	}
	newProviderID := recovered.ProviderID
	if newProviderID == providerID {
		return nil, fmt.Errorf("recovery failed: no alternative provider found (stuck on %s, probe error: %v)", providerID, probeErr)
	}

	newAdapter, ok := r.Adapters[newProviderID]
	if !ok {
		return nil, fmt.Errorf("recovery failed: new provider %s not init", newProviderID)
	}
	if err := r.evaluateOutboundDisclosure(newProviderID, req); err != nil {
		return nil, err
	}

	fmt.Printf("✅ Optimized to '%s'. Retrying request...\n", newProviderID)
	resp, err := newAdapter.Infer(ctx, req.Prompt, opts)
	if err == nil && resp != nil {
		r.recordResponseTokens(resp)
	}
	return resp, err
}
