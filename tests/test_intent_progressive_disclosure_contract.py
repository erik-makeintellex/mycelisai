from __future__ import annotations

from pathlib import Path

REPO_ROOT = Path(__file__).resolve().parents[1]


def test_north_star_intent_is_codified_across_canonical_docs() -> None:
    intent = (REPO_ROOT / "INTENT.md").read_text(encoding="utf-8")
    readme = (REPO_ROOT / "README.md").read_text(encoding="utf-8")
    v82 = (REPO_ROOT / "architecture" / "v8-2.md").read_text(encoding="utf-8")
    ui_contract = (
        REPO_ROOT / "docs" / "architecture-library" / "V8_UI_API_AND_OPERATOR_EXPERIENCE_CONTRACT.md"
    ).read_text(encoding="utf-8")

    north_star = "The user is not responsible for translating their intentions into the operational language of the system."
    progressive = "The interface reveals complexity as it becomes meaningful, rather than demanding that the user understand complexity before they can begin."

    for doc in (intent, v82, ui_contract):
        assert north_star in doc
        assert progressive in doc
    assert "INTENT.md" in readme
    assert progressive in readme


def test_dashboard_enforces_progressive_disclosure_until_meaningful() -> None:
    surface = (REPO_ROOT / "interface" / "components" / "soma" / "SomaOperatingSurface.tsx").read_text(encoding="utf-8")
    assert "const showCausalSummary = hasConversation || hasOrganizationContext || advancedMode;" in surface
    assert "const showEvidencePanel = hasOrganizationContext || advancedMode || Boolean(evidenceItems);" in surface

    home = (REPO_ROOT / "interface" / "components" / "dashboard" / "CentralSomaHome.tsx").read_text(encoding="utf-8")
    assert "{advancedMode ? <CentralActivityStream /> : null}" in home

    chat = (REPO_ROOT / "interface" / "components" / "dashboard" / "MissionControlChat.tsx").read_text(encoding="utf-8")
    assert "const showContextHeader =" in chat
