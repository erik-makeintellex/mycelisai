from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]


def test_wave3_streaming_cognitive_router_and_sse_contract():
    streaming_go = (ROOT / "core" / "internal" / "cognitive" / "streaming.go").read_text(encoding="utf-8")
    ollama_stream_go = (ROOT / "core" / "internal" / "cognitive" / "ollama_stream.go").read_text(encoding="utf-8")
    openai_stream_go = (ROOT / "core" / "internal" / "cognitive" / "openai_stream.go").read_text(encoding="utf-8")
    chat_stream_go = (ROOT / "core" / "internal" / "server" / "chat_stream.go").read_text(encoding="utf-8")
    routes_go = (ROOT / "core" / "internal" / "server" / "admin_routes.go").read_text(encoding="utf-8")

    assert "InferStreamWithContract" in streaming_go
    assert "evaluateOutboundDisclosure" in streaming_go
    assert "InferStream(" in ollama_stream_go and "StreamEventToolCall" in ollama_stream_go
    assert "InferStream(" in openai_stream_go and "CreateChatCompletionStream" in openai_stream_go
    assert "text/event-stream" in chat_stream_go and "IsDisclosureBlocked" in chat_stream_go
    assert '"/api/v1/chat/stream"' in routes_go


def test_wave3_parallel_readonly_tools_and_docs_contract():
    parallel_go = (ROOT / "core" / "internal" / "swarm" / "parallel_tools.go").read_text(encoding="utf-8")
    loop_go = (ROOT / "core" / "internal" / "swarm" / "agent_tool_loop.go").read_text(encoding="utf-8")
    contract_md = (
        ROOT / "docs" / "architecture-library" / "V8_3_STREAMING_AND_PARALLEL_TOOLS_CONTRACT.md"
    ).read_text(encoding="utf-8")

    assert "DispatchReadOnlyBatch" in parallel_go
    assert "IsReadOnlyTool" in parallel_go
    assert "AllReadOnlyTools" in parallel_go
    assert "executeReadOnlyBatch" in loop_go
    assert "Bounded Concurrent Read-Only Tool Fan-Out" in contract_md
