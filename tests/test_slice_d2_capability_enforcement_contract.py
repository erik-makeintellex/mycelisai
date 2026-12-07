from __future__ import annotations

from pathlib import Path
import re

from ops import logging as logging_tasks

ROOT = Path(__file__).resolve().parents[1]


def test_exchange_capability_gate_exports_fail_closed_helpers():
    gate_text = (ROOT / "core/internal/exchange/capability_gate.go").read_text(encoding="utf-8")

    assert "func CanUseCapability(" in gate_text
    assert "func CapabilityIDForTool(" in gate_text
    assert "func CanUseCapabilityForTool(" in gate_text
    assert "CapabilityByID(" in gate_text
    assert "canUseCapability(" in gate_text


def test_policy_yaml_is_deny_by_default_with_explicit_safe_allowlist():
    policy_text = (ROOT / "core/config/policy.yaml").read_text(encoding="utf-8")

    assert re.search(r'(?m)^\s*default_action:\s*"DENY"', policy_text), (
        "core/config/policy.yaml must set defaults.default_action to DENY"
    )
    assert not re.search(r'(?m)^\s*default_action:\s*"ALLOW"', policy_text)

    for required_group in (
        'name: "System Critical"',
        'name: "Finance Limits"',
        'name: "IoT Safety"',
        'name: "delivery-approve-external"',
        'name: "delivery-approve-changes"',
        'name: "delivery-approve-state-change"',
        'name: "delivery-approve-all"',
        'name: "Default Safe Read And Chatter"',
    ):
        assert required_group in policy_text, f"Missing policy group {required_group!r}"


def test_governance_engine_and_guard_fail_closed_without_hardcoded_swarm_literals():
    policy_text = (ROOT / "core/internal/governance/policy.go").read_text(encoding="utf-8")
    guard_path = ROOT / "core/internal/governance/guard.go"
    guard_text = guard_path.read_text(encoding="utf-8")

    assert "normalizePolicyAction(e.Config.Defaults.DefaultAction)" in policy_text
    assert "normalizePolicyAction(rule.Action)" in policy_text
    assert "return ActionDeny" in policy_text
    assert "protocol.TopicGlobalInputPrefix" in guard_text
    assert "func (g *Guard) EvaluateToolCall(" in guard_text
    assert "return false, ActionDeny, \"\"" in guard_text

    violations = logging_tasks._collect_topic_literal_violations([guard_path], allowed_files=set())
    assert not violations, f"guard.go contains hardcoded swarm topic literals: {violations}"


def test_scoped_tool_executor_removes_allow_all_and_wires_capability_and_guard():
    exec_text = (ROOT / "core/internal/swarm/tool_executor.go").read_text(encoding="utf-8")
    cap_text = (ROOT / "core/internal/swarm/tool_executor_capability.go").read_text(encoding="utf-8")
    team_runtime_text = (ROOT / "core/internal/swarm/team_runtime.go").read_text(encoding="utf-8")
    soma_runtime_text = (ROOT / "core/internal/swarm/soma_runtime.go").read_text(encoding="utf-8")
    activation_text = (ROOT / "core/internal/swarm/activation.go").read_text(encoding="utf-8")

    assert "allowAll" not in exec_text
    assert "allowAll" not in cap_text
    assert "NewScopedToolExecutorWithPolicy" in exec_text
    assert "exchange.CanUseCapabilityForTool(" in cap_text
    assert "EvaluateToolCall(" in cap_text
    assert "NewScopedToolExecutorWithPolicy(" in team_runtime_text
    assert "team.SetGovernanceGuard(s.guard)" in soma_runtime_text
    assert "team.SetGovernanceGuard(s.guard)" in activation_text


def test_action_governance_replaces_future_role_gate_with_deterministic_steps():
    gov_text = (ROOT / "core/internal/server/action_governance.go").read_text(encoding="utf-8")

    assert "future_role_gate" not in gov_text
    assert "resolveRequiredApproverRole(" in gov_text
    assert "resolveApprovalSteps(" in gov_text
    assert '"operator_review"' in gov_text
    assert '"team_lead_approval"' in gov_text
    assert '"admin_approval"' in gov_text
    assert '"owner_approval"' in gov_text
