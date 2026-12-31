-- Migration 043: AetherRF receive-only radio station connector state
-- Stores idempotency keys, grant metadata (NEVER tokens or secrets),
-- discussion ownership isolation per Mycelis run/user, and event follower cursors.

CREATE TABLE IF NOT EXISTS aetherrf_idempotency_keys (
    key TEXT PRIMARY KEY,
    operation TEXT NOT NULL,
    request_hash TEXT NOT NULL,
    response_id TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'pending',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_aetherrf_idem_operation_created
    ON aetherrf_idempotency_keys (operation, created_at DESC);

CREATE TABLE IF NOT EXISTS aetherrf_grants (
    grant_id TEXT PRIMARY KEY,
    client_id TEXT NOT NULL DEFAULT '',
    agent_id TEXT NOT NULL,
    team_id TEXT NOT NULL,
    run_id TEXT NOT NULL,
    scopes JSONB NOT NULL DEFAULT '[]'::jsonb,
    profiles JSONB NOT NULL DEFAULT '[]'::jsonb,
    max_jobs INTEGER NOT NULL DEFAULT 0,
    jobs_used INTEGER NOT NULL DEFAULT 0,
    state TEXT NOT NULL DEFAULT 'active',
    idempotency_key TEXT NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_aetherrf_grants_run_state
    ON aetherrf_grants (run_id, state);

CREATE INDEX IF NOT EXISTS idx_aetherrf_grants_agent_run
    ON aetherrf_grants (agent_id, team_id, run_id);

CREATE TABLE IF NOT EXISTS aetherrf_discussions (
    discussion_id TEXT PRIMARY KEY,
    run_id TEXT NOT NULL DEFAULT '',
    team_id TEXT NOT NULL DEFAULT '',
    agent_id TEXT NOT NULL DEFAULT '',
    user_label TEXT NOT NULL DEFAULT '',
    observation_id TEXT NOT NULL DEFAULT '',
    question TEXT NOT NULL,
    state TEXT NOT NULL DEFAULT 'answering',
    simulated BOOLEAN NOT NULL DEFAULT FALSE,
    operate_approved BOOLEAN NOT NULL DEFAULT FALSE,
    idempotency_key TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_aetherrf_discussions_run
    ON aetherrf_discussions (run_id, created_at DESC);

CREATE TABLE IF NOT EXISTS aetherrf_cursor_state (
    station_key TEXT PRIMARY KEY,
    cursor TEXT NOT NULL DEFAULT '',
    last_event_at TIMESTAMPTZ,
    gaps_recorded INTEGER NOT NULL DEFAULT 0,
    last_gap_at TIMESTAMPTZ,
    last_gap_missed INTEGER NOT NULL DEFAULT 0,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
