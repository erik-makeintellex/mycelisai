package aetherrf

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

// allowedGrantScopes enforces the AetherRF contract: discuss, manage, and audit
// can never be placed into an agent grant.
var allowedGrantScopes = map[string]struct{}{
	"observe":            {},
	"submit":             {},
	"cancel":             {},
	"override_rf_params": {},
	"live":               {},
}

// GrantLease is a server-side active grant handle. Token stays strictly in
// memory and is never serialized to JSON, logs, prompts, or database rows.
type GrantLease struct {
	Grant Grant
	token string
}

// Token returns the bearer token for server-side HTTP/MCP headers only.
func (l *GrantLease) Token() string {
	if l == nil {
		return ""
	}
	return l.token
}

// MintOptions specifies least-privilege grant bounds for one agent run.
type MintOptions struct {
	AgentID        string
	TeamID         string
	RunID          string
	Scopes         []string
	Profiles       []string
	TTLSeconds     int
	MaxJobs        int
	IdempotencyKey string
}

// GrantManager mints short-lived grants per (agent_id, team_id, run_id), holds
// tokens exclusively in server memory, and revokes them when runs finish.
type GrantManager struct {
	client *Client
	store  *Store
	mu     sync.RWMutex
	byID   map[string]*GrantLease
	byKey  map[string]string // run|team|agent -> grantID
}

// NewGrantManager builds a GrantManager bound to client and store.
func NewGrantManager(client *Client, store *Store) *GrantManager {
	if store == nil && client != nil {
		store = client.Store()
	}
	return &GrantManager{
		client: client,
		store:  store,
		byID:   make(map[string]*GrantLease),
		byKey:  make(map[string]string),
	}
}

func runAgentKey(runID, teamID, agentID string) string {
	return strings.TrimSpace(runID) + "|" + strings.TrimSpace(teamID) + "|" + strings.TrimSpace(agentID)
}

// ValidateGrantScopes rejects forbidden scopes (discuss, manage, audit) and
// unknown values so least-privilege rules hold before any network call.
func ValidateGrantScopes(scopes []string) ([]string, error) {
	if len(scopes) == 0 {
		return []string{"observe"}, nil
	}
	seen := make(map[string]struct{}, len(scopes))
	clean := make([]string, 0, len(scopes))
	for _, s := range scopes {
		trimmed := strings.TrimSpace(s)
		if _, ok := allowedGrantScopes[trimmed]; !ok {
			return nil, fmt.Errorf("%w: scope %q cannot be put in a grant", ErrForbidden, trimmed)
		}
		if _, dup := seen[trimmed]; !dup {
			seen[trimmed] = struct{}{}
			clean = append(clean, trimmed)
		}
	}
	return clean, nil
}

// MintForRun returns an existing active grant for (run, team, agent) or mints
// a new short-lived grant with least scopes, profiles, TTL, and scan budget.
func (m *GrantManager) MintForRun(ctx context.Context, opts MintOptions) (*GrantLease, error) {
	if m.client == nil || !m.client.Config().Enabled() {
		return nil, ErrNotConfigured
	}
	agentID := defaultString(opts.AgentID, "agent")
	teamID := defaultString(opts.TeamID, "rf")
	runID := defaultString(opts.RunID, "run-"+uuid.NewString()[:8])

	scopes, err := ValidateGrantScopes(opts.Scopes)
	if err != nil {
		return nil, err
	}

	key := runAgentKey(runID, teamID, agentID)
	m.mu.RLock()
	if existingID, ok := m.byKey[key]; ok {
		if lease := m.byID[existingID]; lease != nil && lease.Grant.State == "active" && time.Now().UTC().Before(lease.Grant.ExpiresAt) {
			m.mu.RUnlock()
			return lease, nil
		}
	}
	m.mu.RUnlock()

	cfg := m.client.Config()
	ttl := opts.TTLSeconds
	if ttl <= 0 {
		ttl = cfg.DefaultGrantTTL
	}
	maxJobs := opts.MaxJobs
	if maxJobs == 0 && containsString(scopes, "submit") {
		maxJobs = cfg.DefaultMaxJobs
	}
	profiles := opts.Profiles
	if profiles == nil {
		profiles = append([]string(nil), cfg.DefaultProfiles...)
	}
	if profiles == nil {
		profiles = []string{}
	}

	idemKey := strings.TrimSpace(opts.IdempotencyKey)
	if idemKey == "" {
		idemKey = buildIdemKey("grant", runID, agentID)
	}

	req := GrantRequest{
		AgentID:    agentID,
		TeamID:     teamID,
		RunID:      runID,
		Scopes:     scopes,
		Profiles:   profiles,
		TTLSeconds: ttl,
		MaxJobs:    maxJobs,
	}

	minted, created, err := m.client.MintGrant(ctx, idemKey, req)
	if err != nil {
		return nil, err
	}

	// Contract rule A: token is returned once on 201. If 200 returned without
	// token (lost original reply), revoke the grant and mint again with a new key.
	if !created || minted.Token == "" {
		_, _ = m.client.RevokeGrant(ctx, minted.ID)
		revoked := minted.Grant
		revoked.State = "revoked"
		_ = m.store.SaveGrant(ctx, revoked, idemKey)

		freshKey := buildIdemKey("grant", runID, agentID+"-"+uuid.NewString()[:6])
		minted, created, err = m.client.MintGrant(ctx, freshKey, req)
		if err != nil {
			return nil, err
		}
		if !created || minted.Token == "" {
			return nil, fmt.Errorf("%w: station did not return a grant token", ErrTransient)
		}
		idemKey = freshKey
	}

	_ = m.store.SaveGrant(ctx, minted.Grant, idemKey)
	lease := &GrantLease{Grant: minted.Grant, token: minted.Token}

	m.mu.Lock()
	m.byID[minted.ID] = lease
	m.byKey[key] = minted.ID
	m.mu.Unlock()

	return lease, nil
}

