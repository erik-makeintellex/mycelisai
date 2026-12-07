-- Rollback 010: Mission Activation State
DROP INDEX IF EXISTS idx_missions_status;

ALTER TABLE IF EXISTS missions
    DROP COLUMN IF EXISTS activated_at,
    DROP COLUMN IF EXISTS status;
