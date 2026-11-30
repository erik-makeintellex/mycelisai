DROP INDEX IF EXISTS idx_agent_memories_visibility;
DROP INDEX IF EXISTS idx_agent_memories_scope_created;

ALTER TABLE agent_memories
    DROP COLUMN IF EXISTS visibility,
    DROP COLUMN IF EXISTS run_id,
    DROP COLUMN IF EXISTS agent_id,
    DROP COLUMN IF EXISTS team_id,
    DROP COLUMN IF EXISTS tenant_id;
