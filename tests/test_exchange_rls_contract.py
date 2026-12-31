from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]

EXCHANGE_RLS_TABLES = [
    "exchange_channels",
    "exchange_threads",
    "exchange_items",
]


def test_migration_047_exchange_rls_up_and_down_parity():
    up_path = ROOT / "core" / "migrations" / "047_exchange_rls_isolation.up.sql"
    down_path = ROOT / "core" / "migrations" / "047_exchange_rls_isolation.down.sql"

    assert up_path.exists(), "Migration 047 up SQL is required"
    assert down_path.exists(), "Migration 047 down SQL rollback is required"

    up_sql = up_path.read_text(encoding="utf-8")
    down_sql = down_path.read_text(encoding="utf-8")

    assert "ENABLE ROW LEVEL SECURITY" in up_sql
    assert "FORCE ROW LEVEL SECURITY" in up_sql
    assert "CREATE POLICY mycelis_tenant_isolation" in up_sql
    assert "idx_exchange_channels_tenant_name" in up_sql

    assert "DISABLE ROW LEVEL SECURITY" in down_sql
    assert "NO FORCE ROW LEVEL SECURITY" in down_sql

    for tbl in EXCHANGE_RLS_TABLES:
        assert f"'{tbl}'" in up_sql
        assert f"'{tbl}'" in down_sql


def test_exchange_service_and_http_enforce_tenant_isolation():
    tenant_scope_go = (ROOT / "core" / "internal" / "exchange" / "tenant_scope.go").read_text(encoding="utf-8")
    search_go = (ROOT / "core" / "internal" / "exchange" / "search.go").read_text(encoding="utf-8")
    server_ex_go = (ROOT / "core" / "internal" / "server" / "exchange.go").read_text(encoding="utf-8")

    assert "ApplySessionTenantTx" in tenant_scope_go
    assert "EffectiveTenantID" in tenant_scope_go
    assert "SemanticSearchWithOptions" in search_go
    assert '"tenant_id"' in search_go
    assert "requireExchangeCaller" in server_ex_go
    assert "Cross-tenant exchange query denied" in server_ex_go
