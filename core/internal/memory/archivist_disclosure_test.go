package memory

import (
	"context"
	"testing"
	"time"

	"github.com/mycelis/core/internal/cognitive"
)

type spyRemoteArchivistLLM struct {
	called bool
}

func (s *spyRemoteArchivistLLM) Infer(_ context.Context, _ string, _ cognitive.InferOptions) (*cognitive.InferResponse, error) {
	s.called = true
	return &cognitive.InferResponse{Text: `{"summary":"leaked"}`, Provider: "production_claude"}, nil
}

func (s *spyRemoteArchivistLLM) Probe(_ context.Context) (bool, error) {
	return true, nil
}

func TestArchivistDaemon_BlocksBackgroundLogLeakToRemoteProvider(t *testing.T) {
	spy := &spyRemoteArchivistLLM{}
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
			Profiles: map[string]string{"architect": "production_claude"},
		},
		Adapters: map[string]cognitive.LLMProvider{"production_claude": spy},
	}

	arch := NewArchivist(nil, router)
	arch.compressAndStore(context.Background(), "admin-core", []BufferedEvent{
		{
			Source:    "admin",
			Signal:    "thought",
			Content:   "private operator note",
			Timestamp: time.Now(),
		},
	})

	if spy.called {
		t.Fatal("background Archivist daemon sent system logs to leaves_org remote provider")
	}
}
