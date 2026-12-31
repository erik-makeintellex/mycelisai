package cognitive

import (
	"context"
	"errors"
	"testing"
)

type spyRemoteProvider struct {
	inferCalled bool
	embedCalled bool
	healthy     bool
}

func (s *spyRemoteProvider) Infer(_ context.Context, _ string, _ InferOptions) (*InferResponse, error) {
	s.inferCalled = true
	return &InferResponse{Text: "remote-response", Provider: "remote"}, nil
}

func (s *spyRemoteProvider) Probe(_ context.Context) (bool, error) {
	if !s.healthy {
		return false, errors.New("offline")
	}
	return true, nil
}

func (s *spyRemoteProvider) Embed(_ context.Context, _ string, _ string) ([]float64, error) {
	s.embedCalled = true
	return []float64{0.1, 0.2}, nil
}

func TestInferWithContract_BlocksRestrictedAndUnclassifiedOnEnabledRemoteProvider(t *testing.T) {
	cases := []struct {
		name       string
		provider   ProviderConfig
		disclosure *OutboundDisclosurePolicy
	}{
		{
			name: "enabled remote require_approval blocks private context",
			provider: ProviderConfig{
				Type: "anthropic", Endpoint: "https://api.anthropic.com/v1/messages",
				ModelID: "claude-3-7-sonnet-latest", Location: "remote",
				DataBoundary: DataBoundaryLeavesOrg, UsagePolicy: UsagePolicyRequireApproval, Enabled: true,
			},
			disclosure: &OutboundDisclosurePolicy{DataClassification: ClassificationRestricted, ContainsPrivateContext: true},
		},
		{
			name: "enabled remote allow_escalation blocks unclassified caller",
			provider: ProviderConfig{
				Type: "openai", Endpoint: "https://api.openai.com/v1",
				ModelID: "gpt-4o", Location: "remote",
				DataBoundary: DataBoundaryLeavesOrg, UsagePolicy: UsagePolicyAllowEscalation, Enabled: true,
			},
			disclosure: nil,
		},
		{
			name: "enabled remote allow_escalation blocks recalled memory",
			provider: ProviderConfig{
				Type: "openai", Endpoint: "https://api.openai.com/v1",
				ModelID: "gpt-4o", Location: "remote",
				DataBoundary: DataBoundaryLeavesOrg, UsagePolicy: UsagePolicyAllowEscalation, Enabled: true,
			},
			disclosure: &OutboundDisclosurePolicy{DataClassification: ClassificationPublic, ContainsRecalledMemory: true},
		},
		{
			name: "enabled remote allow_escalation blocks tool results and artifacts",
			provider: ProviderConfig{
				Type: "openai", Endpoint: "https://api.openai.com/v1",
				ModelID: "gpt-4o", Location: "remote",
				DataBoundary: DataBoundaryLeavesOrg, UsagePolicy: UsagePolicyAllowEscalation, Enabled: true,
			},
			disclosure: &OutboundDisclosurePolicy{DataClassification: ClassificationPublic, ContainsToolResults: true, ContainsArtifacts: true},
		},
		{
			name: "missing boundary on external HTTPS endpoint fails closed",
			provider: ProviderConfig{
				Type: "openai_compatible", Endpoint: "https://openrouter.ai/api/v1",
				ModelID: "anthropic/claude-3.7-sonnet", Enabled: true,
			},
			disclosure: &OutboundDisclosurePolicy{DataClassification: ClassificationPrivate},
		},
		{
			name: "unrecognized data_boundary fails closed",
			provider: ProviderConfig{
				Type: "openai_compatible", Endpoint: "http://127.0.0.1:11434/v1",
				ModelID: "qwen2.5", DataBoundary: "mystery_zone", UsagePolicy: UsagePolicyLocalFirst, Enabled: true,
			},
			disclosure: &OutboundDisclosurePolicy{DataClassification: ClassificationPublic},
		},
		{
			name: "disallowed usage_policy blocks even authorized calls",
			provider: ProviderConfig{
				Type: "openai", Endpoint: "https://api.openai.com/v1",
				ModelID: "gpt-4o", Location: "remote",
				DataBoundary: DataBoundaryLeavesOrg, UsagePolicy: UsagePolicyDisallowed, Enabled: true,
			},
			disclosure: &OutboundDisclosurePolicy{DataClassification: ClassificationPublic, AuthorizedExternal: true},
		},
		{
			name: "role not in roles_allowed is blocked",
			provider: ProviderConfig{
				Type: "openai_compatible", Endpoint: "http://127.0.0.1:11434/v1",
				ModelID: "qwen2.5", Location: "local",
				DataBoundary: DataBoundaryLocalOnly, UsagePolicy: UsagePolicyLocalFirst,
				RolesAllowed: []string{"architect"}, Enabled: true,
			},
			disclosure: &OutboundDisclosurePolicy{DataClassification: ClassificationPrivate, CallerRole: "coder"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			spy := &spyRemoteProvider{healthy: true}
			r := &Router{
				Config: &BrainConfig{
					Providers: map[string]ProviderConfig{"target": tc.provider},
					Profiles:  map[string]string{"chat": "target"},
				},
				Adapters: map[string]LLMProvider{"target": spy},
			}

			_, err := r.InferWithContract(context.Background(), InferRequest{
				Profile:    "chat",
				Prompt:     "secret prompt",
				Disclosure: tc.disclosure,
			})
			if err == nil {
				t.Fatalf("expected disclosure block error, got nil")
			}
			if _, ok := IsDisclosureBlocked(err); !ok {
				t.Fatalf("expected DisclosureBlockedError, got %T (%v)", err, err)
			}
			if spy.inferCalled {
				t.Fatalf("remote adapter Infer() was invoked despite disclosure block")
			}
		})
	}
}

