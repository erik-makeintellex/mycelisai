from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]


def test_slice_d6_protocol_topics_and_events():
    topics = (ROOT / "core/pkg/protocol/topics.go").read_text(encoding="utf-8")
    for const in [
        "TopicExecNodeRegister",
        "TopicExecNodeHeartbeat",
        "TopicExecNodeDispatchFmt",
        "TopicExecNodeResultFmt",
    ]:
        assert const in topics, f"missing Slice D6 topic {const}"

    events = (ROOT / "core/pkg/protocol/events.go").read_text(encoding="utf-8")
    for const in [
        "EventExecNodeRegistered",
        "EventExecNodeDispatched",
        "EventExecNodeCompleted",
        "EventExecNodeFailed",
    ]:
        assert const in events, f"missing Slice D6 event {const}"


def test_slice_d6_routes_and_security_guards():
    routes = (ROOT / "core/internal/server/admin_routes.go").read_text(encoding="utf-8")
    for route in [
        "GET /api/v1/execution-nodes",
        "POST /api/v1/execution-nodes/register",
        "POST /api/v1/execution-nodes/{id}/heartbeat",
        "POST /api/v1/execution-nodes/dispatch",
    ]:
        assert route in routes, f"missing Slice D6 route {route}"

    handler = (ROOT / "core/internal/server/distributed_nodes.go").read_text(encoding="utf-8")
    assert 'RequireMinimumRole(w, r, "admin", "")' in handler
    assert 'HasMinimumRole(identity, "admin")' in handler
    assert "resolveValidatedProjectContext(" in handler


def test_slice_d6_contract_doc_and_300_line_budget():
    contract = ROOT / "docs/architecture-library/V8_3_DISTRIBUTED_EXECUTION_CONTRACT.md"
    assert contract.exists(), "Slice D6 contract doc missing"
    assert "Execution Nodes" in contract.read_text(encoding="utf-8")

    for path in [
        ROOT / "core/internal/distributed/types.go",
        ROOT / "core/internal/distributed/registry.go",
        ROOT / "core/internal/distributed/dispatcher.go",
        ROOT / "core/internal/server/distributed_nodes.go",
    ]:
        lines = path.read_text(encoding="utf-8").splitlines()
        assert len(lines) <= 300, f"{path} exceeds 300 lines ({len(lines)})"
