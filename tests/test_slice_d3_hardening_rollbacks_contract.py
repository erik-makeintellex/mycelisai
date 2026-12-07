from __future__ import annotations

from pathlib import Path

from ops import logging as logging_tasks

ROOT = Path(__file__).resolve().parents[1]
MIGRATIONS_DIR = ROOT / "core" / "migrations"
VALUES_K3D = ROOT / "charts" / "mycelis-core" / "values-k3d.yaml"
ROUTER_GO = ROOT / "core" / "internal" / "router" / "router.go"


def test_all_up_migrations_have_matching_down_rollbacks():
    up_files = sorted(MIGRATIONS_DIR.glob("*.up.sql"))
    down_files = sorted(MIGRATIONS_DIR.glob("*.down.sql"))

    assert up_files, "Expected core/migrations/*.up.sql files to exist"

    up_stems = {p.name.removesuffix(".up.sql") for p in up_files}
    down_stems = {p.name.removesuffix(".down.sql") for p in down_files}

    missing_downs = sorted(up_stems - down_stems)
    orphan_downs = sorted(down_stems - up_stems)

    assert not missing_downs, f"Missing .down.sql rollback migrations: {missing_downs}"
    assert not orphan_downs, f"Orphan .down.sql files without matching .up.sql: {orphan_downs}"

    for down_file in down_files:
        raw = down_file.read_bytes()
        assert b"\r\n" not in raw, f"{down_file.name} must use LF line endings"
        text = raw.decode("utf-8").strip()
        assert text, f"{down_file.name} must not be empty"


def test_values_k3d_has_no_hardcoded_dev_api_key():
    text = VALUES_K3D.read_text(encoding="utf-8")

    assert "k3d-local-dev-key" not in text
    assert "coreAuth:\n  apiKey: \"\"" in text
    assert "MYCELIS_API_KEY" in text


def test_logging_default_topic_paths_covers_router_governance_and_triggers():
    roots = {part.strip() for part in logging_tasks.DEFAULT_TOPIC_PATHS.split(",") if part.strip()}

    required = {
        "core/internal/swarm",
        "core/internal/server",
        "core/internal/router",
        "core/internal/governance",
        "core/internal/triggers",
        "interface/store",
    }
    missing = sorted(required - roots)
    assert not missing, f"DEFAULT_TOPIC_PATHS missing required paths: {missing}"


def test_router_uses_protocol_topic_constants_without_hardcoded_swarm_literals():
    text = ROUTER_GO.read_text(encoding="utf-8")

    for constant in (
        "protocol.TopicSwarmWild",
        "protocol.TopicAuditPrefix",
        "protocol.TopicGovernanceNeeded",
        "protocol.TopicTeamAgentOutputFmt",
    ):
        assert constant in text, f"router.go must use {constant}"

    violations = logging_tasks._collect_topic_literal_violations([ROUTER_GO], allowed_files=set())
    assert not violations, f"router.go contains hardcoded swarm topic literals: {violations}"
