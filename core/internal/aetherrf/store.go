package aetherrf

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

// IdempotencyRecord tracks a stored Idempotency-Key before a request is sent.
type IdempotencyRecord struct {
	Key         string
	Operation   string
	RequestHash string
	ResponseID  string
	Status      string
	CreatedAt   time.Time
}

// DiscussionRecord binds an AetherRF discussion to a specific Mycelis run/user
// because all discussions share the single broker login on the station.
type DiscussionRecord struct {
	DiscussionID    string
	RunID           string
	TeamID          string
	AgentID         string
	UserLabel       string
	ObservationID   string
	Question        string
	State           string
	Simulated       bool
	OperateApproved bool
	IdempotencyKey  string
	CreatedAt       time.Time
}

// Store persists connector state in PostgreSQL with an automatic in-memory
// fallback when db is nil (e.g. unit tests or standalone mode).
// Grant tokens and broker secrets are NEVER stored here.
type Store struct {
	db          *sql.DB
	mu          sync.RWMutex
	idem        map[string]IdempotencyRecord
	grants      map[string]Grant
	discussions map[string]DiscussionRecord
	cursors     map[string]CursorState
}

// NewStore creates a Store backed by db when non-nil, or in-memory otherwise.
func NewStore(db *sql.DB) *Store {
	return &Store{
		db:          db,
		idem:        make(map[string]IdempotencyRecord),
		grants:      make(map[string]Grant),
		discussions: make(map[string]DiscussionRecord),
		cursors:     make(map[string]CursorState),
	}
}

// HashRequest produces a deterministic SHA-256 hex digest of an operation payload.
func HashRequest(operation string, body []byte) string {
	sum := sha256.Sum256(append([]byte(operation+"\x00"), body...))
	return hex.EncodeToString(sum[:])
}

// ReserveIdempotencyKey validates key length (8..128) and stores it BEFORE
// sending the HTTP request. Reusing the same key for a different payload fails
// immediately with ErrIdempotencyConflict.
func (s *Store) ReserveIdempotencyKey(ctx context.Context, key, operation, requestHash string) (IdempotencyRecord, error) {
	trimmed := strings.TrimSpace(key)
	if len(trimmed) < 8 || len(trimmed) > 128 {
		return IdempotencyRecord{}, fmt.Errorf("%w: idempotency key must be 8 to 128 characters", ErrBadRequest)
	}
	if s.db == nil {
		s.mu.Lock()
		defer s.mu.Unlock()
		if existing, ok := s.idem[trimmed]; ok {
			if existing.Operation != operation || existing.RequestHash != requestHash {
				return IdempotencyRecord{}, fmt.Errorf("%w: key %q already bound to %s", ErrIdempotencyConflict, trimmed, existing.Operation)
			}
			return existing, nil
		}
		rec := IdempotencyRecord{
			Key:         trimmed,
			Operation:   operation,
			RequestHash: requestHash,
			Status:      "pending",
			CreatedAt:   time.Now().UTC(),
		}
		s.idem[trimmed] = rec
		return rec, nil
	}

	var existingOp, existingHash, existingResp, existingStatus string
	var createdAt time.Time
	err := s.db.QueryRowContext(ctx, `
		SELECT operation, request_hash, response_id, status, created_at
		FROM aetherrf_idempotency_keys WHERE key = $1
	`, trimmed).Scan(&existingOp, &existingHash, &existingResp, &existingStatus, &createdAt)
	if err == nil {
		if existingOp != operation || existingHash != requestHash {
			return IdempotencyRecord{}, fmt.Errorf("%w: key %q already bound to %s", ErrIdempotencyConflict, trimmed, existingOp)
		}
		return IdempotencyRecord{
			Key: trimmed, Operation: existingOp, RequestHash: existingHash,
			ResponseID: existingResp, Status: existingStatus, CreatedAt: createdAt,
		}, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return IdempotencyRecord{}, fmt.Errorf("read idempotency key: %w", err)
	}

	now := time.Now().UTC()
	_, err = s.db.ExecContext(ctx, `
		INSERT INTO aetherrf_idempotency_keys (key, operation, request_hash, status, created_at, updated_at)
		VALUES ($1, $2, $3, 'pending', $4, $4)
		ON CONFLICT (key) DO NOTHING
	`, trimmed, operation, requestHash, now)
	if err != nil {
		return IdempotencyRecord{}, fmt.Errorf("store idempotency key: %w", err)
	}
	return IdempotencyRecord{
		Key: trimmed, Operation: operation, RequestHash: requestHash,
		Status: "pending", CreatedAt: now,
	}, nil
}