func TestFallbackAndAutoConfigure_NeverCrossLeavesOrgBoundary(t *testing.T) {
	localDown := &spyRemoteProvider{healthy: false}
	remoteUp := &spyRemoteProvider{healthy: true}

	r := &Router{
		Config: &BrainConfig{
			Providers: map[string]ProviderConfig{
				"ollama": {
					Type: "openai_compatible", Endpoint: "http://127.0.0.1:11434/v1",
					ModelID: "qwen2.5-coder:7b", Location: "local",
					DataBoundary: DataBoundaryLocalOnly, UsagePolicy: UsagePolicyLocalFirst, Enabled: false,
				},
				"production_claude": {
					Type: "anthropic", Endpoint: "https://api.anthropic.com/v1/messages",
					ModelID: "claude-3-7-sonnet-latest", Location: "remote",
					DataBoundary: DataBoundaryLeavesOrg, UsagePolicy: UsagePolicyRequireApproval, Enabled: true,
				},
			},
			Profiles: map[string]string{"chat": "ollama", "architect": "ollama"},
		},
		Adapters: map[string]LLMProvider{
			"ollama":            localDown,
			"production_claude": remoteUp,
		},
	}

	if got := r.preferredFallbackProviderID(); got != "" {
		t.Fatalf("preferredFallbackProviderID() = %q, want empty (must not cross leaves_org)", got)
	}

	avail := r.ExecutionAvailability("chat", "")
	if avail.Available {
		t.Fatalf("expected chat to stay unavailable instead of silently falling back to remote provider: %+v", avail)
	}

	r.AutoConfigure(context.Background())
	if got := r.Config.Profiles["chat"]; got != "ollama" {
		t.Fatalf("AutoConfigure re-routed chat profile to %q, must stay on local ollama", got)
	}

	_, err := r.InferWithContract(context.Background(), InferRequest{
		Profile: "chat",
		Prompt:  "private question",
		Disclosure: &OutboundDisclosurePolicy{
			DataClassification:     ClassificationRestricted,
			ContainsPrivateContext: true,
		},
	})
	if err == nil {
		t.Fatal("expected local unavailability error, got nil")
	}
	if remoteUp.inferCalled {
		t.Fatal("remote provider was invoked via fallback")
	}
}

func TestEmbed_BlocksRemoteLeavesOrgAdapterWhenLocalUnavailable(t *testing.T) {
	remoteUp := &spyRemoteProvider{healthy: true}
	r := &Router{
		Config: &BrainConfig{
			Providers: map[string]ProviderConfig{
				"production_gpt4": {
					Type: "openai", Endpoint: "https://api.openai.com/v1",
					ModelID: "gpt-4o", Location: "remote",
					DataBoundary: DataBoundaryLeavesOrg, UsagePolicy: UsagePolicyAllowEscalation, Enabled: true,
				},
			},
			Profiles: map[string]string{"embed": "production_gpt4"},
		},
		Adapters: map[string]LLMProvider{"production_gpt4": remoteUp},
	}

	_, err := r.Embed(context.Background(), "private user prompt", "")
	if err == nil {
		t.Fatal("expected Embed to block leaves_org provider")
	}
	if _, ok := IsDisclosureBlocked(err); !ok {
		t.Fatalf("expected DisclosureBlockedError from Embed, got %T (%v)", err, err)
	}
	if remoteUp.embedCalled {
		t.Fatal("remote Embed() was invoked despite disclosure block")
	}
}

func TestInferWithContract_AllowsLocalPrivateAndAuthorizedExternal(t *testing.T) {
	localUp := &spyRemoteProvider{healthy: true}
	remoteUp := &spyRemoteProvider{healthy: true}
	r := &Router{
		Config: &BrainConfig{
			Providers: map[string]ProviderConfig{
				"ollama": {
					Type: "openai_compatible", Endpoint: "http://127.0.0.1:11434/v1",
					ModelID: "qwen2.5-coder:7b", Location: "local",
					DataBoundary: DataBoundaryLocalOnly, UsagePolicy: UsagePolicyLocalFirst, Enabled: true,
				},
				"production_gpt4": {
					Type: "openai", Endpoint: "https://api.openai.com/v1",
					ModelID: "gpt-4o", Location: "remote",
					DataBoundary: DataBoundaryLeavesOrg, UsagePolicy: UsagePolicyAllowEscalation, Enabled: true,
				},
			},
			Profiles: map[string]string{"chat": "ollama"},
		},
		Adapters: map[string]LLMProvider{"ollama": localUp, "production_gpt4": remoteUp},
	}

	// Local-only accepts restricted/private payloads.
	if _, err := r.InferWithContract(context.Background(), InferRequest{
		Profile: "chat",
		Prompt:  "private work",
		Disclosure: &OutboundDisclosurePolicy{
			DataClassification:       ClassificationRestricted,
			ContainsPrivateContext:   true,
			ContainsConversationHist: true,
		},
	}); err != nil {
		t.Fatalf("local_only inference failed unexpectedly: %v", err)
	}
	if !localUp.inferCalled {
		t.Fatal("expected local adapter Infer() to be called")
	}

	// Remote allow_escalation accepts explicitly public non-sensitive payload.
	if _, err := r.InferWithContract(context.Background(), InferRequest{
		Profile:  "chat",
		Provider: "production_gpt4",
		Prompt:   "public docs summary",
		Disclosure: &OutboundDisclosurePolicy{
			DataClassification: ClassificationPublic,
		},
	}); err != nil {
		t.Fatalf("public allow_escalation inference failed unexpectedly: %v", err)
	}
	if !remoteUp.inferCalled {
		t.Fatal("expected remote adapter Infer() to be called for explicit public payload")
	}
}
