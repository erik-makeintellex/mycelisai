-- Rollback Migration 049: Slice P3 Governed Project-to-Channel Subscriptions

DROP POLICY IF EXISTS mycelis_tenant_isolation ON project_channel_subscriptions;
DROP INDEX IF EXISTS idx_project_channel_subs_tenant_channel_status;
DROP INDEX IF EXISTS idx_project_channel_subs_tenant_project_status;
DROP TABLE IF EXISTS project_channel_subscriptions;
