-- Rollback Migration 047: Managed Exchange PostgreSQL RLS & Multi-Tenant Isolation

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
            EXECUTE format('DROP POLICY IF EXISTS mycelis_tenant_isolation ON %I', tbl);
            EXECUTE format('ALTER TABLE %I NO FORCE ROW LEVEL SECURITY', tbl);
            EXECUTE format('ALTER TABLE %I DISABLE ROW LEVEL SECURITY', tbl);
        END IF;
    END LOOP;
END $$;

DROP INDEX IF EXISTS idx_exchange_items_tenant_channel_created;
DROP INDEX IF EXISTS idx_exchange_threads_tenant_channel_updated;
DROP INDEX IF EXISTS idx_exchange_channels_tenant_name;

ALTER TABLE exchange_items DROP COLUMN IF EXISTS tenant_id;
ALTER TABLE exchange_threads DROP COLUMN IF EXISTS tenant_id;
ALTER TABLE exchange_channels DROP COLUMN IF EXISTS tenant_id;
ALTER TABLE exchange_channels ADD CONSTRAINT exchange_channels_name_key UNIQUE (name);
