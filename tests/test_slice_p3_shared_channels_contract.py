from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]


def test_migration_049_project_channel_subscriptions_rls_and_rollback():
    up_path = ROOT / "core/migrations/049_project_channel_subscriptions.up.sql"
    down_path = ROOT / "core/migrations/049_project_channel_subscriptions.down.sql"
    assert up_path.exists(), "Migration 049 up SQL missing"
    assert down_path.exists(), "Migration 049 down rollback SQL missing"

    up_sql = up_path.read_text(encoding="utf-8")
    assert "CREATE TABLE IF NOT EXISTS project_channel_subscriptions" in up_sql
    assert "REFERENCES projects(id)" in up_sql
    assert "REFERENCES exchange_channels(id)" in up_sql
    assert "UNIQUE (tenant_id, project_id, channel_id)" in up_sql
    assert "ENABLE ROW LEVEL SECURITY" in up_sql
    assert "FORCE ROW LEVEL SECURITY" in up_sql
    assert "mycelis_current_tenant()" in up_sql

    down_sql = down_path.read_text(encoding="utf-8")
    assert "DROP TABLE IF EXISTS project_channel_subscriptions" in down_sql


def test_projects_subscriptions_store_enforces_same_tenant_and_revocation():
    sub_go = (ROOT / "core/internal/projects/subscriptions.go").read_text(encoding="utf-8")
    assert "ErrUnauthorizedChannel" in sub_go
    assert "ErrSubscriptionNotFound" in sub_go
    assert "ActiveChannelIDs(" in sub_go
    assert "SubscribeChannel(" in sub_go
    assert "RevokeChannelSubscription(" in sub_go
    assert "FROM exchange_channels" in sub_go
    assert "c.tenant_id = s.tenant_id" in sub_go
    assert "status = 'revoked'" in sub_go


def test_server_shared_channel_routes_and_server_derived_recall():
    routes = (ROOT / "core/internal/server/admin_routes.go").read_text(encoding="utf-8")
    assert 'GET /api/v1/projects/{id}/channels' in routes
    assert 'POST /api/v1/projects/{id}/channels' in routes
    assert 'DELETE /api/v1/projects/{id}/channels/{channelId}' in routes

    handler = (ROOT / "core/internal/server/project_subscriptions.go").read_text(encoding="utf-8")
    assert "s.Projects.ActiveChannelIDs(" in handler
    assert "memory.AuthorizeRetrievalOptions(" in handler
    assert "AllowedChannelIDs: allowedChannelIDs" in handler
    assert "[SHARED CHANNEL KNOWLEDGE — EXPLICITLY SUBSCRIBED CHANNELS]" in handler

    pctx = (ROOT / "core/internal/server/project_context.go").read_text(encoding="utf-8")
    assert "s.recallSubscribedSharedChannelKnowledge(" in pctx


def test_slice_p3_ui_and_300_line_budget():
    files = [
        ROOT / "core/internal/projects/subscriptions.go",
        ROOT / "core/internal/server/project_subscriptions.go",
        ROOT / "core/internal/server/project_context.go",
        ROOT / "interface/store/cortexStoreProjectChannelsSlice.ts",
        ROOT / "interface/components/projects/ProjectChannelsModal.tsx",
        ROOT / "interface/components/projects/ActiveProjectBanner.tsx",
        ROOT / "interface/app/(app)/projects/page.tsx",
    ]
    for path in files:
        text = path.read_text(encoding="utf-8")
        lines = text.splitlines()
        assert len(lines) <= 300, f"{path} exceeds 300 lines ({len(lines)})"
        if path.suffix in {".ts", ".tsx"}:
            assert "bg-white" not in text, f"{path} violates Midnight Cortex token policy (bg-white)"
