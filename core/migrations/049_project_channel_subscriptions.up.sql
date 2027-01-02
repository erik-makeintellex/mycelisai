-- Migration 049: Slice P3 Governed Project-to-Channel Subscriptions
--
-- Establishes explicit, tenant-scoped associations between durable Projects
-- and Managed Exchange channels with forced PostgreSQL Row-Level Security
-- (`mycelis_tenant_isolation`) so shared recall derives AllowedChannelIDs
-- strictly from active server-side subscriptions and revocations take effect
-- immediately without duplicating exchange records.

CREATE TABLE IF NOT EXISTS project_channel_subscriptions (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id     TEXT NOT NULL DEFAULT 'default',
    project_id    UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    channel_id    UUID NOT NULL REFERENCES exchange_channels(id) ON DELETE CASCADE,
    status        TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'revoked')),
    subscribed_by TEXT NOT NULL DEFAULT '',
    revoked_by    TEXT NOT NULL DEFAULT '',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    revoked_at    TIMESTAMPTZ,
    UNIQUE (tenant_id, project_id, channel_id)
);

CREATE INDEX IF NOT EXISTS idx_project_channel_subs_tenant_project_status
    ON project_channel_subscriptions(tenant_id, project_id, status);

CREATE INDEX IF NOT EXISTS idx_project_channel_subs_tenant_channel_status
    ON project_channel_subscriptions(tenant_id, channel_id, status);

ALTER TABLE project_channel_subscriptions ENABLE ROW LEVEL SECURITY;
ALTER TABLE project_channel_subscriptions FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS mycelis_tenant_isolation ON project_channel_subscriptions;
CREATE POLICY mycelis_tenant_isolation ON project_channel_subscriptions
    USING (tenant_id = mycelis_current_tenant())
    WITH CHECK (tenant_id = mycelis_current_tenant());
