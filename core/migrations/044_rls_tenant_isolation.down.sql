-- Rollback Migration 044: PostgreSQL Row-Level Security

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
            EXECUTE format('DROP POLICY IF EXISTS mycelis_tenant_isolation ON %I', tbl);
            EXECUTE format('ALTER TABLE %I NO FORCE ROW LEVEL SECURITY', tbl);
            EXECUTE format('ALTER TABLE %I DISABLE ROW LEVEL SECURITY', tbl);
        END IF;
    END LOOP;
END $$;

DROP TRIGGER IF EXISTS trg_context_vectors_sync_tenant ON context_vectors;
DROP FUNCTION IF EXISTS mycelis_sync_context_vector_tenant();
DROP FUNCTION IF EXISTS mycelis_current_tenant();
DROP INDEX IF EXISTS idx_context_vectors_tenant_created;
ALTER TABLE context_vectors DROP COLUMN IF EXISTS tenant_id;
