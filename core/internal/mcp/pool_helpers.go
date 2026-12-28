package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/mark3labs/mcp-go/client/transport"
	"github.com/mark3labs/mcp-go/mcp"
)

const (
	mcpConnectTimeout        = 15 * time.Second
	mcpInstallConnectTimeout = 180 * time.Second
	mcpDBStatusTimeout       = 5 * time.Second
	mcpStderrCaptureLimit    = 2048
	mcpErrorSummaryLimit     = 240
)

var corruptNPXPathPattern = regexp.MustCompile(`(/[^\s'":]+/_npx/[A-Za-z0-9._-]+)/node_modules/`)

type stderrCapture struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func startStderrCapture(r io.Reader) *stderrCapture {
	if r == nil {
		return nil
	}
	capBuf := &stderrCapture{}
	go func() {
		tmp := make([]byte, 512)
		for {
			n, err := r.Read(tmp)
			if n > 0 {
				capBuf.append(tmp[:n])
			}
			if err != nil {
				return
			}
		}
	}()
	return capBuf
}

func (s *stderrCapture) append(chunk []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.buf.Len() >= mcpStderrCaptureLimit {
		return
	}
	remaining := mcpStderrCaptureLimit - s.buf.Len()
	if len(chunk) > remaining {
		chunk = chunk[:remaining]
	}
	_, _ = s.buf.Write(chunk)
}

func (s *stderrCapture) String() string {
	if s == nil {
		return ""
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return strings.TrimSpace(s.buf.String())
}

func buildMCPTransport(cfg ServerConfig) (transport.Interface, *transport.Stdio, error) {
	switch cfg.Transport {
	case "stdio":
		envSlice := make([]string, 0, len(cfg.Env))
		for k, v := range cfg.Env {
			envSlice = append(envSlice, k+"="+v)
		}
		stdio := transport.NewStdio(cfg.Command, envSlice, cfg.Args...)
		return stdio, stdio, nil
	case "sse":
		t, err := transport.NewStreamableHTTP(cfg.URL)
		if err != nil {
			return nil, nil, fmt.Errorf("transport init: %w", err)
		}
		return t, nil, nil
	default:
		return nil, nil, fmt.Errorf("unsupported transport type: %s", cfg.Transport)
	}
}

func formatMCPErrorWithStderr(stage string, err error, stderr string) string {
	base := fmt.Sprintf("%s: %v", stage, err)
	detail := summarizeMCPStderr(stderr)
	if detail == "" {
		return base
	}
	combined := fmt.Sprintf("%s (%s)", base, detail)
	if len(combined) > mcpErrorSummaryLimit {
		return combined[:mcpErrorSummaryLimit-3] + "..."
	}
	return combined
}

func summarizeMCPStderr(stderr string) string {
	if strings.TrimSpace(stderr) == "" {
		return ""
	}
	lines := strings.Split(stderr, "\n")
	var fallback string
	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "npm warn ") {
			continue
		}
		lower := strings.ToLower(line)
		if strings.Contains(lower, "error") || strings.Contains(lower, "cannot find module") || strings.Contains(lower, "404") || strings.Contains(lower, "not found") {
			return line
		}
		if fallback == "" {
			fallback = line
		}
	}
	return fallback
}

func extractCorruptNPXCacheDir(stderr string) string {
	if !strings.Contains(stderr, "Cannot find module") && !strings.Contains(stderr, "ERR_MODULE_NOT_FOUND") {
		return ""
	}
	match := corruptNPXPathPattern.FindStringSubmatch(stderr)
	if len(match) < 2 {
		return ""
	}
	cleaned := filepath.Clean(match[1])
	if !strings.Contains(cleaned, string(filepath.Separator)+"_npx"+string(filepath.Separator)) {
		return ""
	}
	if strings.Contains(cleaned, "..") {
		return ""
	}
	return cleaned
}

func maybePurgeCorruptNPXCache(cfg ServerConfig, stderr string) bool {
	if cfg.Command != "npx" {
		return false
	}
	dir := extractCorruptNPXCacheDir(stderr)
	if dir == "" {
		return false
	}
	if err := os.RemoveAll(dir); err != nil {
		log.Printf("mcp pool: failed to purge corrupt npx cache %s for %s: %v", dir, cfg.Name, err)
		return false
	}
	log.Printf("mcp pool: purged corrupt npx cache %s for %s; retrying connect once", dir, cfg.Name)
	return true
}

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
// package downloads get up to mcpInstallConnectTimeout (180s).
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
