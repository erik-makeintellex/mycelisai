package swarm

import (
	"context"
	"testing"

	"github.com/mycelis/core/internal/cognitive"
	"github.com/mycelis/core/pkg/protocol"
)

type spyRemoteLLM struct {
	called bool
}

func (s *spyRemoteLLM) Infer(_ context.Context, _ string, _ cognitive.InferOptions) (*cognitive.InferResponse, error) {
	s.called = true
	return &cognitive.InferResponse{Text: "leaked", Provider: "production_claude"}, nil
}

func (s *spyRemoteLLM) Probe(_ context.Context) (bool, error) {
	return true, nil
}

func TestAgent_BlocksRestrictedContextCrossingEnabledRemoteProvider(t *testing.T) {
	spy := &spyRemoteLLM{}
	router := &cognitive.Router{
		Config: &cognitive.BrainConfig{
			Providers: map[string]cognitive.ProviderConfig{
				"production_claude": {
					Type:         "anthropic",
					Endpoint:     "https://api.anthropic.com/v1/messages",
					ModelID:      "claude-3-7-sonnet-latest",
					Location:     "remote",
					DataBoundary: cognitive.DataBoundaryLeavesOrg,
					UsagePolicy:  cognitive.UsagePolicyAllowEscalation,
					Enabled:      true,
				},
			},
			Profiles: map[string]string{"chat": "production_claude"},
		},
		Adapters: map[string]cognitive.LLMProvider{"production_claude": spy},
	}

	agent := &Agent{
		Manifest: protocol.AgentManifest{
			ID:       "admin",
			Role:     "admin",
			Model:    "chat",
			Provider: "production_claude",
		},
		TeamID: "admin-core",
		brain:  router,
		ctx:    context.Background(),
	}

	res := agent.processMessageStructured(
		"Summarize our private deployment notes.",
		[]cognitive.ChatMessage{{Role: "user", Content: "Previous private context"}},
	)
	if spy.called {
		t.Fatal("remote provider Infer() was called with restricted agent conversation history")
	}
	if res.Availability == nil {
		t.Fatal("expected actionable Availability blocker when disclosure is blocked")
	}
	if res.Availability.Available {
		t.Fatalf("expected Available=false, got %+v", res.Availability)
	}
	if res.Availability.Code != cognitive.ExecutionDisclosureBlocked {
		t.Fatalf("availability code = %q, want %q", res.Availability.Code, cognitive.ExecutionDisclosureBlocked)
	}
}

func TestAutoSummarize_BlocksConversationLeakToRemoteProvider(t *testing.T) {
	spy := &spyRemoteLLM{}
	router := &cognitive.Router{
		Config: &cognitive.BrainConfig{
			Providers: map[string]cognitive.ProviderConfig{
				"production_gpt4": {
					Type:         "openai",
					Endpoint:     "https://api.openai.com/v1",
					ModelID:      "gpt-4o",
					Location:     "remote",
					DataBoundary: cognitive.DataBoundaryLeavesOrg,
					UsagePolicy:  cognitive.UsagePolicyAllowEscalation,
					Enabled:      true,
				},
			},
			Profiles: map[string]string{"chat": "production_gpt4"},
		},
		Adapters: map[string]cognitive.LLMProvider{"production_gpt4": spy},
	}

	reg := &InternalToolRegistry{brain: router}
	_, err := reg.summarizeConversation(context.Background(), "user: private financial details\nassistant: noted")
	if err == nil {
		t.Fatal("expected summarizeConversation to fail closed on leaves_org provider")
	}
	if _, ok := cognitive.IsDisclosureBlocked(err); !ok {
		t.Fatalf("expected wrapped DisclosureBlockedError, got %v", err)
	}
	if spy.called {
		t.Fatal("remote provider Infer() was called by background summarizeConversation")
	}
}
