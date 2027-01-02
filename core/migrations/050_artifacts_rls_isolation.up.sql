-- Migration 050: SEC-03 Artifacts PostgreSQL Forced RLS & Multi-Tenant Isolation
--
-- Adds indexed tenant_id ownership onto artifacts and enforces PostgreSQL
-- ENABLE + FORCE ROW LEVEL SECURITY (`mycelis_tenant_isolation`) so cross-tenant
-- artifact reads, downloads, listings, and status mutations fail closed.

ALTER TABLE artifacts
    ADD COLUMN IF NOT EXISTS tenant_id TEXT NOT NULL DEFAULT 'default';

CREATE INDEX IF NOT EXISTS idx_artifacts_tenant_created
    ON artifacts(tenant_id, created_at DESC);

ALTER TABLE artifacts ENABLE ROW LEVEL SECURITY;
ALTER TABLE artifacts FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS mycelis_tenant_isolation ON artifacts;
CREATE POLICY mycelis_tenant_isolation ON artifacts
    USING (tenant_id = mycelis_current_tenant())
    WITH CHECK (tenant_id = mycelis_current_tenant());
