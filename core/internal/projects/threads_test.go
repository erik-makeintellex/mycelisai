package projects

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func threadCols() []string {
	return []string{"id", "project_id", "tenant_id", "session_id", "title", "status", "created_by", "created_at", "updated_at"}
}

func TestStore_Threads_TenantIsolationAndArchivedGuard(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	store := NewStore(db)
	projID := "55555555-5555-5555-5555-555555555555"
	sessID := "66666666-6666-6666-6666-666666666666"
	threadID := "77777777-7777-7777-7777-777777777777"
	now := time.Now().UTC()

	// 1. Cross-tenant ListThreads fails closed with ErrNotFound.
	mock.ExpectBegin()
	mock.ExpectExec("SELECT set_config\\('app\\.current_tenant', \\$1, true\\)").
		WithArgs("tenant-b").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("SELECT id, tenant_id.*FROM projects").
		WithArgs(projID, "tenant-b").
		WillReturnError(sql.ErrNoRows)
	mock.ExpectRollback()

	if _, err := store.ListThreads(context.Background(), "tenant-b", projID, 20); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound for cross-tenant ListThreads, got %v", err)
	}

	// 2. Archived project rejects EnsureThread with ErrProjectArchived.
	mock.ExpectBegin()
	mock.ExpectExec("SELECT set_config\\('app\\.current_tenant', \\$1, true\\)").
		WithArgs("tenant-a").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("SELECT id, tenant_id.*FROM projects").
		WithArgs(projID, "tenant-a").
		WillReturnRows(sqlmock.NewRows(projectCols()).AddRow(
			projID, "tenant-a", "", "Archived Lab", "", "", "archived", "erik", now, now,
		))
	mock.ExpectRollback()

	if _, err := store.EnsureThread(context.Background(), "tenant-a", projID, "erik", CreateThreadInput{Title: "Blocked"}); !errors.Is(err, ErrProjectArchived) {
		t.Fatalf("expected ErrProjectArchived, got %v", err)
	}

	// 3. Active project upserts thread cleanly within tenant-a.
	mock.ExpectBegin()
	mock.ExpectExec("SELECT set_config\\('app\\.current_tenant', \\$1, true\\)").
		WithArgs("tenant-a").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("SELECT id, tenant_id.*FROM projects").
		WithArgs(projID, "tenant-a").
		WillReturnRows(sqlmock.NewRows(projectCols()).AddRow(
			projID, "tenant-a", "", "Active Lab", "Explore", "Local-first", "active", "erik", now, now,
		))
	mock.ExpectQuery("INSERT INTO project_threads").
		WillReturnRows(sqlmock.NewRows(threadCols()).AddRow(
			threadID, projID, "tenant-a", sessID, "Architecture inquiry", "active", "erik", now, now,
		))
	mock.ExpectCommit()

	th, err := store.EnsureThread(context.Background(), "tenant-a", projID, "erik", CreateThreadInput{
		Title:     "Architecture inquiry",
		SessionID: sessID,
	})
	if err != nil {
		t.Fatalf("EnsureThread: %v", err)
	}
	if th.ID != threadID || th.SessionID != sessID || th.ProjectID != projID {
		t.Fatalf("unexpected thread: %+v", th)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql expectations: %v", err)
	}
}
