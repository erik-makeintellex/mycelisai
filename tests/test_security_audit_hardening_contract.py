from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]


def test_migration_050_artifacts_forced_rls_and_rollback():
    up = ROOT / "core/migrations/050_artifacts_rls_isolation.up.sql"
    down = ROOT / "core/migrations/050_artifacts_rls_isolation.down.sql"
    assert up.exists(), "Migration 050 up SQL missing"
    assert down.exists(), "Migration 050 down SQL missing"

    sql_up = up.read_text(encoding="utf-8")
    assert "ALTER TABLE artifacts" in sql_up
    assert "tenant_id TEXT NOT NULL DEFAULT 'default'" in sql_up
    assert "ENABLE ROW LEVEL SECURITY" in sql_up
    assert "FORCE ROW LEVEL SECURITY" in sql_up
    assert "mycelis_current_tenant()" in sql_up

    sql_down = down.read_text(encoding="utf-8")
    assert "DROP POLICY IF EXISTS mycelis_tenant_isolation ON artifacts" in sql_down


def test_sec01_sec04_sec05_disclosure_and_admin_rbac_guards():
    infer_go = (ROOT / "core/internal/server/cognitive_infer.go").read_text(encoding="utf-8")
    assert "HasMinimumRole(identity, \"admin\")" in infer_go
    assert "InferWithContract(" in infer_go
    assert "IsDisclosureBlocked(" in infer_go

    stream_go = (ROOT / "core/internal/server/chat_stream.go").read_text(encoding="utf-8")
    assert 'HasMinimumRole(identity, "admin") && projectCtx == nil' in stream_go

    brains_go = (ROOT / "core/internal/server/brains.go").read_text(encoding="utf-8")
    assert brains_go.count("requireAdminIfAuthenticated(") >= 5

    gov_go = (ROOT / "core/internal/server/governance.go").read_text(encoding="utf-8")
    assert gov_go.count("requireAdminIfAuthenticated(") >= 2

    types_go = (ROOT / "core/internal/cognitive/types.go").read_text(encoding="utf-8")
    assert 'AuthKeyEnv   string `yaml:"api_key_env,omitempty" json:"-"`' in types_go


def test_sec02_sec03_tenant_tx_wiring_and_300_line_budget():
    for path in [
        ROOT / "core/internal/runs/tenant_scope.go",
        ROOT / "core/internal/memory/rls_tx.go",
        ROOT / "core/internal/artifacts/tenant_scope.go",
        ROOT / "core/internal/artifacts/listing.go",
        ROOT / "core/internal/artifacts/service.go",
        ROOT / "core/internal/server/artifacts.go",
        ROOT / "core/internal/server/artifacts_download.go",
        ROOT / "core/internal/server/cognitive_infer.go",
        ROOT / "core/internal/server/cognitive_status_config.go",
        ROOT / "core/internal/server/runs.go",
        ROOT / "core/internal/server/conversations.go",
        ROOT / "core/internal/server/organization_store_postgres.go",
    ]:
        lines = path.read_text(encoding="utf-8").splitlines()
        assert len(lines) <= 300, f"{path} exceeds 300 lines ({len(lines)})"
