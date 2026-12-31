from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]

RLS_TABLES = [
    "context_vectors",
    "agent_memories",
    "organizations",
    "conversation_turns",
    "mission_runs",
    "mission_events",
    "run_steps",
    "run_checkpoints",
    "collaboration_groups",
    "trigger_rules",
    "operator_templates",
]


def test_migration_044_rls_up_and_down_parity():
    up_path = ROOT / "core" / "migrations" / "044_rls_tenant_isolation.up.sql"
    down_path = ROOT / "core" / "migrations" / "044_rls_tenant_isolation.down.sql"

    assert up_path.exists(), "Migration 044 up SQL is required"
    assert down_path.exists(), "Migration 044 down SQL rollback is required"

    up_sql = up_path.read_text(encoding="utf-8")
    down_sql = down_path.read_text(encoding="utf-8")

    assert "ENABLE ROW LEVEL SECURITY" in up_sql
    assert "FORCE ROW LEVEL SECURITY" in up_sql
    assert "CREATE POLICY mycelis_tenant_isolation" in up_sql
    assert "mycelis_current_tenant()" in up_sql
    assert "app.current_tenant" in up_sql

    assert "DISABLE ROW LEVEL SECURITY" in down_sql
    assert "NO FORCE ROW LEVEL SECURITY" in down_sql
    assert "DROP POLICY IF EXISTS mycelis_tenant_isolation" in down_sql

    for table in RLS_TABLES:
        assert f"'{table}'" in up_sql, f"Table {table} missing from Migration 044 up RLS list"
        assert f"'{table}'" in down_sql, f"Table {table} missing from Migration 044 down RLS list"


def test_pre_retrieval_scoping_and_auth_tenant_propagation():
    rls_go = (ROOT / "core" / "internal" / "memory" / "rls_scope.go").read_text(encoding="utf-8")
    search_go = (ROOT / "core" / "internal" / "server" / "memory_search.go").read_text(encoding="utf-8")
    auth_go = (ROOT / "core" / "internal" / "server" / "auth.go").read_text(encoding="utf-8")

    assert "AuthorizeRetrievalOptions" in rls_go
    assert "ApplySessionTenantTx" in rls_go
    assert "set_config('app.current_tenant'" in rls_go
    assert "ErrCrossTenantAccessDenied" in rls_go

    assert "memory.AuthorizeRetrievalOptions" in search_go
    assert "http.StatusForbidden" in search_go
    assert "runs.WithTenantID" in auth_go
    assert "EffectiveTenantID" in auth_go
