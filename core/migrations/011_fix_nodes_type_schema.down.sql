-- Rollback 011: Fix Nodes Schema Drift
DROP INDEX IF EXISTS idx_nodes_type;

ALTER TABLE IF EXISTS nodes
    DROP COLUMN IF EXISTS type;
