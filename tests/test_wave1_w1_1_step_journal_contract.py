from __future__ import annotations

from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
UP_SQL = ROOT / "core" / "migrations" / "042_execution_step_journal.up.sql"
DOWN_SQL = ROOT / "core" / "migrations" / "042_execution_step_journal.down.sql"
EVENTS_GO = ROOT / "core" / "pkg" / "protocol" / "events.go"
ROUTER_GO = ROOT / "core" / "internal" / "cognitive" / "router.go"


def test_migration_042_step_journal_and_rollback_contract():
    assert UP_SQL.exists(), "042_execution_step_journal.up.sql missing"
    assert DOWN_SQL.exists(), "042_execution_step_journal.down.sql missing"

    up_raw = UP_SQL.read_bytes()
    down_raw = DOWN_SQL.read_bytes()
    assert b"\r\n" not in up_raw and b"\r\n" not in down_raw

    up_text = up_raw.decode("utf-8")
    for token in (
        "CREATE TABLE IF NOT EXISTS run_steps",
        "UNIQUE (run_id, step_index, idempotency_key)",
        "input_hash",
        "output_payload",
        "mission_event_id",
        "CREATE TABLE IF NOT EXISTS run_checkpoints",
        "idx_mission_runs_tenant_status",
    ):
        assert token in up_text, f"Migration 042 up missing `{token}`"

    down_text = down_raw.decode("utf-8")
    for token in (
        "DROP TABLE IF EXISTS run_checkpoints",
        "DROP TABLE IF EXISTS run_steps",
        "DROP INDEX IF EXISTS idx_mission_runs_tenant_status",
    ):
        assert token in down_text, f"Migration 042 down missing `{token}`"


def test_protocol_events_and_router_decomposition_for_w1_1():
    events_text = EVENTS_GO.read_text(encoding="utf-8")
    for const_name in (
        "EventStepRecorded",
        "EventRunHibernated",
        "EventRunHydrated",
    ):
        assert const_name in events_text, f"events.go missing {const_name}"

    router_lines = len(ROUTER_GO.read_text(encoding="utf-8").splitlines())
    assert router_lines < 200, f"router.go should stay <200 LOC after W1.1 split (got {router_lines})"
