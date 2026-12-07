-- Rollback 017: Agent Catalogue
DROP INDEX IF EXISTS idx_agent_catalogue_role;
DROP TABLE IF EXISTS agent_catalogue CASCADE;
