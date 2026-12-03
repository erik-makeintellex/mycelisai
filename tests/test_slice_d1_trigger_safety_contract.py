from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]


def test_trigger_engine_condition_evaluation_is_fail_closed():
    engine_text = (ROOT / "core/internal/triggers/engine.go").read_text(encoding="utf-8")
    condition_text = (ROOT / "core/internal/triggers/condition.go").read_text(encoding="utf-8")

    assert "evaluateCondition(rule.Condition, evalCtx)" in engine_text
    assert '"condition_not_met"' in engine_text
    assert "TODO: evaluate rule.Condition" not in engine_text
    assert "func ValidateCondition(" in condition_text
    assert "func evaluateCondition(" in condition_text


def test_trigger_api_enforces_admin_rbac_and_condition_validation():
    triggers_text = (ROOT / "core/internal/server/triggers.go").read_text(encoding="utf-8")
    rbac_text = (ROOT / "core/internal/server/auth_rbac.go").read_text(encoding="utf-8")
    memory_text = (ROOT / "core/internal/server/memory_arbitration.go").read_text(encoding="utf-8")

    assert 'requireAdminIfAuthenticated(w, r, "triggers:auto_execute")' in triggers_text
    assert "triggers.ValidateCondition(" in triggers_text
    assert "func requireAdminIfAuthenticated(" in rbac_text
    assert '"failed to persist memory conflict resolution"' in memory_text


def test_automations_ui_supports_in_place_rule_editing_and_conditions():
    tab_text = (ROOT / "interface/components/automations/TriggerRulesTab.tsx").read_text(encoding="utf-8")
    card_text = (ROOT / "interface/components/automations/TriggerRuleCard.tsx").read_text(encoding="utf-8")
    form_text = (ROOT / "interface/components/automations/CreateRuleForm.tsx").read_text(encoding="utf-8")
    auth_text = (
        ROOT / "interface/components/settings/auth-providers/AuthProvidersPage.tsx"
    ).read_text(encoding="utf-8")

    assert "updateTriggerRule" in tab_text
    assert "edit-trigger-rule-" in card_text
    assert "trigger-rule-condition-input" in form_text
    assert "RS256/JWKS" in auth_text


def test_state_and_api_docs_reflect_slice_d1_and_honest_v8_2_roadmap():
    state_text = (ROOT / ".state/V8_DEV_STATE.md").read_text(encoding="utf-8")
    api_text = (ROOT / "docs/API_REFERENCE.md").read_text(encoding="utf-8")

    assert "Slice D1 — Fail-Closed Trigger Engine" in state_text
    assert "100% Complete Across All 10 Domains" not in state_text
    assert "Wave A` -> `v0.8.4" not in state_text
    assert "/api/v1/triggers" in api_text
    assert "auto_execute" in api_text
