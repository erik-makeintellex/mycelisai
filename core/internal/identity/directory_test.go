package identity

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

type jsonActorArg struct{ expected string }

func (a jsonActorArg) Match(v driver.Value) bool {
	raw, ok := v.(string)
	if !ok {
		return false
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		return false
	}
	return payload["actor"] == a.expected
}

func directoryUserColumns() []string {
	return []string{
		"id", "account_id", "username", "display_name", "email", "role",
		"status", "external_subject", "created_at", "updated_at", "last_login_at",
	}
}

func TestDirectoryNilDBReturnsErrors(t *testing.T) {
	store, ctx := NewStore(nil), context.Background()
	if _, err := store.EnsureDefaultAccount(ctx); err == nil {
		t.Fatal("expected error from EnsureDefaultAccount on nil db")
	}
	if _, err := store.EnsureSystemRole(ctx, "operator"); err == nil {
		t.Fatal("expected error from EnsureSystemRole on nil db")
	}
	if _, err := store.ListDirectoryUsers(ctx, accountID); err == nil {
		t.Fatal("expected error from ListDirectoryUsers on nil db")
	}
	if _, err := store.UpsertDirectoryUser(ctx, accountID, User{Username: "alice"}, "viewer", userID); err == nil {
		t.Fatal("expected error from UpsertDirectoryUser on nil db")
	}
	if _, err := store.UpdateDirectoryUser(ctx, accountID, userID, "Alice", "active", "operator", userID); err == nil {
		t.Fatal("expected error from UpdateDirectoryUser on nil db")
	}
	if err := store.DeleteDirectoryUser(ctx, accountID, userID, userID); err == nil {
		t.Fatal("expected error from DeleteDirectoryUser on nil db")
	}
	if _, err := store.ListAuditEvents(ctx, accountID, 25); err == nil {
		t.Fatal("expected error from ListAuditEvents on nil db")
	}
}

func TestEnsureDefaultAccountSelectsOrCreates(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()

	now := time.Now()
	mock.ExpectQuery("SELECT id, tenant_id, slug, name, status").WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery("INSERT INTO accounts").
		WithArgs(sqlmock.AnyArg(), DefaultTenantID, "default", "Default Account", AccountStatusActive, "{}").
		WillReturnRows(sqlmock.NewRows(accountColumns()).
			AddRow(accountID, DefaultTenantID, "default", "Default Account", AccountStatusActive, "{}", now, now))

	acct, err := NewStore(db).EnsureDefaultAccount(context.Background())
	if err != nil || acct.ID != accountID || acct.Slug != "default" {
		t.Fatalf("unexpected EnsureDefaultAccount result: acct=%+v err=%v", acct, err)
	}
	assertExpectations(t, mock)
}

func TestListDirectoryUsersReturnsJoinedRoles(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()

	now := time.Now()
	mock.ExpectQuery("SELECT u.id, u.account_id, u.username").WithArgs(accountID).
		WillReturnRows(sqlmock.NewRows(directoryUserColumns()).
			AddRow(userID, accountID, "admin", "Admin", "admin@local", "owner", UserStatusActive, "", now, now, now).
			AddRow("11111111-1111-1111-1111-111111111111", accountID, "guest", "Guest", "guest@local", "viewer", UserStatusInvited, "", now, now, nil))

	users, err := NewStore(db).ListDirectoryUsers(context.Background(), accountID)
	if err != nil || len(users) != 2 || users[0].Role != "owner" || users[1].Role != "viewer" || users[0].LastLoginAt == nil || users[1].LastLoginAt != nil {
		t.Fatalf("unexpected ListDirectoryUsers result: users=%+v err=%v", users, err)
	}
	assertExpectations(t, mock)
}

