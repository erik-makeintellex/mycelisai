package runtime

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/mycelis/core/internal/runs"
	"github.com/mycelis/core/pkg/protocol"
)

type stubEventEmitter struct {
	events []protocol.EventType
}

func (e *stubEventEmitter) Emit(_ context.Context, _ string, eventType protocol.EventType, _ protocol.EventSeverity, _, _ string, _ map[string]interface{}) (string, error) {
	e.events = append(e.events, eventType)
	return "11111111-1111-1111-1111-111111111111", nil
}

func TestPostgresJournalStore_FailClosedNilDB(t *testing.T) {
	store := NewPostgresJournalStore(nil, nil)
	if _, err := store.RecordStep(context.Background(), StepRecord{RunID: "r1", InputHash: "abc"}); !errors.Is(err, ErrStepJournalUnavailable) {
		t.Fatalf("expected ErrStepJournalUnavailable, got %v", err)
	}
	if _, err := store.ListSteps(context.Background(), "r1"); !errors.Is(err, ErrStepJournalUnavailable) {
		t.Fatalf("expected ErrStepJournalUnavailable, got %v", err)
	}
	if err := store.SaveCheckpoint(context.Background(), Checkpoint{RunID: "r1"}); !errors.Is(err, ErrStepJournalUnavailable) {
		t.Fatalf("expected ErrStepJournalUnavailable, got %v", err)
	}
}

func TestPostgresJournalStore_RecordAndListSteps(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()

	emitter := &stubEventEmitter{}
	store := NewPostgresJournalStore(db, emitter)
	ctx := runs.WithTenantID(context.Background(), "org-alpha")

	hash, err := ComputeInputHash(map[string]any{"prompt": "hello"})
	if err != nil {
		t.Fatalf("ComputeInputHash: %v", err)
	}

	mock.ExpectExec("INSERT INTO run_steps").
		WithArgs(
			sqlmock.AnyArg(), "run-1", "org-alpha", 0, sqlmock.AnyArg(), "llm_call",
			"soma", hash, sqlmock.AnyArg(), "completed",
			10, 25, 0, 0.001,
			"11111111-1111-1111-1111-111111111111", sqlmock.AnyArg(), sqlmock.AnyArg(),
		).
		WillReturnResult(sqlmock.NewResult(1, 1))

	rec, err := store.RecordStep(ctx, StepRecord{
		RunID:         "run-1",
		StepIndex:     0,
		StepKind:      StepLLMCall,
		ActorAgent:    "soma",
		InputHash:     hash,
		OutputPayload: map[string]interface{}{"text": "world"},
		InputTokens:   10,
		OutputTokens:  25,
		CostUSD:       0.001,
	})
	if err != nil {
		t.Fatalf("RecordStep: %v", err)
	}
	if rec.MissionEventID == "" || len(emitter.events) != 1 || emitter.events[0] != protocol.EventStepRecorded {
		t.Fatalf("expected step.recorded event linkage, got %+v", emitter.events)
	}

	now := time.Now().UTC()
	mock.ExpectQuery("SELECT .+ FROM run_steps").
		WithArgs("run-1").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "run_id", "tenant_id", "step_index", "idempotency_key", "step_kind",
			"actor_agent", "input_hash", "output_payload", "status",
			"input_tokens", "output_tokens", "reasoning_tokens", "cost_usd",
			"mission_event_id", "created_at", "completed_at",
		}).AddRow(
			rec.ID, "run-1", "org-alpha", 0, rec.IdempotencyKey, "llm_call",
			"soma", hash, []byte(`{"text":"world"}`), "completed",
			10, 25, 0, 0.001, rec.MissionEventID, now, now,
		))

	listed, err := store.ListSteps(ctx, "run-1")
	if err != nil {
		t.Fatalf("ListSteps: %v", err)
	}
	if len(listed) != 1 || listed[0].OutputPayload["text"] != "world" {
		t.Fatalf("unexpected listed steps: %+v", listed)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestPostgresJournalStore_CheckpointRoundTrip(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()

	store := NewPostgresJournalStore(db, nil)
	mock.ExpectExec("INSERT INTO run_checkpoints").
		WillReturnResult(sqlmock.NewResult(1, 1))
	if err := store.SaveCheckpoint(context.Background(), Checkpoint{
		RunID:         "run-cp",
		LastStepIndex: 2,
		PauseReason:   PauseProposalGate,
		ResumeState:   map[string]interface{}{"tool": "write_file"},
	}); err != nil {
		t.Fatalf("SaveCheckpoint: %v", err)
	}

	mock.ExpectQuery("SELECT .+ FROM run_checkpoints").
		WithArgs("run-cp").
		WillReturnRows(sqlmock.NewRows([]string{
			"run_id", "tenant_id", "last_step_index", "pause_reason", "resume_state", "updated_at",
		}).AddRow("run-cp", "default", 2, "proposal_gate", []byte(`{"tool":"write_file"}`), time.Now().UTC()))

	cp, err := store.LoadCheckpoint(context.Background(), "run-cp")
	if err != nil || cp == nil || cp.LastStepIndex != 2 || cp.PauseReason != PauseProposalGate {
		t.Fatalf("unexpected checkpoint: %+v err=%v", cp, err)
	}

	mock.ExpectExec("DELETE FROM run_checkpoints").WithArgs("run-cp").WillReturnResult(sqlmock.NewResult(0, 1))
	if err := store.ClearCheckpoint(context.Background(), "run-cp"); err != nil {
		t.Fatalf("ClearCheckpoint: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}
