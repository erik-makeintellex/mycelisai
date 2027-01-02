from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]


def test_wave4_a2a_package_and_routes_exist():
    routes = (ROOT / "core/internal/server/admin_routes.go").read_text(encoding="utf-8")
    for route in [
        "GET /.well-known/agent-card.json",
        "POST /api/v1/a2a/rpc",
        "POST /api/v1/a2a/messages",
        "POST /api/v1/a2a/messages:stream",
        "GET /api/v1/a2a/tasks/{id}",
        "GET /api/v1/a2a/tasks/{id}/subscribe",
        "GET /api/v1/telemetry/genai",
    ]:
        assert route in routes, f"missing Wave 4 route: {route}"

    auth_go = (ROOT / "core/internal/server/auth.go").read_text(encoding="utf-8")
    assert "MYCELIS_A2A_PUBLIC_CARD" in auth_go

    gw = (ROOT / "core/internal/server/a2a_gateway.go").read_text(encoding="utf-8")
    stream_gw = (ROOT / "core/internal/server/a2a_streaming.go").read_text(encoding="utf-8")
    assert "requireA2AVersion" in gw
    assert "resolveValidatedProjectContext" in gw
    assert "InferWithContract" in gw
    assert "InferStreamWithContract" in stream_gw
    assert "run.TenantID" in gw


def test_wave4_otel_genai_projector_and_redaction():
    types_go = (ROOT / "core/internal/telemetry/genai_types.go").read_text(encoding="utf-8")
    for attr in [
        "gen_ai.operation.name",
        "gen_ai.provider.name",
        "gen_ai.request.model",
        "gen_ai.usage.input_tokens",
        "gen_ai.usage.output_tokens",
        "gen_ai.usage.reasoning.output_tokens",
        "mcp.method.name",
        "mycelis.event_id",
        "mycelis.run_id",
    ]:
        assert attr in types_go, f"missing GenAI attribute {attr}"

    admin_go = (ROOT / "core/internal/server/admin.go").read_text(encoding="utf-8")
    assert "evStore.Subscribe(genaiProjector.HandleEvent)" in admin_go


def test_wave4_contract_doc_and_300_line_budget():
    contract = ROOT / "docs/architecture-library/V8_3_A2A_AND_OTEL_GENAI_CONTRACT.md"
    assert contract.exists(), "Wave 4 contract doc missing"
    assert "A2A v1.0" in contract.read_text(encoding="utf-8")

    for path in [
        ROOT / "core/internal/a2a/types.go",
        ROOT / "core/internal/a2a/agent_card.go",
        ROOT / "core/internal/a2a/service.go",
        ROOT / "core/internal/telemetry/genai_types.go",
        ROOT / "core/internal/telemetry/projector.go",
        ROOT / "core/internal/telemetry/otlp_exporter.go",
        ROOT / "core/internal/server/a2a_gateway.go",
        ROOT / "core/internal/server/a2a_streaming.go",
        ROOT / "core/internal/events/store.go",
    ]:
        lines = path.read_text(encoding="utf-8").splitlines()
        assert len(lines) <= 300, f"{path} exceeds 300 lines ({len(lines)})"
