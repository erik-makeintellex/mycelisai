package projects

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func projectCols() []string {
	return []string{
		"id", "tenant_id", "organization_id", "name", "purpose",
		"instructions", "status", "created_by", "created_at", "updated_at",
	}
}

func TestStore_NilDB_FailClosed(t *testing.T) {
	var s *Store
	if _, err := s.List(context.Background(), "default", ListFilter{}); !errors.Is(err, ErrStoreUnavailable) {
		t.Fatalf("expected ErrStoreUnavailable, got %v", err)
	}
}

func TestStore_Create_ValidatesSameTenantOrganization(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	store := NewStore(db)
	orgID := "11111111-1111-1111-1111-111111111111"
	projID := "22222222-2222-2222-2222-222222222222"
	now := time.Now().UTC()

	// 1. Cross-tenant organization association must fail closed.
	mock.ExpectBegin()
	mock.ExpectExec("SELECT set_config\\('app\\.current_tenant', \\$1, true\\)").
		WithArgs("tenant-a").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("SELECT tenant_id FROM organizations WHERE id = \\$1").
		WithArgs(orgID).
		WillReturnRows(sqlmock.NewRows([]string{"tenant_id"}).AddRow("tenant-b"))
	mock.ExpectRollback()

	if _, err := store.Create(context.Background(), "tenant-a", "alice", CreateInput{
		Name:           "Cross Tenant Attempt",
		OrganizationID: orgID,
	}); !errors.Is(err, ErrUnauthorizedOrg) {
		t.Fatalf("expected ErrUnauthorizedOrg for foreign tenant org, got %v", err)
	}

	// 2. Same-tenant organization association succeeds.
	mock.ExpectBegin()
	mock.ExpectExec("SELECT set_config\\('app\\.current_tenant', \\$1, true\\)").
		WithArgs("tenant-a").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("SELECT tenant_id FROM organizations WHERE id = \\$1").
		WithArgs(orgID).
		WillReturnRows(sqlmock.NewRows([]string{"tenant_id"}).AddRow("tenant-a"))
	mock.ExpectQuery("INSERT INTO projects").
		WillReturnRows(sqlmock.NewRows(projectCols()).AddRow(
			projID, "tenant-a", orgID, "Mycelis Development", "Core roadmap", "Stay modular", "active", "alice", now, now,
		))
	mock.ExpectCommit()

	created, err := store.Create(context.Background(), "tenant-a", "alice", CreateInput{
		Name:           "Mycelis Development",
		Purpose:        "Core roadmap",
		Instructions:   "Stay modular",
		OrganizationID: orgID,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.ID != projID || created.TenantID != "tenant-a" || created.OrganizationID != orgID {
		t.Fatalf("unexpected project: %+v", created)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql expectations: %v", err)
	}
}

func TestStore_GetAndArchive_TenantIsolatedAndNonDestructive(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	store := NewStore(db)
	projID := "33333333-3333-3333-3333-333333333333"
	now := time.Now().UTC()

	// Cross-tenant Get returns ErrNotFound.
	mock.ExpectBegin()
	mock.ExpectExec("SELECT set_config\\('app\\.current_tenant', \\$1, true\\)").
		WithArgs("tenant-b").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("SELECT id, tenant_id.*FROM projects").
		WithArgs(projID, "tenant-b").
		WillReturnError(sql.ErrNoRows)
	mock.ExpectRollback()

	if _, err := store.Get(context.Background(), "tenant-b", projID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound for cross-tenant Get, got %v", err)
	}

	// Non-destructive Archive updates status to 'archived'.
	mock.ExpectBegin()
	mock.ExpectExec("SELECT set_config\\('app\\.current_tenant', \\$1, true\\)").
		WithArgs("tenant-a").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("SELECT id, tenant_id.*FROM projects").
		WithArgs(projID, "tenant-a").
		WillReturnRows(sqlmock.NewRows(projectCols()).AddRow(
			projID, "tenant-a", "", "Research", "Notes", "", "active", "alice", now, now,
		))
	mock.ExpectQuery("UPDATE projects").
		WillReturnRows(sqlmock.NewRows(projectCols()).AddRow(
			projID, "tenant-a", "", "Research", "Notes", "", "archived", "alice", now, now,
		))
	mock.ExpectCommit()

	archived, err := store.Archive(context.Background(), "tenant-a", projID)
	if err != nil {
		t.Fatalf("Archive: %v", err)
	}
	if archived.Status != StatusArchived {
		t.Fatalf("expected status archived, got %s", archived.Status)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql expectations: %v", err)
	}
}
