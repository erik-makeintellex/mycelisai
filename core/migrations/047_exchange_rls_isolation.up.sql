-- Migration 047: Managed Exchange PostgreSQL RLS & Multi-Tenant Isolation
--
-- Remediates the confirmed multi-tenant exposure on exchange_channels,
-- exchange_threads, and exchange_items by adding indexed tenant_id columns,
-- scoping channel name uniqueness to (tenant_id, name), and enabling + forcing
-- PostgreSQL Row-Level Security (`mycelis_tenant_isolation`).

ALTER TABLE exchange_channels
    ADD COLUMN IF NOT EXISTS tenant_id TEXT NOT NULL DEFAULT 'default';

ALTER TABLE exchange_threads
    ADD COLUMN IF NOT EXISTS tenant_id TEXT NOT NULL DEFAULT 'default';

ALTER TABLE exchange_items
    ADD COLUMN IF NOT EXISTS tenant_id TEXT NOT NULL DEFAULT 'default';

ALTER TABLE exchange_channels
    DROP CONSTRAINT IF EXISTS exchange_channels_name_key;

CREATE UNIQUE INDEX IF NOT EXISTS idx_exchange_channels_tenant_name
    ON exchange_channels(tenant_id, name);

CREATE INDEX IF NOT EXISTS idx_exchange_threads_tenant_channel_updated
    ON exchange_threads(tenant_id, channel_id, updated_at DESC);

CREATE INDEX IF NOT EXISTS idx_exchange_items_tenant_channel_created
    ON exchange_items(tenant_id, channel_id, created_at DESC);

DO $$
DECLARE
    tbl TEXT;
    tables TEXT[] := ARRAY[
        'exchange_channels',
        'exchange_threads',
        'exchange_items'
    ];
BEGIN
    FOREACH tbl IN ARRAY tables LOOP
        IF to_regclass(tbl) IS NOT NULL THEN
            EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', tbl);
            EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', tbl);
            EXECUTE format('DROP POLICY IF EXISTS mycelis_tenant_isolation ON %I', tbl);
            EXECUTE format(
                'CREATE POLICY mycelis_tenant_isolation ON %I USING (tenant_id = mycelis_current_tenant()) WITH CHECK (tenant_id = mycelis_current_tenant())',
                tbl
            );
        END IF;
    END LOOP;
END $$;
