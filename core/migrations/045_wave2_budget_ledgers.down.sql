-- Rollback Migration 045: Wave 2 Hierarchical Economic Circuit Breakers

DROP POLICY IF EXISTS mycelis_tenant_isolation ON run_budget_charges;
ALTER TABLE IF EXISTS run_budget_charges NO FORCE ROW LEVEL SECURITY;
ALTER TABLE IF EXISTS run_budget_charges DISABLE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS mycelis_tenant_isolation ON run_budget_ledgers;
ALTER TABLE IF EXISTS run_budget_ledgers NO FORCE ROW LEVEL SECURITY;
ALTER TABLE IF EXISTS run_budget_ledgers DISABLE ROW LEVEL SECURITY;

DROP TABLE IF EXISTS run_budget_charges;
DROP TABLE IF EXISTS run_budget_ledgers;
