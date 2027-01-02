from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]


def test_migration_048_project_continuity_up_down_and_rls():
    up_path = ROOT / "core" / "migrations" / "048_project_continuity.up.sql"
    down_path = ROOT / "core" / "migrations" / "048_project_continuity.down.sql"

    assert up_path.exists(), "Migration 048 up SQL is required"
    assert down_path.exists(), "Migration 048 down SQL rollback is required"

    up_sql = up_path.read_text(encoding="utf-8")
    down_sql = down_path.read_text(encoding="utf-8")

    for token in [
        "CREATE TABLE IF NOT EXISTS project_threads",
        "ALTER TABLE conversation_turns",
        "ADD COLUMN IF NOT EXISTS project_id UUID",
        "ALTER TABLE project_threads ENABLE ROW LEVEL SECURITY",
        "ALTER TABLE project_threads FORCE ROW LEVEL SECURITY",
        "CREATE POLICY mycelis_tenant_isolation ON project_threads",
    ]:
        assert token in up_sql, f"Missing {token!r} in Migration 048 up SQL"

    assert "DROP TABLE IF EXISTS project_threads" in down_sql
    assert "DROP COLUMN IF EXISTS project_id" in down_sql


def test_p2_project_context_assembly_and_thread_isolation_contract():
    ctx_go = (ROOT / "core" / "internal" / "server" / "project_context.go").read_text(encoding="utf-8")
    chat_go = (ROOT / "core" / "internal" / "server" / "cognitive_chat_handler.go").read_text(encoding="utf-8")
    stream_go = (ROOT / "core" / "internal" / "server" / "chat_stream.go").read_text(encoding="utf-8")
    mission_slice = (ROOT / "interface" / "store" / "cortexStoreMissionChatSlice.ts").read_text(encoding="utf-8")
    threads_slice = (ROOT / "interface" / "store" / "cortexStoreProjectThreadsSlice.ts").read_text(encoding="utf-8")

    assert "resolveValidatedProjectContext" in ctx_go
    assert "SUBORDINATE TO SYSTEM GOVERNANCE" in ctx_go
    assert "AuthorizeRetrievalOptions" in ctx_go
    assert "ArbitrateVectorResults" in ctx_go
    assert "resolveValidatedProjectContext" in chat_go
    assert "resolveValidatedProjectContext" in stream_go
    assert "project_id: activeProjectId" in mission_slice
    assert "createProjectThread" in threads_slice