// Get returns a live in-memory grant lease by grant ID.
func (m *GrantManager) Get(grantID string) (*GrantLease, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	lease, ok := m.byID[grantID]
	return lease, ok
}

// RevokeGrant revokes a grant on the station, scrubs its in-memory token, and
// persists the revoked state. Safe to repeat.
func (m *GrantManager) RevokeGrant(ctx context.Context, grantID string) (Grant, error) {
	if m.client == nil || !m.client.Config().Enabled() {
		return Grant{}, ErrNotConfigured
	}
	revoked, err := m.client.RevokeGrant(ctx, grantID)
	m.scrubLocal(grantID)
	if err != nil {
		return Grant{}, err
	}
	_ = m.store.SaveGrant(ctx, revoked, "")
	return revoked, nil
}

// RevokeForRun revokes every active grant associated with runID when the run ends.
func (m *GrantManager) RevokeForRun(ctx context.Context, runID string) (int, error) {
	trimmed := strings.TrimSpace(runID)
	if trimmed == "" {
		return 0, nil
	}
	var ids []string
	m.mu.RLock()
	for id, lease := range m.byID {
		if lease != nil && lease.Grant.RunID == trimmed {
			ids = append(ids, id)
		}
	}
	m.mu.RUnlock()

	var firstErr error
	revokedCount := 0
	for _, id := range ids {
		if _, err := m.RevokeGrant(ctx, id); err != nil {
			if firstErr == nil {
				firstErr = err
			}
		} else {
			revokedCount++
		}
	}
	return revokedCount, firstErr
}

// RevokeAll revokes all tracked active grants (e.g. during graceful server shutdown).
func (m *GrantManager) RevokeAll(ctx context.Context) {
	m.mu.RLock()
	ids := make([]string, 0, len(m.byID))
	for id := range m.byID {
		ids = append(ids, id)
	}
	m.mu.RUnlock()
	for _, id := range ids {
		_, _ = m.RevokeGrant(ctx, id)
	}
}

// ActiveCount reports how many live non-expired grants are tracked in memory.
func (m *GrantManager) ActiveCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	now := time.Now().UTC()
	count := 0
	for _, lease := range m.byID {
		if lease != nil && lease.Grant.State == "active" && now.Before(lease.Grant.ExpiresAt) {
			count++
		}
	}
	return count
}

func (m *GrantManager) scrubLocal(grantID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if lease, ok := m.byID[grantID]; ok && lease != nil {
		key := runAgentKey(lease.Grant.RunID, lease.Grant.TeamID, lease.Grant.AgentID)
		if m.byKey[key] == grantID {
			delete(m.byKey, key)
		}
		lease.token = ""
		lease.Grant.State = "revoked"
		delete(m.byID, grantID)
	}
}
