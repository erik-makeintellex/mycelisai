-- Rollback 015: Fix Provider IPv4
-- Revert 127.0.0.1 back to localhost/v1 (014 baseline).
UPDATE llm_providers
SET base_url = 'http://localhost:11434/v1'
WHERE id = 'local-ollama-dev'
  AND base_url = 'http://127.0.0.1:11434/v1';
