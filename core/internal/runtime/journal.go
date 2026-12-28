package runtime

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/mycelis/core/internal/runs"
	"github.com/mycelis/core/pkg/protocol"
)

// JournalStore persists deterministic step outcomes and hibernate checkpoints.
type JournalStore interface {
	RecordStep(ctx context.Context, step StepRecord) (*StepRecord, error)
	ListSteps(ctx context.Context, runID string) ([]StepRecord, error)
	SaveCheckpoint(ctx context.Context, cp Checkpoint) error
	LoadCheckpoint(ctx context.Context, runID string) (*Checkpoint, error)
	ClearCheckpoint(ctx context.Context, runID string) error
}

// PostgresJournalStore implements JournalStore over PostgreSQL (Migration 042).
type PostgresJournalStore struct {
	db     *sql.DB
	events protocol.EventEmitter
}

// NewPostgresJournalStore constructs a fail-closed PostgreSQL step journal store.
func NewPostgresJournalStore(db *sql.DB, emitter protocol.EventEmitter) *PostgresJournalStore {
	return &PostgresJournalStore{db: db, events: emitter}
}

// RecordStep persists a step into run_steps and emits a lightweight step.recorded event.
func (s *PostgresJournalStore) RecordStep(ctx context.Context, step StepRecord) (*StepRecord, error) {
	if s == nil || s.db == nil {
		return nil, ErrStepJournalUnavailable
	}
	if step.RunID == "" {
		return nil, fmt.Errorf("runtime: run_id is required")
	}
	if step.StepIndex < 0 {
		return nil, fmt.Errorf("runtime: step_index must be >= 0")
	}
	if step.InputHash == "" {
		return nil, fmt.Errorf("runtime: input_hash is required")
	}
	if step.ID == "" {
		step.ID = uuid.New().String()
	}
	if step.TenantID == "" {
		step.TenantID = runs.TenantIDFromContext(ctx)
	}
	if step.IdempotencyKey == "" {
		step.IdempotencyKey = ComputeIdempotencyKey(step.RunID, step.StepIndex, step.StepKind, step.InputHash)
	}
	if step.Status == "" {
		step.Status = StepCompleted
	}
	if step.OutputPayload == nil {
		step.OutputPayload = map[string]interface{}{}
	}

	// DB-first lightweight audit event linkage (never embeds large output blobs in mission_events).
	if s.events != nil && step.MissionEventID == "" {
		evID, evErr := s.events.Emit(ctx, step.RunID, protocol.EventStepRecorded, protocol.SeverityInfo,
			step.ActorAgent, "", map[string]interface{}{
				"step_index":      step.StepIndex,
				"step_kind":       string(step.StepKind),
				"idempotency_key": step.IdempotencyKey,
				"status":          string(step.Status),
				"input_tokens":    step.InputTokens,
				"output_tokens":   step.OutputTokens,
			})
		if evErr == nil {
			step.MissionEventID = evID
		}
	}

	payloadJSON, err := json.Marshal(step.OutputPayload)
	if err != nil {
		return nil, fmt.Errorf("runtime: marshal step output: %w", err)
	}

	now := time.Now().UTC()
	step.CreatedAt = now
	if step.Status == StepCompleted || step.Status == StepFailed {
		step.CompletedAt = &now
	}

	_, err = s.db.ExecContext(ctx, `
		INSERT INTO run_steps (
			id, run_id, tenant_id, step_index, idempotency_key, step_kind,
			actor_agent, input_hash, output_payload, status,
			input_tokens, output_tokens, reasoning_tokens, cost_usd,
			mission_event_id, created_at, completed_at
		) VALUES (
			$1, $2, $3, $4, $5, $6,
			NULLIF($7,''), $8, $9, $10,
			$11, $12, $13, $14,
			NULLIF($15,'')::uuid, $16, $17
		)
	`, step.ID, step.RunID, step.TenantID, step.StepIndex, step.IdempotencyKey, string(step.StepKind),
		step.ActorAgent, step.InputHash, payloadJSON, string(step.Status),
		step.InputTokens, step.OutputTokens, step.ReasoningTokens, step.CostUSD,
		step.MissionEventID, step.CreatedAt, step.CompletedAt)
	if err != nil {
		return nil, fmt.Errorf("runtime: insert run_step failed: %w", err)
	}
	return &step, nil
}