// CompleteIdempotencyKey records the resulting station resource ID and state.
func (s *Store) CompleteIdempotencyKey(ctx context.Context, key, responseID, status string) error {
	trimmed := strings.TrimSpace(key)
	if s.db == nil {
		s.mu.Lock()
		defer s.mu.Unlock()
		if rec, ok := s.idem[trimmed]; ok {
			rec.ResponseID = responseID
			rec.Status = status
			s.idem[trimmed] = rec
		}
		return nil
	}
	_, err := s.db.ExecContext(ctx, `
		UPDATE aetherrf_idempotency_keys
		SET response_id = $2, status = $3, updated_at = NOW()
		WHERE key = $1
	`, trimmed, responseID, status)
	return err
}

// SaveGrant persists non-secret grant metadata (never the grant token).
func (s *Store) SaveGrant(ctx context.Context, g Grant, idempotencyKey string) error {
	if s.db == nil {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.grants[g.ID] = g
		return nil
	}
	scopesJSON, _ := json.Marshal(g.Scopes)
	profilesJSON, _ := json.Marshal(g.Profiles)
	var revokedAt any
	if g.State == "revoked" {
		now := time.Now().UTC()
		revokedAt = now
	}
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO aetherrf_grants (
			grant_id, client_id, agent_id, team_id, run_id, scopes, profiles,
			max_jobs, jobs_used, state, idempotency_key, expires_at, revoked_at, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,NOW())
		ON CONFLICT (grant_id) DO UPDATE SET
			jobs_used = EXCLUDED.jobs_used,
			state = EXCLUDED.state,
			revoked_at = COALESCE(aetherrf_grants.revoked_at, EXCLUDED.revoked_at),
			updated_at = NOW()
	`, g.ID, g.ClientID, g.AgentID, g.TeamID, g.RunID, scopesJSON, profilesJSON,
		g.MaxJobs, g.JobsUsed, g.State, idempotencyKey, g.ExpiresAt, revokedAt)
	return err
}

// SaveDiscussion persists run/user ownership metadata for a discussion.
func (s *Store) SaveDiscussion(ctx context.Context, rec DiscussionRecord) error {
	if s.db == nil {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.discussions[rec.DiscussionID] = rec
		return nil
	}
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO aetherrf_discussions (
			discussion_id, run_id, team_id, agent_id, user_label, observation_id,
			question, state, simulated, operate_approved, idempotency_key, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,NOW())
		ON CONFLICT (discussion_id) DO UPDATE SET
			state = EXCLUDED.state,
			simulated = EXCLUDED.simulated,
			updated_at = NOW()
	`, rec.DiscussionID, rec.RunID, rec.TeamID, rec.AgentID, rec.UserLabel, rec.ObservationID,
		rec.Question, rec.State, rec.Simulated, rec.OperateApproved, rec.IdempotencyKey)
	return err
}

// LoadCursor reads the stored event follower cursor for stationKey.
func (s *Store) LoadCursor(ctx context.Context, stationKey string) (CursorState, error) {
	if s.db == nil {
		s.mu.RLock()
		defer s.mu.RUnlock()
		if st, ok := s.cursors[stationKey]; ok {
			return st, nil
		}
		return CursorState{StationKey: stationKey}, nil
	}
	var st CursorState
	var lastEvt, lastGap sql.NullTime
	err := s.db.QueryRowContext(ctx, `
		SELECT station_key, cursor, last_event_at, gaps_recorded, last_gap_at, last_gap_missed, updated_at
		FROM aetherrf_cursor_state WHERE station_key = $1
	`, stationKey).Scan(&st.StationKey, &st.Cursor, &lastEvt, &st.GapsRecorded, &lastGap, &st.LastGapMissed, &st.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return CursorState{StationKey: stationKey}, nil
	}
	if err != nil {
		return CursorState{}, err
	}
	if lastEvt.Valid {
		t := lastEvt.Time
		st.LastEventAt = &t
	}
	if lastGap.Valid {
		t := lastGap.Time
		st.LastGapAt = &t
	}
	return st, nil
}

// SaveCursor persists the latest event follower cursor and gap counters.
func (s *Store) SaveCursor(ctx context.Context, st CursorState) error {
	st.UpdatedAt = time.Now().UTC()
	if s.db == nil {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.cursors[st.StationKey] = st
		return nil
	}
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO aetherrf_cursor_state (
			station_key, cursor, last_event_at, gaps_recorded, last_gap_at, last_gap_missed, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7)
		ON CONFLICT (station_key) DO UPDATE SET
			cursor = EXCLUDED.cursor,
			last_event_at = COALESCE(EXCLUDED.last_event_at, aetherrf_cursor_state.last_event_at),
			gaps_recorded = EXCLUDED.gaps_recorded,
			last_gap_at = COALESCE(EXCLUDED.last_gap_at, aetherrf_cursor_state.last_gap_at),
			last_gap_missed = EXCLUDED.last_gap_missed,
			updated_at = EXCLUDED.updated_at
	`, st.StationKey, st.Cursor, st.LastEventAt, st.GapsRecorded, st.LastGapAt, st.LastGapMissed, st.UpdatedAt)
	return err
}
