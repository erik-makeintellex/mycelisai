package memory

import "testing"

func TestEpistemicRecordKind_ProvenanceAnchorDoesNotAutoVerifyInterpretation(t *testing.T) {
	input := []VectorResult{
		{
			ID:      "vec-interp-1",
			Content: "Latency spike likely stemmed from host power throttling.",
			Score:   0.95,
			Metadata: map[string]any{
				"memory_layer":  string(LayerProjectMemory),
				"record_kind":   string(RecordKindInterpretation),
				"run_id":        "run-42",
				"artifact_id":   "art-42",
				"attributed_to": "council-architect",
			},
		},
		{
			ID:      "vec-obs-1",
			Content: "Measured p95 latency was 410ms across 120 requests.",
			Score:   0.90,
			Metadata: map[string]any{
				"memory_layer": string(LayerProjectMemory),
				"record_kind":  string(RecordKindObservation),
				"run_id":       "run-42",
				"artifact_id":  "art-42",
			},
		},
	}

	got, summary := ArbitrateVectorResults(input, 5, 3)
	if len(got) != 2 {
		t.Fatalf("expected 2 results, got %d", len(got))
	}
	if summary.HaltRecommended {
		t.Fatalf("unexpected halt recommended: %+v", summary)
	}

	// Verified observation ranks ahead of candidate interpretation inside the same layer.
	if got[0].ID != "vec-obs-1" || got[1].ID != "vec-interp-1" {
		t.Fatalf("expected verified observation before candidate interpretation, got %s then %s", got[0].ID, got[1].ID)
	}

	interpAnchor := got[1].Metadata["evidence_anchor"].(EvidenceAnchor)
	if !interpAnchor.ProvenanceAnchored {
		t.Fatalf("expected interpretation to retain ProvenanceAnchored=true, got %+v", interpAnchor)
	}
	if interpAnchor.Verified || got[1].Metadata["verification_status"] != string(VerificationCandidate) {
		t.Fatalf("provenance anchor must not auto-verify interpretation: status=%v anchor=%+v",
			got[1].Metadata["verification_status"], interpAnchor)
	}
}

func TestEpistemicRecordKind_PreservesInterpretiveDisagreementWithoutHalting(t *testing.T) {
	input := []VectorResult{
		{
			ID:      "vec-hyp-a",
			Content: "Hypothesis A: batch size 4 improves throughput.",
			Score:   0.91,
			Metadata: map[string]any{
				"memory_layer":  string(LayerProjectMemory),
				"record_kind":   string(RecordKindHypothesis),
				"attributed_to": "coder",
			},
		},
		{
			ID:      "vec-hyp-b",
			Content: "Hypothesis B: batch size 2 avoids memory pressure.",
			Score:   0.93,
			Metadata: map[string]any{
				"memory_layer":         string(LayerProjectMemory),
				"record_kind":          string(RecordKindHypothesis),
				"attributed_to":        "sentry",
				"contradicts_id":       "vec-hyp-a",
				"contradicts_kind":     string(RecordKindHypothesis),
				"contradiction_reason": "competing tuning hypothesis",
			},
		},
	}

	got, summary := ArbitrateVectorResults(input, 5, 3)
	if len(got) != 2 {
		t.Fatalf("expected both competing hypotheses preserved with attribution, got %d", len(got))
	}
	if summary.HaltRecommended || len(summary.ContradictionHalts) != 0 {
		t.Fatalf("competing hypotheses should not trigger operational halt: %+v", summary)
	}
	if len(summary.InterpretiveDivergences) != 1 || summary.InterpretiveDivergences[0].AttributedTo != "sentry" {
		t.Fatalf("expected 1 attributed interpretive divergence, got %+v", summary.InterpretiveDivergences)
	}
}

func TestEpistemicRecordKind_AntiCircumventionHaltsDisputedFactsAndDoctrine(t *testing.T) {
	cases := []struct {
		name string
		vec  VectorResult
	}{
		{
			name: "interpretation targeting GOVERNED_DOCTRINE still halts",
			vec: VectorResult{
				ID: "vec-circumvent-doctrine", Score: 0.99,
				Metadata: map[string]any{
					"memory_layer":      string(LayerProjectMemory),
					"record_kind":       string(RecordKindInterpretation),
					"contradicts_id":    "vec-doc-1",
					"contradicts_layer": string(LayerGovernedDoctrine),
				},
			},
		},
		{
			name: "hypothesis targeting operational decision still halts",
			vec: VectorResult{
				ID: "vec-circumvent-decision", Score: 0.99,
				Metadata: map[string]any{
					"memory_layer":     string(LayerAgentMemory),
					"record_kind":      string(RecordKindHypothesis),
					"contradicts_id":   "vec-dec-1",
					"contradicts_kind": string(RecordKindDecision),
				},
			},
		},
		{
			name: "interpretation affecting execution still halts",
			vec: VectorResult{
				ID: "vec-circumvent-exec", Score: 0.99,
				Metadata: map[string]any{
					"memory_layer":      string(LayerAgentMemory),
					"record_kind":       string(RecordKindInterpretation),
					"contradicts_id":    "vec-op-1",
					"affects_execution": true,
				},
			},
		},
		{
			name: "disputed observation always halts",
			vec: VectorResult{
				ID: "vec-disputed-obs", Score: 0.99,
				Metadata: map[string]any{
					"memory_layer":   string(LayerProjectMemory),
					"record_kind":    string(RecordKindObservation),
					"contradicts_id": "vec-obs-0",
				},
			},
		},
		{
			name: "legacy vector without record_kind always halts",
			vec: VectorResult{
				ID: "vec-legacy-conflict", Score: 0.99,
				Metadata: map[string]any{
					"memory_layer":   string(LayerAgentMemory),
					"contradicts_id": "vec-old-0",
				},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, summary := ArbitrateVectorResults([]VectorResult{tc.vec}, 5, 3)
			if len(got) != 0 {
				t.Fatalf("expected disputed vector excluded from recall, got %+v", got)
			}
			if !summary.HaltRecommended || len(summary.ContradictionHalts) != 1 {
				t.Fatalf("expected fail-closed ContradictionHalt, got %+v", summary)
			}
		})
	}
}
