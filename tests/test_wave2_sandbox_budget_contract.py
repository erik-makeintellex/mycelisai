from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]


def test_migration_045_budget_ledgers_up_down_and_rls():
    up_path = ROOT / "core" / "migrations" / "045_wave2_budget_ledgers.up.sql"
    down_path = ROOT / "core" / "migrations" / "045_wave2_budget_ledgers.down.sql"

    assert up_path.exists(), "Migration 045 up SQL is required"
    assert down_path.exists(), "Migration 045 down SQL rollback is required"

    up_sql = up_path.read_text(encoding="utf-8")
    down_sql = down_path.read_text(encoding="utf-8")

    for token in [
        "CREATE TABLE IF NOT EXISTS run_budget_ledgers",
        "CREATE TABLE IF NOT EXISTS run_budget_charges",
        "max_tokens",
        "max_cost_usd",
        "max_wall_seconds",
        "paused_input_required",
        "ALTER TABLE run_budget_ledgers ENABLE ROW LEVEL SECURITY",
        "ALTER TABLE run_budget_ledgers FORCE ROW LEVEL SECURITY",
        "ALTER TABLE run_budget_charges ENABLE ROW LEVEL SECURITY",
        "ALTER TABLE run_budget_charges FORCE ROW LEVEL SECURITY",
    ]:
        assert token in up_sql, f"Missing {token!r} in Migration 045 up SQL"

    assert "DROP TABLE IF EXISTS run_budget_charges" in down_sql
    assert "DROP TABLE IF EXISTS run_budget_ledgers" in down_sql


def test_wave2_sandbox_and_trigger_budget_guard_contracts():
    provider_go = (ROOT / "core" / "internal" / "sandbox" / "provider.go").read_text(encoding="utf-8")
    worktree_go = (ROOT / "core" / "internal" / "sandbox" / "worktree.go").read_text(encoding="utf-8")
    container_go = (ROOT / "core" / "internal" / "sandbox" / "container.go").read_text(encoding="utf-8")
    budget_go = (ROOT / "core" / "internal" / "triggers" / "budget_ledger.go").read_text(encoding="utf-8")
    engine_go = (ROOT / "core" / "internal" / "triggers" / "engine.go").read_text(encoding="utf-8")
    contract_md = (
        ROOT / "docs" / "architecture-library" / "V8_3_SANDBOX_AND_BUDGET_GUARD_CONTRACT.md"
    ).read_text(encoding="utf-8")

    assert "ErrApprovalRequired" in provider_go
    assert "git" in worktree_go and "worktree" in worktree_go
    assert "--network" in container_go and "BoundaryLocal" in container_go
    assert "ErrBudgetPausedInputRequired" in budget_go
    assert "StatusInputRequired" in budget_go
    assert "checkBudgetGuard" in engine_go
    assert "Artifact Promotion Contract" in contract_md
