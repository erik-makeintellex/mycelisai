package mcp

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
)

func TestWithMCPInitTimeout_DefaultsToColdInstallWindow(t *testing.T) {
	initCtx, cancel := withMCPInitTimeout(context.Background())
	defer cancel()

	deadline, ok := initCtx.Deadline()
	if !ok {
		t.Fatal("expected init context to carry a deadline")
	}
	remaining := time.Until(deadline)
	if remaining < mcpInstallConnectTimeout-2*time.Second || remaining > mcpInstallConnectTimeout+2*time.Second {
		t.Fatalf("remaining = %v, want ~%v", remaining, mcpInstallConnectTimeout)
	}
}

func TestConnect_UpdatesStatusWithDetachedContextEvenWhenCallerCanceled(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()

	svc := NewService(db)
	pool := NewClientPool(svc)
	serverID := uuid.New()

	mock.ExpectExec("UPDATE mcp_servers").
		WithArgs("error", sqlmock.AnyArg(), serverID).
		WillReturnResult(sqlmock.NewResult(0, 1))

	// Simulate an already-canceled HTTP request context.
	canceledCtx, cancel := context.WithCancel(context.Background())
	cancel()

	err = pool.Connect(canceledCtx, ServerConfig{
		ID:        serverID,
		Name:      "bad-transport",
		Transport: "unsupported",
	})
	if err == nil {
		t.Fatal("expected error for unsupported transport")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("expected detached DB status update to succeed despite canceled caller ctx: %v", err)
	}
}

func TestNewMCPProcessContext_DecoupledFromCaller(t *testing.T) {
	procCtx, procCancel := newMCPProcessContext()
	defer procCancel()

	if procCtx.Err() != nil {
		t.Fatalf("expected active process context, got %v", procCtx.Err())
	}
	procCancel()
	if procCtx.Err() == nil {
		t.Fatal("expected process context canceled after explicit cancel()")
	}
}
