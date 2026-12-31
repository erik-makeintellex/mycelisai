-- Migration 046: Slice P1 Durable Projects Foundation
--
-- Establishes durable, tenant-owned Project contexts with optional same-tenant
-- organization linkage, non-destructive archival lifecycle, and forced
-- PostgreSQL Row-Level Security (`mycelis_tenant_isolation`).

CREATE TABLE IF NOT EXISTS projects (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       TEXT NOT NULL DEFAULT 'default',
    organization_id UUID REFERENCES organizations(id) ON DELETE SET NULL,
    name            TEXT NOT NULL CHECK (char_length(trim(name)) BETWEEN 1 AND 160),
    purpose         TEXT NOT NULL DEFAULT '',
    instructions    TEXT NOT NULL DEFAULT '',
    status          TEXT NOT NULL DEFAULT 'active'
                    CHECK (status IN ('active', 'dormant', 'archived')),
    created_by      TEXT NOT NULL DEFAULT '',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_projects_tenant_status_updated
    ON projects(tenant_id, status, updated_at DESC);

CREATE INDEX IF NOT EXISTS idx_projects_tenant_org
    ON projects(tenant_id, organization_id)
    WHERE organization_id IS NOT NULL;

ALTER TABLE projects ENABLE ROW LEVEL SECURITY;
ALTER TABLE projects FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS mycelis_tenant_isolation ON projects;
CREATE POLICY mycelis_tenant_isolation ON projects
    USING (tenant_id = mycelis_current_tenant())
    WITH CHECK (tenant_id = mycelis_current_tenant());
