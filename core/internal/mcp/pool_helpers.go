package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/mark3labs/mcp-go/mcp"
)

const (
	mcpConnectTimeout        = 15 * time.Second
	mcpInstallConnectTimeout = 90 * time.Second
	mcpDBStatusTimeout       = 5 * time.Second
)

func withMCPConnectTimeout(ctx context.Context, fn func(context.Context) error) error {
	connectCtx, cancel := context.WithTimeout(ctx, mcpConnectTimeout)
	defer cancel()
	return fn(connectCtx)
}

// newMCPProcessContext creates a pool-owned background context for long-lived
// stdio MCP child processes so they are never killed when an HTTP request ends.
func newMCPProcessContext() (context.Context, context.CancelFunc) {
	return context.WithCancel(context.Background())
}

// withMCPInitTimeout returns a bounded context for MCP Initialize + ListTools.
// If the caller already set a deadline it is honored; otherwise cold npx
// package downloads get up to mcpInstallConnectTimeout (90s).
func withMCPInitTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	if ctx == nil {
		return context.WithTimeout(context.Background(), mcpInstallConnectTimeout)
	}
	if _, hasDeadline := ctx.Deadline(); hasDeadline {
		return context.WithCancel(ctx)
	}
	return context.WithTimeout(ctx, mcpInstallConnectTimeout)
}

func updateMCPStatusDetached(svc *Service, serverID uuid.UUID, status, errMsg string) error {
	if svc == nil {
		return nil
	}
	dbCtx, cancel := context.WithTimeout(context.Background(), mcpDBStatusTimeout)
	defer cancel()
	if err := svc.UpdateStatus(dbCtx, serverID, status, errMsg); err != nil {
		log.Printf("mcp pool: failed to update status for %s: %v", serverID, err)
		return err
	}
	return nil
}

func cacheMCPToolsDetached(svc *Service, serverID uuid.UUID, defs []ToolDef) error {
	if svc == nil {
		return nil
	}
	dbCtx, cancel := context.WithTimeout(context.Background(), mcpDBStatusTimeout)
	defer cancel()
	return svc.CacheTools(dbCtx, serverID, defs)
}

func convertTools(serverID uuid.UUID, tools []mcp.Tool) ([]ToolDef, error) {
	defs := make([]ToolDef, 0, len(tools))
	for _, t := range tools {
		schemaBytes, err := json.Marshal(t.InputSchema)
		if err != nil {
			return nil, fmt.Errorf("marshal input schema for tool %q: %w", t.Name, err)
		}
		defs = append(defs, ToolDef{
			ServerID:    serverID,
			Name:        t.Name,
			Description: t.Description,
			InputSchema: json.RawMessage(schemaBytes),
		})
	}
	return defs, nil
}