func TestUpsertDirectoryUserAssignsRoleAndAudits(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()

	now, actorID := time.Now(), "00000000-0000-0000-0000-000000000001"
	mock.ExpectBegin()
	mock.ExpectQuery("INSERT INTO users").
		WithArgs(sqlmock.AnyArg(), accountID, "alice", "alice@acme.test", "Alice", UserStatusInvited, "").
		WillReturnRows(sqlmock.NewRows(userColumns()).
			AddRow(userID, accountID, "alice", "alice@acme.test", "Alice", UserStatusInvited, "", now, now, nil))
	mock.ExpectQuery("INSERT INTO roles").
		WithArgs(sqlmock.AnyArg(), "operator", "Operator", sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(roleID))
	mock.ExpectQuery("INSERT INTO org_memberships").
		WithArgs(sqlmock.AnyArg(), accountID, userID, "", roleID, UserStatusActive, nil).
		WillReturnRows(sqlmock.NewRows(membershipColumns()).
			AddRow("ffffffff-ffff-ffff-ffff-ffffffffffff", accountID, userID, "", roleID, UserStatusActive, now, now, nil))
	mock.ExpectExec(`INSERT INTO identity_audit_events .*SELECT id FROM users WHERE id = NULLIF\(\$3, ''\)::uuid`).
		WithArgs(sqlmock.AnyArg(), accountID, actorID, "user.upserted", "user", userID, "web_api", "identity.directory", jsonActorArg{expected: actorID}).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	created, err := NewStore(db).UpsertDirectoryUser(context.Background(), accountID, User{
		Username: "alice", DisplayName: "Alice", Email: "alice@acme.test", Status: UserStatusInvited,
	}, "operator", actorID)
	if err != nil || created.ID != userID || created.Role != "operator" || created.Status != UserStatusInvited {
		t.Fatalf("unexpected UpsertDirectoryUser result: created=%+v err=%v", created, err)
	}
	assertExpectations(t, mock)
}

func TestUpdateDirectoryUserRotatesRoleAndAudits(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()

	now, actorID := time.Now(), "00000000-0000-0000-0000-000000000001"
	mock.ExpectBegin()
	mock.ExpectQuery("UPDATE users SET display_name").
		WithArgs(accountID, userID, "Alice Admin", UserStatusActive).
		WillReturnRows(sqlmock.NewRows(userColumns()).
			AddRow(userID, accountID, "alice", "alice@acme.test", "Alice Admin", UserStatusActive, "", now, now, nil))
	mock.ExpectQuery("INSERT INTO roles").
		WithArgs(sqlmock.AnyArg(), "admin", "Admin", sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(roleID))
	mock.ExpectExec("UPDATE org_memberships SET status = 'disabled'").
		WithArgs(accountID, userID, roleID).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("INSERT INTO org_memberships").
		WithArgs(sqlmock.AnyArg(), accountID, userID, "", roleID, UserStatusActive, nil).
		WillReturnRows(sqlmock.NewRows(membershipColumns()).
			AddRow("ffffffff-ffff-ffff-ffff-ffffffffffff", accountID, userID, "", roleID, UserStatusActive, now, now, nil))
	mock.ExpectExec(`INSERT INTO identity_audit_events .*SELECT id FROM users WHERE id = NULLIF\(\$3, ''\)::uuid`).
		WithArgs(sqlmock.AnyArg(), accountID, actorID, "user.updated", "user", userID, "web_api", "identity.directory", jsonActorArg{expected: actorID}).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	updated, err := NewStore(db).UpdateDirectoryUser(context.Background(), accountID, userID, "Alice Admin", "active", "admin", actorID)
	if err != nil || updated.DisplayName != "Alice Admin" || updated.Role != "admin" || updated.Status != UserStatusActive {
		t.Fatalf("unexpected UpdateDirectoryUser result: updated=%+v err=%v", updated, err)
	}
	assertExpectations(t, mock)
}

func TestUpdateDirectoryUserValidatesUUIDAndHandlesMissing(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()

	if _, err := NewStore(db).UpdateDirectoryUser(context.Background(), accountID, "not-a-uuid", "Ghost", "", "", ""); err == nil {
		t.Fatal("expected invalid UUID error on UpdateDirectoryUser")
	}

	mock.ExpectBegin()
	mock.ExpectQuery("UPDATE users SET display_name").WithArgs(accountID, userID, "Ghost", "").WillReturnError(sql.ErrNoRows)
	mock.ExpectRollback()
	if _, err := NewStore(db).UpdateDirectoryUser(context.Background(), accountID, userID, "Ghost", "", "", ""); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected sql.ErrNoRows, got %v", err)
	}
	assertExpectations(t, mock)
}