// ListSteps loads recorded steps for a run ordered chronologically by step_index.
func (s *PostgresJournalStore) ListSteps(ctx context.Context, runID string) ([]StepRecord, error) {
	if s == nil || s.db == nil {
		return nil, ErrStepJournalUnavailable
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, run_id, tenant_id, step_index, idempotency_key, step_kind,
		       COALESCE(actor_agent, ''), input_hash, COALESCE(output_payload, '{}'),
		       status, input_tokens, output_tokens, reasoning_tokens, cost_usd,
		       COALESCE(mission_event_id::text, ''), created_at, completed_at
		FROM run_steps
		WHERE run_id = $1
		ORDER BY step_index ASC, created_at ASC
	`, runID)
	if err != nil {
		return nil, fmt.Errorf("runtime: query run_steps failed: %w", err)
	}
	defer rows.Close()

	steps := []StepRecord{}
	for rows.Next() {
		var rec StepRecord
		var kindStr, statusStr string
		var payloadJSON []byte
		var completedAt sql.NullTime
		if err := rows.Scan(
			&rec.ID, &rec.RunID, &rec.TenantID, &rec.StepIndex, &rec.IdempotencyKey,
			&kindStr, &rec.ActorAgent, &rec.InputHash, &payloadJSON,
			&statusStr, &rec.InputTokens, &rec.OutputTokens, &rec.ReasoningTokens,
			&rec.CostUSD, &rec.MissionEventID, &rec.CreatedAt, &completedAt,
		); err != nil {
			return nil, fmt.Errorf("runtime: scan run_step failed: %w", err)
		}
		rec.StepKind = StepKind(kindStr)
		rec.Status = StepStatus(statusStr)
		rec.OutputPayload = map[string]interface{}{}
		if len(payloadJSON) > 2 {
			_ = json.Unmarshal(payloadJSON, &rec.OutputPayload)
		}
		if completedAt.Valid {
			t := completedAt.Time
			rec.CompletedAt = &t
		}
		steps = append(steps, rec)
	}
	return steps, rows.Err()
}

// SaveCheckpoint upserts a run's hibernate checkpoint into run_checkpoints.
func (s *PostgresJournalStore) SaveCheckpoint(ctx context.Context, cp Checkpoint) error {
	if s == nil || s.db == nil {
		return ErrStepJournalUnavailable
	}
	if cp.RunID == "" {
		return fmt.Errorf("runtime: checkpoint run_id is required")
	}
	if cp.TenantID == "" {
		cp.TenantID = runs.TenantIDFromContext(ctx)
	}
	if cp.ResumeState == nil {
		cp.ResumeState = map[string]interface{}{}
	}
	stateJSON, err := json.Marshal(cp.ResumeState)
	if err != nil {
		return fmt.Errorf("runtime: marshal resume_state: %w", err)
	}
	_, err = s.db.ExecContext(ctx, `
		INSERT INTO run_checkpoints (run_id, tenant_id, last_step_index, pause_reason, resume_state, updated_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
		ON CONFLICT (run_id) DO UPDATE SET
			last_step_index = EXCLUDED.last_step_index,
			pause_reason    = EXCLUDED.pause_reason,
			resume_state    = EXCLUDED.resume_state,
			updated_at      = NOW()
	`, cp.RunID, cp.TenantID, cp.LastStepIndex, string(cp.PauseReason), stateJSON)
	if err != nil {
		return fmt.Errorf("runtime: upsert checkpoint failed: %w", err)
	}
	return nil
}

// LoadCheckpoint retrieves the active checkpoint for runID, or (nil, nil) if none exists.
func (s *PostgresJournalStore) LoadCheckpoint(ctx context.Context, runID string) (*Checkpoint, error) {
	if s == nil || s.db == nil {
		return nil, ErrStepJournalUnavailable
	}
	var cp Checkpoint
	var reasonStr string
	var stateJSON []byte
	err := s.db.QueryRowContext(ctx, `
		SELECT run_id, tenant_id, last_step_index, pause_reason, COALESCE(resume_state, '{}'), updated_at
		FROM run_checkpoints
		WHERE run_id = $1
	`, runID).Scan(&cp.RunID, &cp.TenantID, &cp.LastStepIndex, &reasonStr, &stateJSON, &cp.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("runtime: load checkpoint failed: %w", err)
	}
	cp.PauseReason = PauseReason(reasonStr)
	cp.ResumeState = map[string]interface{}{}
	if len(stateJSON) > 2 {
		_ = json.Unmarshal(stateJSON, &cp.ResumeState)
	}
	return &cp, nil
}

// ClearCheckpoint deletes the checkpoint row for a resumed or completed run.
func (s *PostgresJournalStore) ClearCheckpoint(ctx context.Context, runID string) error {
	if s == nil || s.db == nil {
		return ErrStepJournalUnavailable
	}
	_, err := s.db.ExecContext(ctx, `DELETE FROM run_checkpoints WHERE run_id = $1`, runID)
	if err != nil {
		return fmt.Errorf("runtime: clear checkpoint failed: %w", err)
	}
	return nil
}
