-- Rollback Migration 050: SEC-03 Artifacts PostgreSQL Forced RLS

DROP POLICY IF EXISTS mycelis_tenant_isolation ON artifacts;
ALTER TABLE artifacts NO FORCE ROW LEVEL SECURITY;
ALTER TABLE artifacts DISABLE ROW LEVEL SECURITY;
DROP INDEX IF EXISTS idx_artifacts_tenant_created;
ALTER TABLE artifacts DROP COLUMN IF EXISTS tenant_id;