func TestDeleteDirectoryUserSoftDeletesAndAudits(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()

	if err := NewStore(db).DeleteDirectoryUser(context.Background(), accountID, "bad-id", ""); err == nil {
		t.Fatal("expected invalid UUID error on DeleteDirectoryUser")
	}

	oidcActor := "oidc|admin-42"
	mock.ExpectBegin()
	mock.ExpectExec("UPDATE users SET status = 'deleted'").WithArgs(accountID, userID).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("UPDATE org_memberships SET status = 'disabled'").WithArgs(accountID, userID).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`INSERT INTO identity_audit_events .*SELECT id FROM users WHERE id = NULLIF\(\$3, ''\)::uuid`).
		WithArgs(sqlmock.AnyArg(), accountID, "", "user.deleted", "user", userID, "web_api", "identity.directory", jsonActorArg{expected: oidcActor}).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	if err := NewStore(db).DeleteDirectoryUser(context.Background(), accountID, userID, oidcActor); err != nil {
		t.Fatalf("DeleteDirectoryUser: %v", err)
	}

	mock.ExpectBegin()
	mock.ExpectExec("UPDATE users SET status = 'deleted'").WithArgs(accountID, userID).WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectRollback()
	if err := NewStore(db).DeleteDirectoryUser(context.Background(), accountID, userID, oidcActor); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected sql.ErrNoRows on second delete, got %v", err)
	}
	assertExpectations(t, mock)
}

func TestDirectoryMutationsRollbackOnAuditFailure(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()

	now, auditErr := time.Now(), errors.New("audit insert failed")
	store, ctx := NewStore(db), context.Background()

	// UpsertDirectoryUser rollback on audit failure
	mock.ExpectBegin()
	mock.ExpectQuery("INSERT INTO users").
		WillReturnRows(sqlmock.NewRows(userColumns()).
			AddRow(userID, accountID, "alice", "alice@acme.test", "Alice", UserStatusActive, "", now, now, nil))
	mock.ExpectQuery("INSERT INTO roles").WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(roleID))
	mock.ExpectQuery("INSERT INTO org_memberships").
		WillReturnRows(sqlmock.NewRows(membershipColumns()).
			AddRow("ffffffff-ffff-ffff-ffff-ffffffffffff", accountID, userID, "", roleID, UserStatusActive, now, now, nil))
	mock.ExpectExec("INSERT INTO identity_audit_events").WillReturnError(auditErr)
	mock.ExpectRollback()
	if _, err := store.UpsertDirectoryUser(ctx, accountID, User{Username: "alice"}, "viewer", userID); !errors.Is(err, auditErr) {
		t.Fatalf("expected upsert audit error, got %v", err)
	}

	// UpdateDirectoryUser rollback on audit failure
	mock.ExpectBegin()
	mock.ExpectQuery("UPDATE users SET display_name").
		WillReturnRows(sqlmock.NewRows(userColumns()).
			AddRow(userID, accountID, "alice", "alice@acme.test", "Alice 2", UserStatusActive, "", now, now, nil))
	mock.ExpectQuery("SELECT COALESCE\\(\\(SELECT r.key").WillReturnRows(sqlmock.NewRows([]string{"role"}).AddRow("viewer"))
	mock.ExpectExec("INSERT INTO identity_audit_events").WillReturnError(auditErr)
	mock.ExpectRollback()
	if _, err := store.UpdateDirectoryUser(ctx, accountID, userID, "Alice 2", "", "", userID); !errors.Is(err, auditErr) {
		t.Fatalf("expected update audit error, got %v", err)
	}

	// DeleteDirectoryUser rollback on audit failure
	mock.ExpectBegin()
	mock.ExpectExec("UPDATE users SET status = 'deleted'").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("UPDATE org_memberships SET status = 'disabled'").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("INSERT INTO identity_audit_events").WillReturnError(auditErr)
	mock.ExpectRollback()
	if err := store.DeleteDirectoryUser(ctx, accountID, userID, userID); !errors.Is(err, auditErr) {
		t.Fatalf("expected delete audit error, got %v", err)
	}
	assertExpectations(t, mock)
}

func TestListAuditEventsReturnsRecentOrder(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()

	now := time.Now()
	mock.ExpectQuery("SELECT id, account_id, COALESCE\\(actor_user_id::text").WithArgs(accountID, 50).
		WillReturnRows(sqlmock.NewRows(auditColumns()).
			AddRow("99999999-9999-9999-9999-999999999991", accountID, userID, "", "user.deleted", "user", userID, "web_api", "identity.directory", `{"status":"deleted"}`, now).
			AddRow("99999999-9999-9999-9999-999999999992", accountID, userID, "", "user.upserted", "user", userID, "web_api", "identity.directory", `{"role":"viewer"}`, now.Add(-time.Minute)))

	events, err := NewStore(db).ListAuditEvents(context.Background(), accountID, 0)
	if err != nil || len(events) != 2 || events[0].EventType != "user.deleted" || events[1].EventType != "user.upserted" {
		t.Fatalf("unexpected ListAuditEvents result: events=%+v err=%v", events, err)
	}
	assertExpectations(t, mock)
}
