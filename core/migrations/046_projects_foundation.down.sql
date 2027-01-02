-- Rollback Migration 046: Slice P1 Durable Projects Foundation

DROP POLICY IF EXISTS mycelis_tenant_isolation ON projects;
ALTER TABLE IF EXISTS projects NO FORCE ROW LEVEL SECURITY;
ALTER TABLE IF EXISTS projects DISABLE ROW LEVEL SECURITY;
DROP INDEX IF EXISTS idx_projects_tenant_org;
DROP INDEX IF EXISTS idx_projects_tenant_status_updated;
DROP TABLE IF EXISTS projects;
