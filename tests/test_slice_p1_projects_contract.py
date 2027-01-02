from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]


def test_migration_046_projects_up_down_and_forced_rls():
    up_path = ROOT / "core" / "migrations" / "046_projects_foundation.up.sql"
    down_path = ROOT / "core" / "migrations" / "046_projects_foundation.down.sql"

    assert up_path.exists(), "Migration 046 up SQL is required"
    assert down_path.exists(), "Migration 046 down SQL rollback is required"

    up_sql = up_path.read_text(encoding="utf-8")
    down_sql = down_path.read_text(encoding="utf-8")

    for token in [
        "CREATE TABLE IF NOT EXISTS projects",
        "tenant_id",
        "organization_id",
        "instructions",
        "CHECK (status IN ('active', 'dormant', 'archived'))",
        "ALTER TABLE projects ENABLE ROW LEVEL SECURITY",
        "ALTER TABLE projects FORCE ROW LEVEL SECURITY",
        "CREATE POLICY mycelis_tenant_isolation ON projects",
    ]:
        assert token in up_sql, f"Missing {token!r} in Migration 046 up SQL"

    assert "DROP POLICY IF EXISTS mycelis_tenant_isolation ON projects" in down_sql
    assert "DROP TABLE IF EXISTS projects" in down_sql


def test_p1_projects_api_security_and_ui_honesty_contract():
    store_go = (ROOT / "core" / "internal" / "projects" / "store.go").read_text(encoding="utf-8")
    handler_go = (ROOT / "core" / "internal" / "server" / "projects.go").read_text(encoding="utf-8")
    routes_go = (ROOT / "core" / "internal" / "server" / "admin_routes.go").read_text(encoding="utf-8")
    rail_tsx = (ROOT / "interface" / "components" / "shell" / "ZoneA_Rail.tsx").read_text(encoding="utf-8")
    banner_tsx = (ROOT / "interface" / "components" / "projects" / "ActiveProjectBanner.tsx").read_text(encoding="utf-8")
    page_tsx = (ROOT / "interface" / "app" / "(app)" / "projects" / "page.tsx").read_text(encoding="utf-8")

    assert "ApplySessionTenantTx" in store_go
    assert "verifySameTenantOrganization" in store_go
    assert "requireProjectCaller" in handler_go
    assert 'POST /api/v1/projects/{id}/archive' in routes_go

    for label in ("Workspace", "Library", "Activity", "Manage"):
        assert label in rail_tsx
    assert "project-continuity-notice" in banner_tsx
    assert "bg-white" not in banner_tsx
    assert "bg-white" not in page_tsx
