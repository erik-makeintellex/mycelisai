-- Rollback 013: Fix LLM Provider URL and Roles
-- Revert role mappings back to local-sovereign (006/009 baseline).
-- Note: local-ollama-dev base_url is intentionally not reverted to a hardcoded LAN IP.
UPDATE system_config
SET value = 'local-sovereign'
WHERE key IN (
    'role.architect',
    'role.coder',
    'role.sentry',
    'role.chat',
    'role.creative',
    'role.overseer'
) AND value = 'local-ollama-dev';
