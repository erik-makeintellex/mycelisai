# V8.3 Streaming Cognitive Router & Parallel Tool Dispatch Contract
> Navigation: [Project README](../../README.md) | [Docs Home](../README.md) | [Architecture Library](ARCHITECTURE_LIBRARY_INDEX.md)

> Status: Canonical (Wave 3 Implemented)
> Last Updated: 2026-12-31
> Owners: Team C (Runtime/Cognitive), Team D (Interface/API)

## Table of Contents

- [Purpose](#purpose)
- [Streaming Cognitive Router](#streaming-cognitive-router)
- [Bounded Concurrent Read-Only Tool Fan-Out](#bounded-concurrent-read-only-tool-fan-out)
- [SSE Endpoint & Wave 4 Readiness](#sse-endpoint--wave-4-readiness)
- [Verification Gates](#verification-gates)

## Purpose

Wave 3 removes blocking turn latency across inference and multi-read ReAct steps while preserving all fail-closed governance and disclosure boundaries:
1. Incremental token, thinking, and mid-stream tool-call streaming across Ollama (`/api/chat` NDJSON) and OpenAI/vLLM (SSE), with transparent fallback for non-streaming adapters.
2. Bounded parallel execution of safe read-only tool batches with deterministic result ordering while keeping every mutating or unrecognized tool serialized behind CE-1 approval gates.

## Streaming Cognitive Router

Implemented in `core/internal/cognitive/` (`streaming.go`, `ollama_stream.go`, `openai_stream.go`):
- `StreamingLLMProvider` defines `InferStream(ctx, prompt, opts, onChunk)` emitting typed `StreamChunk` events (`token`, `thinking`, `tool_call`, `tool_status`, `done`, `error`).
- `Router.InferStreamWithContract` enforces `evaluateOutboundDisclosure` **before** opening any outbound stream, blocking unauthorized remote disclosure fail-closed with `DisclosureBlockedError`.
- `OllamaAdapter.InferStream` streams native `/api/chat` NDJSON frames with string `think` effort, pinned `keep_alive`, `num_ctx`, and native Harmony mid-stream tool-call extraction.
- `OpenAIAdapter.InferStream` streams OpenAI/vLLM SSE deltas and assembles incremental `delta.tool_calls` arguments mid-stream.

## Bounded Concurrent Read-Only Tool Fan-Out

Implemented in `core/internal/swarm/` (`parallel_tools.go`, `agent_tool_loop.go`):
- `IsReadOnlyTool` uses an explicit fail-closed allowlist (`search_memory`, `recall`, `read_file`, `list_files`, `consult_council`, `get_system_status`, `search_web`, `aetherrf_read_*`, etc.).
- `parseAllToolCalls` extracts multi-tool turns (`{"tool_calls":[...]}` or sequential `{"tool_call":{...}}` blocks).
- `DispatchReadOnlyBatch` runs multi-tool read-only batches concurrently in a bounded worker pool (default 4, max 8) while writing outcomes by original index so prompt re-injection is 100% deterministic.
- Any batch containing a mutating or unknown tool returns `ok=false` and falls back to strict sequential CE-1 execution.

## SSE Endpoint & Wave 4 Readiness

- `POST /api/v1/chat/stream` (`core/internal/server/chat_stream.go`) streams `text/event-stream` frames (`event: token`, `event: thinking`, `event: tool_call`, `event: done`, `event: error`), returning `403 Forbidden` before SSE headers if the outbound disclosure boundary blocks the request.
- This streaming transport directly underpins UI streaming integration and Wave 4 A2A `SendStreamingMessage`.

## Verification Gates

- `cd core && go test -count=1 ./internal/cognitive/... ./internal/swarm/... ./internal/server/...`
- `uv run pytest tests/test_wave3_streaming_parallel_contract.py`
- `uv run inv quality.max-lines --limit 300`
- `uv run inv logging.check-topics`
