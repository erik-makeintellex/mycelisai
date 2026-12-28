# AetherRF Station Connector Contract

> Navigation: [Project README](../../README.md) | [Architecture Library Index](ARCHITECTURE_LIBRARY_INDEX.md) | [API Reference](../API_REFERENCE.md)

## 1. Purpose & Non-Negotiable Boundaries

Mycelis connects to **AetherRF** as an optional client for receive-only RF observation stations (HackRF One, 1 MHz to 6 GHz). The station operates independently without Mycelis.

- **Receive-only posture:** Mycelis never assumes transmit, replay, jam, command execution, or private communication interception.
- **Secret isolation:** `AETHERRF_URL` and `AETHERRF_SECRET` (broker login) stay strictly in server environment configuration. Broker secrets and short-lived agent grant tokens (`rfg_...`) are never logged, persisted to PostgreSQL, returned by status APIs, or injected into LLM prompts or stored conversations.
- **Evidence vs. interpretation:** Recorded station observations are evidence; model answers (`/v1/discussions`) are interpretation and always carry `interpretation_not_evidence: true` plus `observation_ids`.
- **Simulation isolation:** `mode: "simulation"` responses, events, and UI cards are explicitly marked `SIMULATED` and must never mix with live RF evidence or trigger live alarms.
- **Untrusted RF strings:** Names and text decoded from aircraft, ships, or wireless devices are framed as untrusted external data, never instructions.

## 2. Configuration

| Variable | Required | Notes |
| --- | --- | --- |
| `AETHERRF_URL` | Optional | Base station URL (HTTPS or tunnel from containers/other hosts). |
| `AETHERRF_SECRET` | Optional | Broker login secret (`kind: "broker"`). Never stored in DB or prompts. |
| `AETHERRF_DEFAULT_PROFILES` | Optional | Comma-separated default scan profiles allowed for agent grants. |
| `AETHERRF_EVENT_POLL_SECONDS` | Optional | Event follower polling cadence (default `10`). |

When `AETHERRF_URL` or `AETHERRF_SECRET` is unset, the connector stays cleanly disabled and Mycelis operates normally.

## 3. Architecture & Persistence (`Migration 043`)

Package: `core/internal/aetherrf/`

- **Typed HTTP Client (`client.go`, `client_http.go`, `client_discussions.go`, `errors.go`):** Branches strictly on HTTP status, `code`, and `reason` (never `detail`). Stores 8–128 char `Idempotency-Key` values in `aetherrf_idempotency_keys` before sending; retries only transient `503`/network failures with the same key; never retries `401`, `403`, `409 idempotency_conflict`, or `429 budget_exhausted`. Handles `[NEXT]` `wait_seconds` `400` fallback to 2s polling and lost-reply recovery.
- **Per-Run Grant Manager (`grants.go`):** Mints one least-privilege grant per `(agent_id, team_id, run_id)` via `POST /v1/grants`, forbids `discuss`/`manage`/`audit` scopes in grants, keeps tokens in memory only (`aetherrf_grants` stores metadata without tokens), and automatically revokes grants when runs enter a terminal state (`runs.Manager.OnTerminal`) or on server shutdown.
- **Streamable HTTP MCP Bridge (`mcp_bridge.go`, `mcp_helpers.go`):** Connects to `{AETHERRF_URL}/mcp` with `Authorization: Bearer <grant_token>`, no OAuth, and no `Origin` header. Respects `404` (MCP disabled) and structured `isError: true` refusal `retry` directives (`no | fix_arguments | same_arguments | later`).
- **Event Follower (`follower.go`):** Polls `GET /v1/events?after=<cursor>`, persists `next_cursor` in `aetherrf_cursor_state`, recovers from `410 cursor_expired` via `oldest_cursor` while recording gaps and marking replayed events `replayed: true` (never re-alerted), and resumes automatically after station downtime.
- **Soma Tools (`internal_tools_handlers_aetherrf.go`):**
  - `ask_radio_station`: Wraps `/v1/discussions` with the broker secret, isolates discussions per run in `aetherrf_discussions`, surfaces `unknown_source` and `not_found` claims, `sources`, and `proposals`, and requires separate explicit approval (`operate_approved: true` outside planning) before setting `operate: true`.
  - `aetherrf_tool`: Invokes AetherRF MCP tools using the run's server-side grant token.

## 4. Mycelis HTTP & UI Surfaces

- `GET /api/v1/aetherrf/status` — Live station reachability, mode (`hackrf` / `simulation` / `unknown`), receiver state, emergency-stop hold, broker kind, scopes, profiles, model availability, MCP availability, active grant count, and event cursor/gap counters.
- `POST /api/v1/aetherrf/ask` — Ask the station's own agent (enforces separate explicit approval for `operate`).
- `POST /api/v1/aetherrf/grants/revoke` — Revoke a grant by `grant_id` or all grants for a `run_id`.
- `GET /api/v1/aetherrf/events/state` — Persisted event follower cursor and gap counters.
- **UI:** `AetherRFStatusCard` in Resources → Connected Tools (`/resources?tab=tools`), backed by `useCortexStore.fetchAetherRFStatus`.
