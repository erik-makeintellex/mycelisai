package mcp

import (
	"context"
	"fmt"
	"log"
	"sync"

	"github.com/google/uuid"
	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/mcp"
)

// ManagedClient wraps an active MCP client connection with its metadata.
type ManagedClient struct {
	ServerID  uuid.UUID
	Config    ServerConfig
	Client    *client.Client
	Tools     []mcp.Tool
	Connected bool
	cancel    context.CancelFunc
}

// ClientPool manages live MCP client connections with thread-safe access.
type ClientPool struct {
	mu      sync.RWMutex
	clients map[uuid.UUID]*ManagedClient
	service *Service // reference to the DB service for status updates + tool caching
}

// NewClientPool creates a new pool that uses the given service for persistence.
func NewClientPool(svc *Service) *ClientPool {
	return &ClientPool{
		clients: make(map[uuid.UUID]*ManagedClient),
		service: svc,
	}
}

// Connect establishes a live MCP connection for the given server config.
// Stdio subprocesses run under a pool-owned background context so they stay
// alive after an HTTP install request returns and are terminated only on
// Disconnect or ShutdownAll.
func (p *ClientPool) Connect(ctx context.Context, cfg ServerConfig) error {
	p.closeExistingClient(cfg.ID)

	stderrOut, err := p.connectOnce(ctx, cfg)
	if err != nil && maybePurgeCorruptNPXCache(cfg, stderrOut) {
		_, err = p.connectOnce(ctx, cfg)
	}
	return err
}

func (p *ClientPool) connectOnce(ctx context.Context, cfg ServerConfig) (string, error) {
	t, stdioTransport, err := buildMCPTransport(cfg)
	if err != nil {
		_ = updateMCPStatusDetached(p.service, cfg.ID, "error", err.Error())
		return "", fmt.Errorf("create transport for %s: %w", cfg.Name, err)
	}

	c := client.NewClient(t)
	procCtx, procCancel := newMCPProcessContext()
	cleanupFailed := func() {
		procCancel()
		_ = c.Close()
	}

	if err := c.Start(procCtx); err != nil {
		cleanupFailed()
		_ = updateMCPStatusDetached(p.service, cfg.ID, "error", fmt.Sprintf("start: %v", err))
		return "", fmt.Errorf("start mcp client for %s: %w", cfg.Name, err)
	}

	var stderrBuf *stderrCapture
	if stdioTransport != nil {
		stderrBuf = startStderrCapture(stdioTransport.Stderr())
	}

	initCtx, initCancel := withMCPInitTimeout(ctx)
	defer initCancel()

	initReq := mcp.InitializeRequest{
		Params: mcp.InitializeParams{
			ClientInfo: mcp.Implementation{
				Name:    "mycelis-core",
				Version: "0.7.0",
			},
		},
	}
	if _, err := c.Initialize(initCtx, initReq); err != nil {
		cleanupFailed()
		stderrText := stderrBuf.String()
		errSummary := formatMCPErrorWithStderr("initialize", err, stderrText)
		_ = updateMCPStatusDetached(p.service, cfg.ID, "error", errSummary)
		return stderrText, fmt.Errorf("initialize mcp session for %s: %s", cfg.Name, errSummary)
	}

	toolsResult, err := c.ListTools(initCtx, mcp.ListToolsRequest{})
	if err != nil {
		cleanupFailed()
		stderrText := stderrBuf.String()
		errSummary := formatMCPErrorWithStderr("list tools", err, stderrText)
		_ = updateMCPStatusDetached(p.service, cfg.ID, "error", errSummary)
		return stderrText, fmt.Errorf("discover tools for %s: %s", cfg.Name, errSummary)
	}

	tools := toolsResult.Tools
	toolDefs, err := convertTools(cfg.ID, tools)
	if err != nil {
		cleanupFailed()
		_ = updateMCPStatusDetached(p.service, cfg.ID, "error", fmt.Sprintf("convert tools: %v", err))
		return stderrBuf.String(), fmt.Errorf("convert tools for %s: %w", cfg.Name, err)
	}

	if err := cacheMCPToolsDetached(p.service, cfg.ID, toolDefs); err != nil {
		cleanupFailed()
		_ = updateMCPStatusDetached(p.service, cfg.ID, "error", fmt.Sprintf("cache tools: %v", err))
		return stderrBuf.String(), fmt.Errorf("cache tools for %s: %w", cfg.Name, err)
	}

	if err := updateMCPStatusDetached(p.service, cfg.ID, "connected", ""); err != nil {
		cleanupFailed()
		return stderrBuf.String(), fmt.Errorf("update status for %s: %w", cfg.Name, err)
	}

	p.mu.Lock()
	p.clients[cfg.ID] = &ManagedClient{
		ServerID:  cfg.ID,
		Config:    cfg,
		Client:    c,
		Tools:     tools,
		Connected: true,
		cancel:    procCancel,
	}
	p.mu.Unlock()

	log.Printf("mcp pool: connected to %s (%s), discovered %d tools", cfg.Name, cfg.ID, len(tools))
	return stderrBuf.String(), nil
}

