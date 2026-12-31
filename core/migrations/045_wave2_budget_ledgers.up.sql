-- Migration 045: Wave 2 Hierarchical Economic Circuit Breakers (`run_budget_ledgers`)
--
-- Attaches kernel-enforced token, USD cost, and wall-time ceilings to each root
-- mission run so every delegated or trigger-spawned child run decrements the
-- shared parent ledger and pauses cleanly to INPUT_REQUIRED before runaway spend.

CREATE TABLE IF NOT EXISTS run_budget_ledgers (
    root_run_id      UUID PRIMARY KEY REFERENCES mission_runs(id) ON DELETE CASCADE,
    tenant_id        TEXT NOT NULL DEFAULT 'default',
    max_tokens       BIGINT NOT NULL DEFAULT 0 CHECK (max_tokens >= 0),
    used_tokens      BIGINT NOT NULL DEFAULT 0 CHECK (used_tokens >= 0),
    max_cost_usd     DOUBLE PRECISION NOT NULL DEFAULT 0 CHECK (max_cost_usd >= 0),
    used_cost_usd    DOUBLE PRECISION NOT NULL DEFAULT 0 CHECK (used_cost_usd >= 0),
    max_wall_seconds INTEGER NOT NULL DEFAULT 0 CHECK (max_wall_seconds >= 0),
    started_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    paused_at        TIMESTAMPTZ,
    pause_reason     TEXT,
    status           TEXT NOT NULL DEFAULT 'active'
                     CHECK (status IN ('active', 'paused_input_required', 'exhausted', 'completed')),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_run_budget_ledgers_tenant_status
    ON run_budget_ledgers(tenant_id, status, updated_at DESC);

CREATE TABLE IF NOT EXISTS run_budget_charges (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    root_run_id  UUID NOT NULL REFERENCES run_budget_ledgers(root_run_id) ON DELETE CASCADE,
    run_id       UUID NOT NULL REFERENCES mission_runs(id) ON DELETE CASCADE,
    tenant_id    TEXT NOT NULL DEFAULT 'default',
    source_agent TEXT NOT NULL DEFAULT '',
    tokens       BIGINT NOT NULL DEFAULT 0 CHECK (tokens >= 0),
    cost_usd     DOUBLE PRECISION NOT NULL DEFAULT 0 CHECK (cost_usd >= 0),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_run_budget_charges_root_created
    ON run_budget_charges(root_run_id, created_at DESC);

ALTER TABLE run_budget_ledgers ENABLE ROW LEVEL SECURITY;
ALTER TABLE run_budget_ledgers FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS mycelis_tenant_isolation ON run_budget_ledgers;
CREATE POLICY mycelis_tenant_isolation ON run_budget_ledgers
    USING (tenant_id = mycelis_current_tenant())
    WITH CHECK (tenant_id = mycelis_current_tenant());

ALTER TABLE run_budget_charges ENABLE ROW LEVEL SECURITY;
ALTER TABLE run_budget_charges FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS mycelis_tenant_isolation ON run_budget_charges;
CREATE POLICY mycelis_tenant_isolation ON run_budget_charges
    USING (tenant_id = mycelis_current_tenant())
    WITH CHECK (tenant_id = mycelis_current_tenant());
