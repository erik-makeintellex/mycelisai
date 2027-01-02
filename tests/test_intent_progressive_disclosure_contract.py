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
    emergent_org = "The organization becomes a consequence of purpose, rather than a prerequisite for expressing it."

    for doc in (intent, v82, ui_contract):
        assert north_star in doc
        assert progressive in doc
    assert "Intent formation" in intent
    assert "Collaborative understanding" in intent
    assert "Governed manifestation" in intent
    assert emergent_org in intent
    assert emergent_org in v82
    assert "INTENT.md" in readme
    assert progressive in readme


def test_three_state_adaptive_workspace_and_quiet_chrome_contracts() -> None:
    surface = (REPO_ROOT / "interface" / "components" / "soma" / "SomaOperatingSurface.tsx").read_text(encoding="utf-8")
    assert "deriveSomaWorkspaceState" in surface
    assert "data-workspace-state={workspaceState}" in surface
    assert "SomaManifestationPanel" in surface
    assert "SomaCausalSummary" not in surface

    chat = (REPO_ROOT / "interface" / "components" / "dashboard" / "MissionControlChat.tsx").read_text(encoding="utf-8")
    views = (REPO_ROOT / "interface" / "components" / "dashboard" / "MissionControlChatViews.tsx").read_text(encoding="utf-8")
    assert "IntentFormationCanvas" in chat
    assert "SomaInlineActivity" in chat
    assert "What do you want to accomplish?" in views
    assert 'variant="hero"' in views

    header = (REPO_ROOT / "interface" / "components" / "soma" / "SomaHeader.tsx").read_text(encoding="utf-8")
    assert "What do you want to accomplish?" in header
    assert "What do you want Soma to do?" not in header
    assert 'data-testid="soma-operational-status-toggle"' in header

    home = (REPO_ROOT / "interface" / "components" / "dashboard" / "CentralSomaHome.tsx").read_text(encoding="utf-8")
    assert "OrganizationContextSelector" in home
    assert "Create or open AI Organizations" not in home
    assert "{advancedMode ? <CentralActivityStream /> : null}" in home

    rail = (REPO_ROOT / "interface" / "components" / "shell" / "ZoneA_Rail.tsx").read_text(encoding="utf-8")
    assert 'data-testid="nav-builder-workspace-toggle"' in rail
    assert "Manage" in rail
    assert "ZoneAProjectsSection" in rail


def test_emergent_organization_and_collaborative_understanding_contracts() -> None:
    emergent_go = (REPO_ROOT / "core" / "internal" / "server" / "cognitive_emergent_org.go").read_text(encoding="utf-8")
    assert "func isExploratoryUnderstandingRequest(" in emergent_go
    assert "func hasOrganizationFormationIntent(" in emergent_go
    assert "func (s *AdminServer) executeCreateOrganizationPlannedCall(" in emergent_go

    cognitive_go = (REPO_ROOT / "core" / "internal" / "server" / "cognitive.go").read_text(encoding="utf-8")
    assert '"create_organization":' in cognitive_go
    assert "isExploratoryUnderstandingRequest(text)" in cognitive_go

    confirm_go = (REPO_ROOT / "core" / "internal" / "server" / "templates_confirm_action.go").read_text(encoding="utf-8")
    assert '"organization"' in confirm_go

    panel = (REPO_ROOT / "interface" / "components" / "soma" / "SomaManifestationPanel.tsx").read_text(encoding="utf-8")
    assert "resolveVisibleManifestationAspects" in panel
    core_aspects = (
        REPO_ROOT / "interface" / "components" / "soma" / "manifestation" / "CoreManifestationAspects.tsx"
    ).read_text(encoding="utf-8")
    assert 'testId="manifestation-organizations-section"' in core_aspects

    exec_slice = (REPO_ROOT / "interface" / "store" / "cortexStoreProposalExecutionSlice.ts").read_text(encoding="utf-8")
    assert "rememberLastOrganization" in exec_slice

