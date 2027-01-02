package projects

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func subRowCols() []string {
	return []string{"id", "tenant_id", "project_id", "channel_id", "status", "subscribed_by", "revoked_by", "created_at", "revoked_at"}
}

func TestStore_SubscribeChannel_EnforcesTenantAndArchiveGuards(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	store := NewStore(db)
	projID := "11111111-1111-1111-1111-111111111111"
	chanID := "22222222-2222-2222-2222-222222222222"
	subID := "33333333-3333-3333-3333-333333333333"
	now := time.Now().UTC()

	// 1. Cross-tenant channel fails closed with ErrUnauthorizedChannel.
	mock.ExpectBegin()
	mock.ExpectExec("SELECT set_config\\('app\\.current_tenant', \\$1, true\\)").
		WithArgs("tenant-a").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("SELECT id, tenant_id.*FROM projects").
		WithArgs(projID, "tenant-a").
		WillReturnRows(sqlmock.NewRows(projectCols()).AddRow(
			projID, "tenant-a", "", "Mycelis Dev", "", "", "active", "erik", now, now,
		))
	mock.ExpectQuery("SELECT name, type, visibility.*FROM exchange_channels").
		WithArgs(chanID, "tenant-a").
		WillReturnError(sql.ErrNoRows)
	mock.ExpectRollback()

	if _, err := store.SubscribeChannel(context.Background(), "tenant-a", projID, chanID, "erik"); !errors.Is(err, ErrUnauthorizedChannel) {
		t.Fatalf("expected ErrUnauthorizedChannel for cross-tenant channel, got %v", err)
	}

	// 2. Archived project rejects channel subscription with ErrProjectArchived.
	mock.ExpectBegin()
	mock.ExpectExec("SELECT set_config\\('app\\.current_tenant', \\$1, true\\)").
		WithArgs("tenant-a").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("SELECT id, tenant_id.*FROM projects").
		WithArgs(projID, "tenant-a").
		WillReturnRows(sqlmock.NewRows(projectCols()).AddRow(
			projID, "tenant-a", "", "Archived", "", "", "archived", "erik", now, now,
		))
	mock.ExpectRollback()

	if _, err := store.SubscribeChannel(context.Background(), "tenant-a", projID, chanID, "erik"); !errors.Is(err, ErrProjectArchived) {
		t.Fatalf("expected ErrProjectArchived, got %v", err)
	}

	// 3. Same-tenant active project & authorized channel succeeds.
	mock.ExpectBegin()
	mock.ExpectExec("SELECT set_config\\('app\\.current_tenant', \\$1, true\\)").
		WithArgs("tenant-a").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("SELECT id, tenant_id.*FROM projects").
		WithArgs(projID, "tenant-a").
		WillReturnRows(sqlmock.NewRows(projectCols()).AddRow(
			projID, "tenant-a", "", "Mycelis Dev", "", "", "active", "erik", now, now,
		))
	mock.ExpectQuery("SELECT name, type, visibility.*FROM exchange_channels").
		WithArgs(chanID, "tenant-a").
		WillReturnRows(sqlmock.NewRows([]string{"name", "type", "visibility", "sensitivity_class", "description"}).
			AddRow("engineering.shared", "output", "advanced", "operational", "Shared engineering briefs"))
	mock.ExpectQuery("INSERT INTO project_channel_subscriptions").
		WillReturnRows(sqlmock.NewRows(subRowCols()).AddRow(
			subID, "tenant-a", projID, chanID, "active", "erik", "", now, nil,
		))
	mock.ExpectCommit()

	sub, err := store.SubscribeChannel(context.Background(), "tenant-a", projID, chanID, "erik")
	if err != nil {
		t.Fatalf("SubscribeChannel: %v", err)
	}
	if sub.ChannelName != "engineering.shared" || sub.Status != "active" || sub.ChannelID != chanID {
		t.Fatalf("unexpected subscription: %+v", sub)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql expectations: %v", err)
	}
}

func TestStore_ActiveChannelIDs_AndRevoke(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	store := NewStore(db)
	projID := "11111111-1111-1111-1111-111111111111"
	chanID := "22222222-2222-2222-2222-222222222222"
	subID := "33333333-3333-3333-3333-333333333333"
	now := time.Now().UTC()

	// ActiveChannelIDs returns only server-verified active channels.
	mock.ExpectBegin()
	mock.ExpectExec("SELECT set_config\\('app\\.current_tenant', \\$1, true\\)").
		WithArgs("tenant-a").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("SELECT s\\.channel_id::text.*FROM project_channel_subscriptions").
		WithArgs("tenant-a", projID).
		WillReturnRows(sqlmock.NewRows([]string{"channel_id"}).AddRow(chanID))
	mock.ExpectCommit()

	ids, err := store.ActiveChannelIDs(context.Background(), "tenant-a", projID)
	if err != nil {
		t.Fatalf("ActiveChannelIDs: %v", err)
	}
	if len(ids) != 1 || ids[0] != chanID {
		t.Fatalf("expected [%s], got %v", chanID, ids)
	}

	// RevokeChannelSubscription transitions active -> revoked.
	mock.ExpectBegin()
	mock.ExpectExec("SELECT set_config\\('app\\.current_tenant', \\$1, true\\)").
		WithArgs("tenant-a").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("SELECT id, tenant_id.*FROM projects").
		WithArgs(projID, "tenant-a").
		WillReturnRows(sqlmock.NewRows(projectCols()).AddRow(
			projID, "tenant-a", "", "Mycelis Dev", "", "", "active", "erik", now, now,
		))
	mock.ExpectQuery("UPDATE project_channel_subscriptions").
		WithArgs("tenant-a", projID, chanID, "erik").
		WillReturnRows(sqlmock.NewRows(subRowCols()).AddRow(
			subID, "tenant-a", projID, chanID, "revoked", "erik", "erik", now, now,
		))
	mock.ExpectCommit()

	revoked, err := store.RevokeChannelSubscription(context.Background(), "tenant-a", projID, chanID, "erik")
	if err != nil {
		t.Fatalf("RevokeChannelSubscription: %v", err)
	}
	if revoked.Status != "revoked" || revoked.RevokedAt == nil {
		t.Fatalf("expected revoked subscription with timestamp, got %+v", revoked)
	}

	// Second revoke fails closed with ErrSubscriptionNotFound.
	mock.ExpectBegin()
	mock.ExpectExec("SELECT set_config\\('app\\.current_tenant', \\$1, true\\)").
		WithArgs("tenant-a").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("SELECT id, tenant_id.*FROM projects").
		WithArgs(projID, "tenant-a").
		WillReturnRows(sqlmock.NewRows(projectCols()).AddRow(
			projID, "tenant-a", "", "Mycelis Dev", "", "", "active", "erik", now, now,
		))
	mock.ExpectQuery("UPDATE project_channel_subscriptions").
		WithArgs("tenant-a", projID, chanID, "erik").
		WillReturnError(sql.ErrNoRows)
	mock.ExpectRollback()

	if _, err := store.RevokeChannelSubscription(context.Background(), "tenant-a", projID, chanID, "erik"); !errors.Is(err, ErrSubscriptionNotFound) {
		t.Fatalf("expected ErrSubscriptionNotFound on repeat revoke, got %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql expectations: %v", err)
	}
}
