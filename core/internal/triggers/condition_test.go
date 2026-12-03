package triggers

import (
	"context"
	"encoding/json"
	"testing"
	"time"
)

func TestEvaluateCondition_EmptyAndUnconditional(t *testing.T) {
	ctx := triggerEvalContext{EventType: "mission.completed", SourceAgent: "coder"}
	for _, raw := range []json.RawMessage{nil, json.RawMessage(``), json.RawMessage(`{}`), json.RawMessage(`null`), json.RawMessage(`""`)} {
		if ok, reason := evaluateCondition(raw, ctx); !ok {
			t.Fatalf("expected unconditional %q to pass, got skip: %s", string(raw), reason)
		}
	}
}

func TestEvaluateCondition_JSONObjectAndOperators(t *testing.T) {
	ctx := triggerEvalContext{
		EventID:     "ev-1",
		RunID:       "run-9",
		EventType:   "mission.failed",
		SourceAgent: "delivery-lead",
		SourceTeam:  "platform",
		Severity:    "error",
		Payload: map[string]any{
			"status": "failed",
			"nested": map[string]any{"stage": "verify"},
		},
	}

	cases := []struct {
		name string
		raw  string
		want bool
	}{
		{"exact fields match", `{"severity":"error","source_agent":"delivery-lead","status":"failed"}`, true},
		{"nested payload path match", `{"payload.nested.stage":"verify"}`, true},
		{"operator neq match", `{"source_agent":{"op":"neq","value":"trigger-engine"}}`, true},
		{"operator contains match", `{"source_agent":{"op":"contains","value":"lead"}}`, true},
		{"operator in match", `{"severity":{"op":"in","value":["warn","error"]}}`, true},
		{"mismatch fails closed", `{"severity":"info"}`, false},
		{"missing field fails closed", `{"nonexistent_key":"abc"}`, false},
		{"unsupported operator fails closed", `{"severity":{"op":"regex","value":".*"}}`, false},
		{"malformed JSON fails closed", `{broken json`, false},
		{"array condition fails closed", `["severity=error"]`, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, _ := evaluateCondition(json.RawMessage(tc.raw), ctx)
			if got != tc.want {
				t.Fatalf("evaluateCondition(%s) = %v, want %v", tc.raw, got, tc.want)
			}
		})
	}
}

func TestEvaluateCondition_StringExpressions(t *testing.T) {
	ctx := triggerEvalContext{
		EventType:   "tool.failed",
		SourceAgent: "coder-1",
		Severity:    "error",
		Payload:     map[string]any{"tool": "write_file"},
	}

	if ok, reason := evaluateCondition(json.RawMessage(`"severity=error && source_agent!=trigger-engine && tool~write"`), ctx); !ok {
		t.Fatalf("expected expression to match, got skip: %s", reason)
	}
	if ok, _ := evaluateCondition(json.RawMessage(`"severity=info && tool=write_file"`), ctx); ok {
		t.Fatal("expected mismatched expression to fail closed")
	}
	if ok, _ := evaluateCondition(json.RawMessage(`"not_a_valid_clause"`), ctx); ok {
		t.Fatal("expected invalid clause to fail closed")
	}
}

func TestValidateCondition(t *testing.T) {
	for _, valid := range []string{``, `{}`, `{"severity":"error"}`, `{"severity":{"op":"in","value":["warn","error"]}}`, `"severity=error && source_agent!=bot"`} {
		if err := ValidateCondition(json.RawMessage(valid)); err != nil {
			t.Fatalf("expected valid condition %q, got err: %v", valid, err)
		}
	}
	for _, invalid := range []string{`{bad`, `["nope"]`, `{"severity":{"op":"bogus","value":"x"}}`, `"broken_clause_without_op"`} {
		if err := ValidateCondition(json.RawMessage(invalid)); err == nil {
			t.Fatalf("expected invalid condition %q to return error", invalid)
		}
	}
}

func TestEvaluateRuleWithContext_SkipsWhenConditionFailsClosed(t *testing.T) {
	s := &Store{cache: make(map[string]*TriggerRule)}
	lastFired := time.Now().Add(-5 * time.Minute)
	rule := &TriggerRule{
		ID:              "r-cond-1",
		EventPattern:    "mission.failed",
		Condition:       json.RawMessage(`{"severity":"critical"}`),
		CooldownSeconds: 0,
		MaxDepth:        5,
		MaxActiveRuns:   3,
		Mode:            "propose",
		LastFiredAt:     &lastFired,
		IsActive:        true,
	}

	e := &Engine{store: s}
	e.evaluateRuleWithContext(context.Background(), rule, triggerEvalContext{
		EventID:   "ev-9",
		EventType: "mission.failed",
		Severity:  "info",
	})

	if rule.LastFiredAt == nil || !rule.LastFiredAt.Equal(lastFired) {
		t.Fatal("rule should have been skipped when condition failed closed")
	}
}
