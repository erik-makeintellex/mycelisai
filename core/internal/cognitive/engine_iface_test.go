package cognitive

import (
	"context"
	"testing"
)

type stubInferenceEngine struct {
	resp *InferResponse
}

func (s *stubInferenceEngine) InferWithContract(_ context.Context, _ InferRequest) (*InferResponse, error) {
	return s.resp, nil
}

func (s *stubInferenceEngine) ExecutionAvailability(profile, providerOverride string) ExecutionAvailability {
	return ExecutionAvailability{Available: true, Profile: profile, ProviderID: providerOverride}
}

func TestInferenceEngine_ContractAndRouterConformance(t *testing.T) {
	var engine InferenceEngine = &stubInferenceEngine{
		resp: &InferResponse{Text: "replayed-output", Provider: "replay", ModelUsed: "mock"},
	}

	resp, err := engine.InferWithContract(context.Background(), InferRequest{Profile: "chat", Prompt: "ping"})
	if err != nil {
		t.Fatalf("InferWithContract failed: %v", err)
	}
	if resp.Text != "replayed-output" {
		t.Fatalf("got %q, want %q", resp.Text, "replayed-output")
	}
	avail := engine.ExecutionAvailability("chat", "replay")
	if !avail.Available || avail.ProviderID != "replay" {
		t.Fatalf("unexpected availability: %+v", avail)
	}

	// Concrete *Router must satisfy InferenceEngine directly.
	var routerEngine InferenceEngine = &Router{Config: &BrainConfig{}, Adapters: map[string]LLMProvider{}}
	if routerEngine.ExecutionAvailability("chat", "").Available {
		t.Fatal("expected empty Router to report unavailable")
	}
}
