-- Rollback 019: Agent Memories
DROP INDEX IF EXISTS idx_agent_memories_content_trgm;
DROP INDEX IF EXISTS idx_agent_memories_category;
DROP TABLE IF EXISTS agent_memories CASCADE;
