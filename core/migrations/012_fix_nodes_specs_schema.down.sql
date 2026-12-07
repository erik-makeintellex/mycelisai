-- Rollback 012: Fix Nodes Specs Schema
ALTER TABLE IF EXISTS nodes
    DROP COLUMN IF EXISTS specs;
