package aetherrf

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"

	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/client/transport"
	mcptypes "github.com/mark3labs/mcp-go/mcp"
)

// MCPRefusalPolicy captures the structured retry directive returned when an
// AetherRF MCP tool call responds with isError: true.
type MCPRefusalPolicy struct {
	IsError bool   `json:"is_error"`
	Retry   string `json:"retry,omitempty"` // no | fix_arguments | same_arguments | later
	Reason  string `json:"reason,omitempty"`
	Code    string `json:"code,omitempty"`
	Message string `json:"message,omitempty"`
}

// MCPToolResult wraps an AetherRF MCP tool response with evidence guardrails:
// explicit simulated/live mode flag, observation_id extraction, refusal retry
// guidance, and untrusted external data framing for decoded RF identifiers.
type MCPToolResult struct {
	Tool                 string            `json:"tool"`
	GrantID              string            `json:"grant_id,omitempty"`
	Mode                 string            `json:"mode,omitempty"`
	Simulated            bool              `json:"simulated"`
	ObservationID        string            `json:"observation_id,omitempty"`
	IsError              bool              `json:"is_error"`
	Refusal              *MCPRefusalPolicy `json:"refusal,omitempty"`
	StructuredContent    any               `json:"structured_content,omitempty"`
	Text                 string            `json:"text,omitempty"`
	UntrustedDataNotice  string            `json:"untrusted_data_notice"`
	EvidenceBoundaryNote string            `json:"evidence_boundary_note"`
}

// MCPBridge connects Mycelis agents to {AETHERRF_URL}/mcp over Streamable HTTP
// using each agent run's short-lived grant token in Authorization: Bearer.
// No OAuth and no Origin header are sent. Tokens are kept exclusively in memory.
type MCPBridge struct {
	cfg        Config
	httpClient *http.Client
	mu         sync.Mutex
	sessions   map[string]*client.Client // grantID -> initialized MCP client
}

// NewMCPBridge creates a Streamable HTTP MCP bridge for AetherRF.
func NewMCPBridge(cfg Config, httpClient *http.Client) *MCPBridge {
	norm := cfg.Normalized()
	if httpClient == nil {
		httpClient = &http.Client{Timeout: norm.HTTPTimeout}
	}
	return &MCPBridge{
		cfg:        norm,
		httpClient: httpClient,
		sessions:   make(map[string]*client.Client),
	}
}

func (b *MCPBridge) endpointURL() string {
	return strings.TrimRight(b.cfg.BaseURL, "/") + "/mcp"
}

// CheckEnabled probes {AETHERRF_URL}/mcp with the given credential.
// Returns (false, nil) on HTTP 404 (owner has not enabled MCP).
func (b *MCPBridge) CheckEnabled(ctx context.Context, bearerToken string) (bool, error) {
	if !b.cfg.Enabled() {
		return false, ErrNotConfigured
	}
	if bearerToken == "" {
		bearerToken = b.cfg.Secret
	}
	c, err := b.dialClient(ctx, bearerToken)
	if err != nil {
		if isMCPNotFoundError(err) {
			return false, nil
		}
		return false, err
	}
	_ = c.Close()
	return true, nil
}

// ListTools lists only the MCP tools authorized for the given grant lease.
func (b *MCPBridge) ListTools(ctx context.Context, lease *GrantLease) ([]mcptypes.Tool, error) {
	c, err := b.getOrDial(ctx, lease)
	if err != nil {
		return nil, err
	}
	res, err := c.ListTools(ctx, mcptypes.ListToolsRequest{})
	if err != nil {
		return nil, classifyMCPError(err, lease.Token())
	}
	return res.Tools, nil
}

// CallTool invokes an AetherRF MCP tool using the lease's grant token.
// Obeys the contract refusal policy and never leaks grant tokens in outputs.
func (b *MCPBridge) CallTool(ctx context.Context, lease *GrantLease, toolName string, args map[string]any, stationMode string) (MCPToolResult, error) {
	c, err := b.getOrDial(ctx, lease)
	if err != nil {
		return MCPToolResult{}, err
	}

	req := mcptypes.CallToolRequest{}
	req.Params.Name = strings.TrimSpace(toolName)
	if args == nil {
		args = map[string]any{}
	}
	req.Params.Arguments = args

	rawRes, err := c.CallTool(ctx, req)
	if err != nil {
		b.CloseGrant(lease.Grant.ID)
		return MCPToolResult{}, classifyMCPError(err, lease.Token())
	}

	return wrapMCPToolResult(toolName, lease.Grant.ID, stationMode, rawRes), nil
}

// CloseGrant closes and drops the MCP session associated with a revoked grant.
func (b *MCPBridge) CloseGrant(grantID string) {
	b.mu.Lock()
	c, ok := b.sessions[grantID]
	if ok {
		delete(b.sessions, grantID)
	}
	b.mu.Unlock()
	if ok && c != nil {
		_ = c.Close()
	}
}

// CloseAll terminates all open per-grant MCP sessions.
func (b *MCPBridge) CloseAll() {
	b.mu.Lock()
	all := b.sessions
	b.sessions = make(map[string]*client.Client)
	b.mu.Unlock()
	for _, c := range all {
		if c != nil {
			_ = c.Close()
		}
	}
}

func (b *MCPBridge) getOrDial(ctx context.Context, lease *GrantLease) (*client.Client, error) {
	if lease == nil || lease.Token() == "" {
		return nil, ErrUnauthenticated
	}
	b.mu.Lock()
	existing := b.sessions[lease.Grant.ID]
	b.mu.Unlock()
	if existing != nil {
		return existing, nil
	}

	c, err := b.dialClient(ctx, lease.Token())
	if err != nil {
		return nil, err
	}

	b.mu.Lock()
	b.sessions[lease.Grant.ID] = c
	b.mu.Unlock()
	return c, nil
}

func (b *MCPBridge) dialClient(ctx context.Context, bearerToken string) (*client.Client, error) {
	if !b.cfg.Enabled() {
		return nil, ErrNotConfigured
	}
	t, err := transport.NewStreamableHTTP(
		b.endpointURL(),
		transport.WithHTTPBasicClient(b.httpClient),
		transport.WithHTTPHeaders(map[string]string{
			"Authorization": "Bearer " + bearerToken,
		}),
	)
	if err != nil {
		return nil, fmt.Errorf("create aetherrf mcp transport: %w", err)
	}
	c := client.NewClient(t)
	if err := c.Start(ctx); err != nil {
		_ = c.Close()
		return nil, classifyMCPError(err, bearerToken)
	}
	initReq := mcptypes.InitializeRequest{
		Params: mcptypes.InitializeParams{
			ProtocolVersion: mcptypes.LATEST_PROTOCOL_VERSION,
			ClientInfo: mcptypes.Implementation{
				Name:    "mycelis-aetherrf-connector",
				Version: "1.0.0",
			},
		},
	}
	if _, err := c.Initialize(ctx, initReq); err != nil {
		_ = c.Close()
		return nil, classifyMCPError(err, bearerToken)
	}
	return c, nil
}
