-- Rollback 003: Mission Hierarchy
DROP INDEX IF EXISTS idx_teams_path;
DROP INDEX IF EXISTS idx_teams_parent_id;
DROP INDEX IF EXISTS idx_teams_mission_id;

ALTER TABLE IF EXISTS teams
    DROP COLUMN IF EXISTS path,
    DROP COLUMN IF EXISTS parent_id,
    DROP COLUMN IF EXISTS mission_id;

DROP TABLE IF EXISTS missions CASCADE;
