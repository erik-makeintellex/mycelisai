package governance

import (
	"os"
	"testing"
)

func TestEngine_Evaluate(t *testing.T) {
	// Create a temporary policy file
	content := `
groups:
  - name: "financial"
    targets: ["team:default"]
    rules:
      - intent: "payment"
        condition: "amount > 50"
        action: "REQUIRE_APPROVAL"
defaults:
  default_action: "ALLOW"
`
	tmpfile, err := os.CreateTemp("", "policy.*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())

	if _, err := tmpfile.Write([]byte(content)); err != nil {
		t.Fatal(err)
	}
	if err := tmpfile.Close(); err != nil {
		t.Fatal(err)
	}

	engine, err := NewEngine(tmpfile.Name())
	if err != nil {
		t.Fatalf("Failed to load engine: %v", err)
	}

	tests := []struct {
		name     string
		intent   string
		context  map[string]interface{}
		expected string
	}{
		{
			name:     "Allow Small Payment",
			intent:   "payment",
			context:  map[string]interface{}{"amount": 10},
			expected: "ALLOW", // Default action because condition > 50 is false? No, logic loop needs verification.
			// Logic: if rule matches intent, check condition. If condition true -> return Action.
			// If condition false -> continue loop. If no more rules -> return Default.
			// So logic implies "amount > 50" triggers REQUIRE_APPROVAL.
			// "amount <= 50" fails condition, falls through to Default ALLOW. Correct.
		},
		{
			name:     "Block Large Payment",
			intent:   "payment",
			context:  map[string]interface{}{"amount": 100},
			expected: "REQUIRE_APPROVAL",
		},
		{
			name:     "Allow Unknown Intent",
			intent:   "unknown",
			context:  nil,
			expected: "ALLOW",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			action := engine.Evaluate("default", "agent-1", tt.intent, tt.context)
			if action != tt.expected {
				t.Errorf("Evaluate() = %s, want %s", action, tt.expected)
			}
		})
	}
}

func TestEngine_EvaluateEmptyDefaultFailsClosed(t *testing.T) {
	engine := &Engine{
		Config: &PolicyConfig{
			Groups:   []PolicyGroup{},
			Defaults: DefaultConfig{DefaultAction: ""},
		},
	}

	if got := engine.Evaluate("team-a", "agent-1", "unknown.intent", nil); got != ActionDeny {
		t.Fatalf("empty default_action Evaluate() = %q, want %q", got, ActionDeny)
	}

	var nilEngine *Engine
	if got := nilEngine.Evaluate("team-a", "agent-1", "chat.hello", nil); got != ActionDeny {
		t.Fatalf("nil engine Evaluate() = %q, want %q", got, ActionDeny)
	}
}

func TestEngine_RealPolicyYAMLIsDenyByDefault(t *testing.T) {
	engine, err := NewEngine("../../config/policy.yaml")
	if err != nil {
		t.Fatalf("failed to load real policy.yaml: %v", err)
	}
	if engine.Config.Defaults.DefaultAction != ActionDeny {
		t.Fatalf("real policy.yaml default_action = %q, want %q", engine.Config.Defaults.DefaultAction, ActionDeny)
	}

	cases := []struct {
		name   string
		team   string
		agent  string
		intent string
		ctx    map[string]interface{}
		want   string
	}{
		{"chat allowed", "default", "agent-1", "chat.message", nil, ActionAllow},
		{"heartbeat allowed", "default", "agent-1", "agent.heartbeat", nil, ActionAllow},
		{"read tool allowed", "default", "agent-1", "tool.read_file", nil, ActionAllow},
		{"list tool allowed", "default", "agent-1", "tool.list_teams", nil, ActionAllow},
		{"search tool allowed", "default", "agent-1", "tool.search_memory", nil, ActionAllow},
		{"recall tool allowed", "default", "agent-1", "tool.recall", nil, ActionAllow},
		{"consult_council allowed", "default", "agent-1", "tool.consult_council", nil, ActionAllow},
		{"research_for_blueprint allowed", "default", "agent-1", "tool.research_for_blueprint", nil, ActionAllow},
		{"write tool denied by default", "default", "agent-1", "tool.write_file", nil, ActionDeny},
		{"local_command denied by default", "default", "agent-1", "tool.local_command", nil, ActionDeny},
		{"unknown intent denied by default", "default", "agent-1", "unknown.mutation", nil, ActionDeny},
		{"system shutdown denied", "default", "agent-1", "system.shutdown", nil, ActionDeny},
		{"k8s delete requires approval", "default", "agent-1", "k8s.delete.pod", nil, ActionRequireApproval},
		{"finance large payment requires approval", "finance", "finance-bot", "payment.create", map[string]interface{}{"amount": 120}, ActionRequireApproval},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := engine.Evaluate(tc.team, tc.agent, tc.intent, tc.ctx); got != tc.want {
				t.Fatalf("Evaluate(%q, %q, %q) = %q, want %q", tc.team, tc.agent, tc.intent, got, tc.want)
			}
		})
	}
}
