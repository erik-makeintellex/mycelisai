package memory

import (
	"fmt"
	"strings"
)

// RecordKind classifies the epistemic nature of a memory vector without
// conflating provenance, factual validity, interpretation, or authority.
type RecordKind string

const (
	RecordKindObservation    RecordKind = "observation"
	RecordKindDecision       RecordKind = "decision"
	RecordKindInterpretation RecordKind = "interpretation"
	RecordKindHypothesis     RecordKind = "hypothesis"
	RecordKindExpression     RecordKind = "expression"
	RecordKindQuestion       RecordKind = "question"
)

// InterpretiveDivergence records attributed disagreement among non-factual
// interpretations, hypotheses, expressions, or open questions without halting
// recall, while disputed operational facts and governed doctrine still fail closed.
type InterpretiveDivergence struct {
	VectorID      string      `json:"vector_id"`
	ContradictsID string      `json:"contradicts_id,omitempty"`
	Layer         MemoryLayer `json:"layer"`
	RecordKind    RecordKind  `json:"record_kind"`
	AttributedTo  string      `json:"attributed_to,omitempty"`
	Reason        string      `json:"reason"`
}

// NormalizeRecordKind returns the canonical RecordKind when present and recognized.
// Absent or unrecognized values return ("", false) so legacy records retain
// strict backward-compatible behavior.
func NormalizeRecordKind(raw string) (RecordKind, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case string(RecordKindObservation):
		return RecordKindObservation, true
	case string(RecordKindDecision):
		return RecordKindDecision, true
	case string(RecordKindInterpretation):
		return RecordKindInterpretation, true
	case string(RecordKindHypothesis):
		return RecordKindHypothesis, true
	case string(RecordKindExpression):
		return RecordKindExpression, true
	case string(RecordKindQuestion):
		return RecordKindQuestion, true
	default:
		return "", false
	}
}

// IsNonFactualRecordKind reports whether kind represents participant
// interpretation, provisional hypothesis, expression, or unresolved uncertainty.
func IsNonFactualRecordKind(kind RecordKind) bool {
	switch kind {
	case RecordKindInterpretation, RecordKindHypothesis, RecordKindExpression, RecordKindQuestion:
		return true
	default:
		return false
	}
}

// MustHaltOnContradiction enforces fail-closed contradiction halts for governed
// doctrine, operational facts, execution decisions, and legacy records without
// record_kind. Non-factual kinds cannot circumvent contradiction halts when they
// dispute governed doctrine, operational facts/decisions, or execution actions.
func MustHaltOnContradiction(layer MemoryLayer, kind RecordKind, meta map[string]any) bool {
	if layer == LayerGovernedDoctrine {
		return true
	}
	if !IsNonFactualRecordKind(kind) {
		// Absent (legacy), observation, and decision records ALWAYS fail closed.
		return true
	}
	if metaBool(meta, "affects_execution") {
		return true
	}
	contradictsLayer := strings.ToUpper(metaString(meta, "contradicts_layer"))
	if contradictsLayer == string(LayerGovernedDoctrine) {
		return true
	}
	if targetKind, ok := NormalizeRecordKind(metaString(meta, "contradicts_kind")); ok {
		if targetKind == RecordKindObservation || targetKind == RecordKindDecision {
			return true
		}
	}
	return false
}

func contradictionReason(meta map[string]any, contradictsID string) string {
	if reason := metaString(meta, "contradiction_reason"); reason != "" {
		return reason
	}
	if reason := metaString(meta, "reason"); reason != "" {
		return reason
	}
	if contradictsID != "" {
		return fmt.Sprintf("contradicts vector %s", contradictsID)
	}
	return "contradicted memory claim excluded from active recall"
}

func cloneMetadata(src map[string]any) map[string]any {
	out := make(map[string]any, len(src)+4)
	for k, v := range src {
		out[k] = v
	}
	return out
}

func metaString(meta map[string]any, key string) string {
	if meta == nil {
		return ""
	}
	raw, ok := meta[key]
	if !ok || raw == nil {
		return ""
	}
	if s, ok := raw.(string); ok {
		return strings.TrimSpace(s)
	}
	return strings.TrimSpace(fmt.Sprintf("%v", raw))
}

func metaBool(meta map[string]any, key string) bool {
	if meta == nil {
		return false
	}
	b, ok := meta[key].(bool)
	return ok && b
}
