package triggers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

type triggerEvalContext struct {
	EventID     string
	RunID       string
	EventType   string
	SourceAgent string
	SourceTeam  string
	Severity    string
	Payload     map[string]any
}

func parseCTSEvalContext(data []byte) (triggerEvalContext, error) {
	var cts struct {
		MissionEventID string         `json:"mission_event_id"`
		RunID          string         `json:"run_id"`
		EventType      string         `json:"event_type"`
		SourceAgent    string         `json:"source_agent"`
		SourceTeam     string         `json:"source_team"`
		Severity       string         `json:"severity"`
		Payload        map[string]any `json:"payload"`
		PayloadSummary map[string]any `json:"payload_summary"`
	}
	if err := json.Unmarshal(data, &cts); err != nil {
		return triggerEvalContext{}, err
	}
	payload := cts.Payload
	if len(payload) == 0 {
		payload = cts.PayloadSummary
	}
	return triggerEvalContext{
		EventID:     cts.MissionEventID,
		RunID:       cts.RunID,
		EventType:   cts.EventType,
		SourceAgent: cts.SourceAgent,
		SourceTeam:  cts.SourceTeam,
		Severity:    cts.Severity,
		Payload:     payload,
	}, nil
}

// ValidateCondition checks that a trigger condition is empty, "{}", a valid
// condition JSON object, or a non-empty key=value expression JSON string.
func ValidateCondition(raw json.RawMessage) error {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) || bytes.Equal(trimmed, []byte("{}")) || bytes.Equal(trimmed, []byte(`""`)) {
		return nil
	}

	var parsed any
	if err := json.Unmarshal(trimmed, &parsed); err != nil {
		return fmt.Errorf("invalid condition JSON: %w", err)
	}

	switch v := parsed.(type) {
	case map[string]any:
		for key, expected := range v {
			if strings.TrimSpace(key) == "" {
				return fmt.Errorf("condition key must not be empty")
			}
			if opObj, ok := expected.(map[string]any); ok {
				op := strings.ToLower(strings.TrimSpace(fmt.Sprint(opObj["op"])))
				switch op {
				case "eq", "neq", "contains", "in":
				default:
					return fmt.Errorf("unsupported condition operator %q for key %q", op, key)
				}
				if _, exists := opObj["value"]; !exists {
					return fmt.Errorf("condition operator %q for key %q requires value", op, key)
				}
			}
		}
		return nil
	case string:
		clauses := splitConditionClauses(v)
		if len(clauses) == 0 {
			return nil
		}
		for _, clause := range clauses {
			if _, _, _, ok := parseConditionClause(clause); !ok {
				return fmt.Errorf("invalid condition expression clause %q", clause)
			}
		}
		return nil
	default:
		return fmt.Errorf("condition must be a JSON object or key=value string")
	}
}

// evaluateCondition evaluates rule.Condition strictly fail-closed.
// Empty or "{}" conditions match unconditionally; invalid, unsupported, or
// non-matching conditions return (false, reason) so the rule skips safely.
func evaluateCondition(raw json.RawMessage, evalCtx triggerEvalContext) (bool, string) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) || bytes.Equal(trimmed, []byte("{}")) || bytes.Equal(trimmed, []byte(`""`)) {
		return true, ""
	}

	var parsed any
	if err := json.Unmarshal(trimmed, &parsed); err != nil {
		return false, "invalid_condition_json"
	}

	switch v := parsed.(type) {
	case map[string]any:
		if len(v) == 0 {
			return true, ""
		}
		for key, expected := range v {
			actual, found := lookupEvalField(evalCtx, key)
			if !found {
				return false, fmt.Sprintf("missing field %q", key)
			}
			if !matchFieldExpectation(actual, expected) {
				return false, fmt.Sprintf("field %q did not match condition", key)
			}
		}
		return true, ""
	case string:
		clauses := splitConditionClauses(v)
		if len(clauses) == 0 {
			return true, ""
		}
		for _, clause := range clauses {
			key, op, want, ok := parseConditionClause(clause)
			if !ok {
				return false, fmt.Sprintf("invalid_condition_expr: %q", clause)
			}
			actual, found := lookupEvalField(evalCtx, key)
			if !found {
				return false, fmt.Sprintf("missing field %q", key)
			}
			if !matchOperator(actual, op, want) {
				return false, fmt.Sprintf("clause %q not met", clause)
			}
		}
		return true, ""
	default:
		return false, "unsupported_condition_type"
	}
}

