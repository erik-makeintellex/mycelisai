-- Rollback 018: Artifacts & Agent State
DROP INDEX IF EXISTS idx_agent_state_expires;
DROP INDEX IF EXISTS idx_agent_state_mission;
DROP TABLE IF EXISTS agent_state CASCADE;

DROP INDEX IF EXISTS idx_artifacts_status;
DROP INDEX IF EXISTS idx_artifacts_type;
DROP INDEX IF EXISTS idx_artifacts_agent;
DROP INDEX IF EXISTS idx_artifacts_team;
DROP INDEX IF EXISTS idx_artifacts_mission;
DROP TABLE IF EXISTS artifacts CASCADE;