func (p *ClientPool) closeExistingClient(serverID uuid.UUID) {
	p.mu.Lock()
	existing, ok := p.clients[serverID]
	if ok {
		delete(p.clients, serverID)
	}
	p.mu.Unlock()
	if ok && existing != nil {
		if existing.cancel != nil {
			existing.cancel()
		}
		_ = existing.Client.Close()
	}
}

// Disconnect closes the MCP client for the given server and removes it from the pool.
func (p *ClientPool) Disconnect(serverID uuid.UUID) error {
	p.mu.Lock()
	mc, ok := p.clients[serverID]
	if !ok {
		p.mu.Unlock()
		return fmt.Errorf("mcp client %s not found in pool", serverID)
	}
	delete(p.clients, serverID)
	p.mu.Unlock()

	if mc.cancel != nil {
		mc.cancel()
	}
	if err := mc.Client.Close(); err != nil {
		log.Printf("mcp pool: error closing client %s: %v", serverID, err)
	}

	_ = updateMCPStatusDetached(p.service, serverID, "stopped", "")
	log.Printf("mcp pool: disconnected %s", serverID)
	return nil
}

// CallTool invokes a tool on the specified MCP server and returns the result.
func (p *ClientPool) CallTool(ctx context.Context, serverID uuid.UUID, toolName string, args map[string]any) (*mcp.CallToolResult, error) {
	p.mu.RLock()
	mc, ok := p.clients[serverID]
	p.mu.RUnlock()

	if !ok {
		return nil, fmt.Errorf("mcp client %s not found in pool", serverID)
	}
	if !mc.Connected {
		return nil, fmt.Errorf("mcp client %s is not connected", serverID)
	}

	req := mcp.CallToolRequest{}
	req.Params.Name = toolName
	req.Params.Arguments = args

	result, err := mc.Client.CallTool(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("call tool %q on %s: %w", toolName, serverID, err)
	}

	return result, nil
}

// DiscoverTools re-discovers tools from the specified MCP server,
// updates the database cache, and returns the discovered tools.
func (p *ClientPool) DiscoverTools(ctx context.Context, serverID uuid.UUID) ([]mcp.Tool, error) {
	p.mu.RLock()
	mc, ok := p.clients[serverID]
	p.mu.RUnlock()

	if !ok {
		return nil, fmt.Errorf("mcp client %s not found in pool", serverID)
	}
	if !mc.Connected {
		return nil, fmt.Errorf("mcp client %s is not connected", serverID)
	}

	toolsResult, err := mc.Client.ListTools(ctx, mcp.ListToolsRequest{})
	if err != nil {
		return nil, fmt.Errorf("discover tools for %s: %w", serverID, err)
	}

	tools := toolsResult.Tools
	toolDefs, err := convertTools(serverID, tools)
	if err != nil {
		return nil, fmt.Errorf("convert tools for %s: %w", serverID, err)
	}

	if err := cacheMCPToolsDetached(p.service, serverID, toolDefs); err != nil {
		return nil, fmt.Errorf("cache tools for %s: %w", serverID, err)
	}

	p.mu.Lock()
	mc.Tools = tools
	p.mu.Unlock()

	log.Printf("mcp pool: re-discovered %d tools for %s", len(tools), serverID)
	return tools, nil
}

// ReconnectAll attempts to reconnect all servers in the given configs list.
// Servers with status "stopped" are skipped. Errors are logged but do not
// prevent other servers from reconnecting (best-effort recovery).
func (p *ClientPool) ReconnectAll(ctx context.Context, configs []ServerConfig) {
	for _, cfg := range configs {
		if cfg.Status == "stopped" {
			log.Printf("mcp pool: skipping stopped server %s (%s)", cfg.Name, cfg.ID)
			continue
		}
		if ctx.Err() != nil {
			log.Printf("mcp pool: context cancelled, aborting reconnect")
			return
		}

		log.Printf("mcp pool: reconnecting to %s (%s)", cfg.Name, cfg.ID)
		connectCtx, cancel := context.WithTimeout(ctx, mcpInstallConnectTimeout)
		err := p.Connect(connectCtx, cfg)
		cancel()
		if err != nil {
			log.Printf("mcp pool: failed to reconnect %s (%s): %v", cfg.Name, cfg.ID, err)
		}
	}
}

// ShutdownAll closes all active MCP client connections and clears the pool.
func (p *ClientPool) ShutdownAll() {
	p.mu.Lock()
	defer p.mu.Unlock()

	for id, mc := range p.clients {
		if mc.cancel != nil {
			mc.cancel()
		}
		if err := mc.Client.Close(); err != nil {
			log.Printf("mcp pool: error closing client %s during shutdown: %v", id, err)
		} else {
			log.Printf("mcp pool: closed client %s", id)
		}
	}

	p.clients = make(map[uuid.UUID]*ManagedClient)
	log.Printf("mcp pool: all clients shut down")
}
