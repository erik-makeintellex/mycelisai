-- Rollback Migration 048: Slice P2 Persistent Project Continuity & Scoped Threads

DROP POLICY IF EXISTS mycelis_tenant_isolation ON project_threads;
ALTER TABLE IF EXISTS project_threads NO FORCE ROW LEVEL SECURITY;
ALTER TABLE IF EXISTS project_threads DISABLE ROW LEVEL SECURITY;

DROP INDEX IF EXISTS idx_conversation_turns_tenant_project_session;
ALTER TABLE conversation_turns DROP COLUMN IF EXISTS project_id;

DROP INDEX IF EXISTS idx_project_threads_tenant_project_updated;
DROP TABLE IF EXISTS project_threads;
