package runs

import (
	"context"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestRunStatus_CanonicalAndA2AMapping(t *testing.T) {
	cases := []struct {
		status   RunStatus
		terminal bool
		a2a      string
	}{
		{StatusPending, false, "SUBMITTED"},
		{StatusRunning, false, "WORKING"},
		{StatusInputRequired, false, "INPUT_REQUIRED"},
		{StatusAuthRequired, false, "AUTH_REQUIRED"},
		{StatusCompleted, true, "COMPLETED"},
		{StatusFailed, true, "FAILED"},
		{StatusCanceled, true, "CANCELED"},
		{StatusRejected, true, "REJECTED"},
	}
	for _, tc := range cases {
		if !IsValidRunStatus(tc.status) {
			t.Errorf("expected %q to be valid", tc.status)
		}
		if IsTerminalRunStatus(tc.status) != tc.terminal {
			t.Errorf("IsTerminalRunStatus(%q) = %v, want %v", tc.status, IsTerminalRunStatus(tc.status), tc.terminal)
		}
		if got := A2AStateForRunStatus(tc.status); got != tc.a2a {
			t.Errorf("A2AStateForRunStatus(%q) = %q, want %q", tc.status, got, tc.a2a)
		}
	}
	if IsValidRunStatus("unknown_state") {
		t.Error("expected unknown_state to be invalid")
	}
}

func TestUpdateRunStatus_PausedAndTerminalTransitions(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()
	m := NewManager(db)

	mock.ExpectExec("UPDATE mission_runs\\s+SET status = \\$1\\s+WHERE id = \\$2").
		WithArgs(StatusInputRequired, "run-pause-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := m.UpdateRunStatus(context.Background(), "run-pause-1", StatusInputRequired); err != nil {
		t.Fatalf("UpdateRunStatus(input_required): %v", err)
	}

	mock.ExpectExec("UPDATE mission_runs\\s+SET status = \\$1, completed_at = NOW\\(\\)").
		WithArgs(StatusCanceled, "run-pause-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := m.UpdateRunStatus(context.Background(), "run-pause-1", StatusCanceled); err != nil {
		t.Fatalf("UpdateRunStatus(canceled): %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestUpdateRunStatus_RejectsInvalidAndImmutableTerminal(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()
	m := NewManager(db)

	// Invalid status fails closed before touching DB
	if err := m.UpdateRunStatus(context.Background(), "run-1", "bogus"); err == nil || !strings.Contains(err.Error(), "invalid status") {
		t.Fatalf("expected invalid status error, got %v", err)
	}

	// Immutable terminal state (0 rows affected) fails closed
	mock.ExpectExec("UPDATE mission_runs").
		WithArgs(StatusRunning, "run-done").
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := m.UpdateRunStatus(context.Background(), "run-done", StatusRunning); err == nil || !strings.Contains(err.Error(), "rejected") {
		t.Fatalf("expected immutable terminal rejection error, got %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestCreateRun_PropagatesContextTenantID(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()
	m := NewManager(db)

	ctx := WithTenantID(context.Background(), "org-acme")
	mock.ExpectBegin()
	mock.ExpectExec("SELECT set_config\\('app\\.current_tenant', \\$1, true\\)").
		WithArgs("org-acme").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("INSERT INTO mission_runs").
		WithArgs(sqlmock.AnyArg(), "mission-tenant", "org-acme", StatusRunning, 0, sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	if _, err := m.CreateRun(ctx, "mission-tenant"); err != nil {
		t.Fatalf("CreateRun with tenant context failed: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}
