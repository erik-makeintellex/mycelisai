package aetherrf

import (
	"context"
	"database/sql"
	"net/http"
	"sync"
	"time"
)

const (
	maxModelBusyRetries = 3
	defaultBusyBackoff  = 2 * time.Second
)

// Service is the top-level Mycelis connector façade for AetherRF.
type Service struct {
	cfg         Config
	client      *Client
	store       *Store
	grants      *GrantManager
	mcpBridge   *MCPBridge
	follower    *EventFollower
	busyBackoff time.Duration

	mu       sync.RWMutex
	lastMode string
}

// NewService constructs an AetherRF Service. When cfg.Enabled() is false,
// Mycelis stays completely operational without a station.
func NewService(cfg Config, db *sql.DB, httpClient *http.Client, onEvent EventHandler) *Service {
	norm := cfg.Normalized()
	store := NewStore(db)
	client := NewClient(norm, store, httpClient)
	grants := NewGrantManager(client, store)
	bridge := NewMCPBridge(norm, httpClient)
	follower := NewEventFollower(client, store, onEvent)
	return &Service{
		cfg:         norm,
		client:      client,
		store:       store,
		grants:      grants,
		mcpBridge:   bridge,
		follower:    follower,
		busyBackoff: defaultBusyBackoff,
	}
}

func (s *Service) Enabled() bool            { return s != nil && s.cfg.Enabled() }
func (s *Service) Client() *Client          { return s.client }
func (s *Service) Store() *Store            { return s.store }
func (s *Service) Grants() *GrantManager    { return s.grants }
func (s *Service) MCPBridge() *MCPBridge    { return s.mcpBridge }
func (s *Service) Follower() *EventFollower { return s.follower }

// Start begins background event following when configured.
func (s *Service) Start(ctx context.Context) {
	if !s.Enabled() {
		return
	}
	s.follower.Start(ctx, s.CachedMode)
}

// Shutdown revokes active run grants and closes MCP sessions cleanly.
func (s *Service) Shutdown(ctx context.Context) {
	if !s.Enabled() {
		return
	}
	s.grants.RevokeAll(ctx)
	s.mcpBridge.CloseAll()
}

// CachedMode returns the most recently observed station mode (hackrf|simulation).
func (s *Service) CachedMode() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lastMode
}

// StatusSnapshot probes GET /v1/me and GET /v1/station without failing Mycelis
// if the station is offline, and never exposes secrets or tokens.
func (s *Service) StatusSnapshot(ctx context.Context) StatusSnapshot {
	snap := StatusSnapshot{
		Configured:    s.Enabled(),
		ReceiveOnly:   true,
		Mode:          "unknown",
		ReceiverState: "unknown",
		Scopes:        []string{},
		Profiles:      []string{},
		Models:        []DiscussConnection{},
		CheckedAt:     time.Now().UTC(),
	}
	if !s.Enabled() {
		snap.Error = "AetherRF station is not configured (set AETHERRF_URL and AETHERRF_SECRET to connect)."
		return snap
	}

	snap.ActiveGrants = s.grants.ActiveCount()
	cur := s.follower.State(ctx)
	snap.Cursor = cur.Cursor
	snap.EventGaps = cur.GapsRecorded

	me, err := s.client.GetMe(ctx, s.cfg.Secret)
	if err != nil {
		snap.Reachable = false
		snap.Error = err.Error()
		return snap
	}
	snap.Reachable = true
	snap.BrokerKind = me.Kind
	if me.Scopes != nil {
		snap.Scopes = me.Scopes
	}
	if me.Profiles != nil {
		snap.Profiles = me.Profiles
	}
	if me.Discuss != nil && len(me.Discuss.Connections) > 0 {
		snap.ModelAvailable = true
		snap.Models = me.Discuss.Connections
	}

	station, err := s.client.GetStation(ctx, s.cfg.Secret)
	if err == nil {
		snap.StationID = station.StationID
		snap.StationVersion = station.Version
		snap.Mode = station.Mode
		snap.Simulated = station.Mode == ModeSimulation
		snap.ReceiverState = station.Receiver.State
		snap.ReceiverReason = station.Receiver.Reason
		if station.Hold != nil {
			snap.EmergencyStop = true
			t := station.Hold.Since
			snap.HoldSince = &t
		}
		s.mu.Lock()
		s.lastMode = station.Mode
		s.mu.Unlock()
	}

	if mcpOK, mcpErr := s.mcpBridge.CheckEnabled(ctx, s.cfg.Secret); mcpErr == nil {
		snap.MCPAvailable = &mcpOK
	}
	return snap
}

// CallAgentMCPTool mints (or reuses) a least-privilege grant for the agent's
// run and invokes the requested AetherRF MCP tool over Streamable HTTP.
// The grant token stays server-side and never enters prompts or logs.
func (s *Service) CallAgentMCPTool(ctx context.Context, opts MintOptions, toolName string, args map[string]any) (MCPToolResult, error) {
	if !s.Enabled() {
		return MCPToolResult{}, ErrNotConfigured
	}
	lease, err := s.grants.MintForRun(ctx, opts)
	if err != nil {
		return MCPToolResult{}, err
	}
	mode := s.CachedMode()
	if mode == "" {
		if st, stErr := s.client.GetStation(ctx, lease.Token()); stErr == nil {
			mode = st.Mode
			s.mu.Lock()
			s.lastMode = mode
			s.mu.Unlock()
		}
	}
	return s.mcpBridge.CallTool(ctx, lease, toolName, args, mode)
}