func lookupEvalField(evalCtx triggerEvalContext, key string) (any, bool) {
	norm := strings.TrimPrefix(strings.TrimSpace(key), "$.")
	switch strings.ToLower(norm) {
	case "event_id", "mission_event_id":
		return evalCtx.EventID, evalCtx.EventID != ""
	case "run_id":
		return evalCtx.RunID, evalCtx.RunID != ""
	case "event_type":
		return evalCtx.EventType, evalCtx.EventType != ""
	case "source_agent":
		return evalCtx.SourceAgent, evalCtx.SourceAgent != ""
	case "source_team":
		return evalCtx.SourceTeam, evalCtx.SourceTeam != ""
	case "severity":
		return evalCtx.Severity, evalCtx.Severity != ""
	}

	payloadKey := strings.TrimPrefix(norm, "payload.")
	if len(evalCtx.Payload) == 0 {
		return nil, false
	}
	return lookupNestedMap(evalCtx.Payload, strings.Split(payloadKey, "."))
}

func lookupNestedMap(data map[string]any, parts []string) (any, bool) {
	var current any = data
	for _, part := range parts {
		m, ok := current.(map[string]any)
		if !ok {
			return nil, false
		}
		next, exists := m[part]
		if !exists {
			return nil, false
		}
		current = next
	}
	return current, true
}

func matchFieldExpectation(actual, expected any) bool {
	if opObj, ok := expected.(map[string]any); ok {
		op := strings.ToLower(strings.TrimSpace(fmt.Sprint(opObj["op"])))
		val, exists := opObj["value"]
		if !exists {
			return false
		}
		return matchOperator(actual, op, val)
	}
	return scalarEqual(actual, expected)
}

func matchOperator(actual any, op string, want any) bool {
	switch op {
	case "eq":
		return scalarEqual(actual, want)
	case "neq":
		return !scalarEqual(actual, want)
	case "contains":
		return strings.Contains(strings.ToLower(fmt.Sprint(actual)), strings.ToLower(fmt.Sprint(want)))
	case "in":
		items, ok := want.([]any)
		if !ok {
			return false
		}
		for _, item := range items {
			if scalarEqual(actual, item) {
				return true
			}
		}
		return false
	default:
		return false
	}
}

func scalarEqual(a, b any) bool {
	return strings.EqualFold(strings.TrimSpace(fmt.Sprint(a)), strings.TrimSpace(fmt.Sprint(b)))
}

func splitConditionClauses(expr string) []string {
	replaced := strings.ReplaceAll(expr, "&&", ",")
	rawParts := strings.Split(replaced, ",")
	out := make([]string, 0, len(rawParts))
	for _, part := range rawParts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func parseConditionClause(clause string) (key, op, want string, ok bool) {
	for _, spec := range []struct {
		sep string
		op  string
	}{
		{"!=", "neq"},
		{"~=", "contains"},
		{"==", "eq"},
		{"~", "contains"},
		{"=", "eq"},
	} {
		if idx := strings.Index(clause, spec.sep); idx > 0 {
			k := strings.TrimSpace(clause[:idx])
			v := strings.Trim(strings.TrimSpace(clause[idx+len(spec.sep):]), `"'`)
			if k != "" && v != "" {
				return k, spec.op, v, true
			}
			return "", "", "", false
		}
	}
	return "", "", "", false
}
