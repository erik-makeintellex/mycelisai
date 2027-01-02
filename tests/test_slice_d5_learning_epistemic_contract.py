from __future__ import annotations

from pathlib import Path

REPO_ROOT = Path(__file__).resolve().parents[1]


def test_slice_d5_epistemic_memory_preserves_provenance_and_anti_circumvention() -> None:
    epistemic_go = (REPO_ROOT / "core" / "internal" / "memory" / "epistemic.go").read_text(encoding="utf-8")
    trusted_go = (REPO_ROOT / "core" / "internal" / "memory" / "trusted_control.go").read_text(encoding="utf-8")

    for kind in (
        'RecordKindObservation',
        'RecordKindDecision',
        'RecordKindInterpretation',
        'RecordKindHypothesis',
        'RecordKindExpression',
        'RecordKindQuestion',
    ):
        assert kind in epistemic_go

    assert "func MustHaltOnContradiction(" in epistemic_go
    assert "contradicts_layer" in epistemic_go
    assert "contradicts_kind" in epistemic_go
    assert "affects_execution" in epistemic_go
    assert "ProvenanceAnchored" in trusted_go
    assert "InterpretiveDivergences" in trusted_go


def test_slice_d5_learning_evaluator_and_governed_procedure_routes_exist() -> None:
    evaluator_go = (REPO_ROOT / "core" / "internal" / "learning" / "evaluator.go").read_text(encoding="utf-8")
    procedures_go = (REPO_ROOT / "core" / "internal" / "learning" / "procedures.go").read_text(encoding="utf-8")
    handlers_go = (REPO_ROOT / "core" / "internal" / "server" / "learning_procedures.go").read_text(encoding="utf-8")
    routes_go = (REPO_ROOT / "core" / "internal" / "server" / "admin_routes.go").read_text(encoding="utf-8")
    state_md = (REPO_ROOT / ".state" / "V8_DEV_STATE.md").read_text(encoding="utf-8")

    assert "func (e *Evaluator) Evaluate(" in evaluator_go
    assert "func ToExchangePayload(" in evaluator_go
    assert "ReviewRequired: true" in evaluator_go
    assert "ErrProcedureRejected" in procedures_go
    assert "organization.learning.candidates" in handlers_go
    assert 'RequireMinimumRole(w, r, "admin", "learning:promote")' in handlers_go
    assert "/api/v1/organizations/{id}/learning-procedures" in routes_go
    assert "/api/v1/organizations/{id}/learning-procedures/{procedureId}/promote" in routes_go
    assert "/api/v1/organizations/{id}/learning-procedures/{procedureId}/reject" in routes_go
    assert "Slice D5" in state_md
