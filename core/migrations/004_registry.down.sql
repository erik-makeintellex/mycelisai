-- Rollback 004: Connector & Blueprint Registry
DROP TABLE IF EXISTS blueprints CASCADE;
DROP TABLE IF EXISTS active_connectors CASCADE;
DROP TABLE IF EXISTS connector_templates CASCADE;
