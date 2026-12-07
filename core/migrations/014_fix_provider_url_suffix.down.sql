-- Rollback 014: Fix LLM Provider URL Suffix
-- Revert /v1 suffix appended by migration 014.
UPDATE llm_providers
SET base_url = 'http://localhost:11434'
WHERE id = 'local-ollama-dev'
  AND base_url = 'http://localhost:11434/v1';
