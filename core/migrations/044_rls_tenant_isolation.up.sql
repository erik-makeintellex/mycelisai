-- Migration 044: PostgreSQL Row-Level Security (Priority D — Tenant & Memory Isolation)
--
-- Establishes database-enforced tenant isolation across all core operational,
-- organization, conversation, durable execution, and memory tables using
-- `app.current_tenant` session configuration (`set_config('app.current_tenant', ..., true)`).
-- Single-tenant deployments without an explicit session variable default safely to 'default'.

ALTER TABLE context_vectors
    ADD COLUMN IF NOT EXISTS tenant_id TEXT NOT NULL DEFAULT 'default';

UPDATE context_vectors
SET tenant_id = COALESCE(NULLIF(metadata->>'tenant_id', ''), 'default')
WHERE tenant_id = 'default'
  AND COALESCE(NULLIF(metadata->>'tenant_id', ''), 'default') <> 'default';

CREATE INDEX IF NOT EXISTS idx_context_vectors_tenant_created
    ON context_vectors(tenant_id, created_at DESC);

CREATE OR REPLACE FUNCTION mycelis_sync_context_vector_tenant() RETURNS TRIGGER AS $$
BEGIN
    IF COALESCE(NULLIF(NEW.tenant_id, ''), 'default') = 'default'
       AND COALESCE(NULLIF(NEW.metadata->>'tenant_id', ''), '') <> '' THEN
        NEW.tenant_id := NEW.metadata->>'tenant_id';
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_context_vectors_sync_tenant ON context_vectors;
CREATE TRIGGER trg_context_vectors_sync_tenant
    BEFORE INSERT OR UPDATE ON context_vectors
    FOR EACH ROW EXECUTE FUNCTION mycelis_sync_context_vector_tenant();

CREATE OR REPLACE FUNCTION mycelis_current_tenant() RETURNS TEXT AS $$
    SELECT COALESCE(NULLIF(current_setting('app.current_tenant', true), ''), 'default');
$$ LANGUAGE SQL STABLE;

DO $$
DECLARE
    tbl TEXT;
    tables TEXT[] := ARRAY[
        'context_vectors',
        'agent_memories',
        'organizations',
        'conversation_turns',
        'mission_runs',
        'mission_events',
        'run_steps',
        'run_checkpoints',
        'collaboration_groups',
        'trigger_rules',
        'operator_templates'
    ];
BEGIN
    FOREACH tbl IN ARRAY tables LOOP
        IF to_regclass(tbl) IS NOT NULL THEN
            EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', tbl);
            EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', tbl);
            EXECUTE format('DROP POLICY IF EXISTS mycelis_tenant_isolation ON %I', tbl);
            EXECUTE format(
                'CREATE POLICY mycelis_tenant_isolation ON %I USING (tenant_id = mycelis_current_tenant()) WITH CHECK (tenant_id = mycelis_current_tenant())',
                tbl
            );
        END IF;
    END LOOP;
END $$;
