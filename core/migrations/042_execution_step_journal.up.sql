-- Migration 042: Execution Step Journal & Run Checkpoints (V8.3 Wave 1)
--
-- Pairs the append-only mission_events audit spine with a deterministic
-- step-level journal and hibernate/hydrate checkpoint table so paused or
-- restarted runs replay completed steps without re-paying LLM inference or
-- duplicating side effects.

CREATE TABLE IF NOT EXISTS run_steps (
    id               UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    run_id           UUID          NOT NULL REFERENCES mission_runs(id) ON DELETE CASCADE,
    tenant_id        VARCHAR(255)  NOT NULL DEFAULT 'default',
    step_index       INT           NOT NULL CHECK (step_index >= 0),
    idempotency_key  VARCHAR(128)  NOT NULL,
    step_kind        VARCHAR(40)   NOT NULL, -- llm_call | tool_call | proposal_gate | delegation
    actor_agent      VARCHAR(255),
    input_hash       CHAR(64)      NOT NULL, -- SHA-256 hex of canonicalized step input
    output_payload   JSONB         NOT NULL DEFAULT '{}'::jsonb,
    status           VARCHAR(32)   NOT NULL DEFAULT 'pending', -- pending | completed | suspended | failed
    input_tokens     INT           NOT NULL DEFAULT 0,
    output_tokens    INT           NOT NULL DEFAULT 0,
    reasoning_tokens INT           NOT NULL DEFAULT 0,
    cost_usd         NUMERIC(12,6) NOT NULL DEFAULT 0,
    mission_event_id UUID          REFERENCES mission_events(id),
    created_at       TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    completed_at     TIMESTAMPTZ,
    UNIQUE (run_id, step_index, idempotency_key)
);

CREATE INDEX IF NOT EXISTS idx_run_steps_run_order
    ON run_steps(run_id, step_index ASC, created_at ASC);

CREATE INDEX IF NOT EXISTS idx_run_steps_tenant_created
    ON run_steps(tenant_id, created_at DESC);

CREATE TABLE IF NOT EXISTS run_checkpoints (
    run_id          UUID         PRIMARY KEY REFERENCES mission_runs(id) ON DELETE CASCADE,
    tenant_id       VARCHAR(255) NOT NULL DEFAULT 'default',
    last_step_index INT          NOT NULL DEFAULT 0 CHECK (last_step_index >= 0),
    pause_reason    VARCHAR(64)  NOT NULL, -- proposal_gate | budget_ceiling | auth_required | restart
    resume_state    JSONB        NOT NULL DEFAULT '{}'::jsonb,
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_run_checkpoints_tenant
    ON run_checkpoints(tenant_id, updated_at DESC);

CREATE INDEX IF NOT EXISTS idx_mission_runs_tenant_status
    ON mission_runs(tenant_id, status);
