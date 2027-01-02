from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]


def test_slice_p4_create_project_proposal_and_execution_wiring():
    proj_go = (ROOT / "core/internal/server/cognitive_emergent_project.go").read_text(encoding="utf-8")
    assert "hasProjectFormationIntent(" in proj_go
    assert "inferCreateProjectPlanCallFromRequest(" in proj_go
    assert "executeCreateProjectPlannedCall(" in proj_go
    assert "s.Projects.Create(" in proj_go

    cog_go = (ROOT / "core/internal/server/cognitive.go").read_text(encoding="utf-8")
    assert '"create_project":' in cog_go
    assert "hasProjectFormationIntent(" in cog_go

    confirm_go = (ROOT / "core/internal/server/templates_confirm_action.go").read_text(encoding="utf-8")
    assert 'data["project"] = createdProject' in confirm_go
    assert "executePlannedToolCallsOutcome(" in confirm_go

    exec_slice = (ROOT / "interface/store/cortexStoreProposalExecutionSlice.ts").read_text(encoding="utf-8")
    assert "extractFormedProjectFromConfirmResponse(" in exec_slice


def test_slice_p4_300_line_budget():
    for path in [
        ROOT / "core/internal/server/cognitive_emergent_project.go",
        ROOT / "core/internal/server/cognitive.go",
        ROOT / "core/internal/server/cognitive_emergent_org.go",
        ROOT / "core/internal/server/cognitive_tool_plan.go",
        ROOT / "core/internal/server/cognitive_proposal_display.go",
        ROOT / "core/internal/server/templates_execution.go",
        ROOT / "core/internal/server/templates_confirm_action.go",
        ROOT / "interface/store/cortexStoreProposalExecutionSlice.ts",
    ]:
        lines = path.read_text(encoding="utf-8").splitlines()
        assert len(lines) <= 300, f"{path} exceeds 300 lines ({len(lines)})"
