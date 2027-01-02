-- Migration 048: Slice P2 Persistent Project Continuity & Scoped Threads
--
-- Links optional project_id onto conversation_turns (preserving all legacy
-- unscoped conversations) and creates tenant-isolated project_threads with
-- forced PostgreSQL Row-Level Security (`mycelis_tenant_isolation`).

CREATE TABLE IF NOT EXISTS project_threads (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    tenant_id  TEXT NOT NULL DEFAULT 'default',
    session_id UUID NOT NULL,
    title      TEXT NOT NULL DEFAULT 'New thread' CHECK (char_length(trim(title)) BETWEEN 1 AND 180),
    status     TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'archived')),
    created_by TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, project_id, session_id)
);

CREATE INDEX IF NOT EXISTS idx_project_threads_tenant_project_updated
    ON project_threads(tenant_id, project_id, updated_at DESC);

ALTER TABLE conversation_turns
    ADD COLUMN IF NOT EXISTS project_id UUID REFERENCES projects(id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_conversation_turns_tenant_project_session
    ON conversation_turns(tenant_id, project_id, session_id, turn_index)
    WHERE project_id IS NOT NULL;

ALTER TABLE project_threads ENABLE ROW LEVEL SECURITY;
ALTER TABLE project_threads FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS mycelis_tenant_isolation ON project_threads;
CREATE POLICY mycelis_tenant_isolation ON project_threads
    USING (tenant_id = mycelis_current_tenant())
    WITH CHECK (tenant_id = mycelis_current_tenant());
