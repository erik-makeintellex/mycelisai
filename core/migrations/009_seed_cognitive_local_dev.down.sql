-- Rollback 009: Seed Cognitive Registry for Local Development
DELETE FROM system_config
WHERE key IN ('role.chat', 'role.creative', 'role.overseer')
  AND value = 'local-sovereign';

UPDATE llm_providers
SET config = '{}'::jsonb
WHERE id = 'local-sovereign'
  AND config = '{"model_id": "qwen2.5-coder:7b"}'::jsonb;

DELETE FROM llm_providers
WHERE id = 'local-ollama-dev';
