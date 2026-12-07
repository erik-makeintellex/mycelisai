-- Rollback 016: MCP Registry
DROP INDEX IF EXISTS idx_mcp_tools_name;
DROP INDEX IF EXISTS idx_mcp_tools_server;
DROP TABLE IF EXISTS mcp_tools CASCADE;
DROP TABLE IF EXISTS mcp_servers CASCADE;
