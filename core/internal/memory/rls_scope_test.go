package memory

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestAuthorizeRetrievalOptions_BlocksCrossTenantSpoofing(t *testing.T) {
	scope := RetrievalScope{
		TenantID:     "tenant-alpha",
		CallerRole:   "operator",
		AllowGlobal:  true,
		AllowPrivate: true,
	}

	_, err := AuthorizeRetrievalOptions(scope, SemanticSearchOptions{
		TenantID: "tenant-beta",
		Limit:    5,
	})
	if !errors.Is(err, ErrCrossTenantAccessDenied) {
		t.Fatalf("expected ErrCrossTenantAccessDenied, got %v", err)
	}
}

func TestAuthorizeRetrievalOptions_BlocksCrossProjectAndUnauthorizedChannel(t *testing.T) {
	scope := RetrievalScope{
		TenantID:          "tenant-alpha",
		ProjectID:         "proj-1",
		AllowedChannelIDs: []string{"chan-a", "chan-b"},
		AllowGlobal:       false,
		AllowPrivate:      true,
	}

	if _, err := AuthorizeRetrievalOptions(scope, SemanticSearchOptions{ProjectID: "proj-2"}); !errors.Is(err, ErrCrossTenantAccessDenied) {
		t.Fatalf("expected cross-project denial, got %v", err)
	}
	if _, err := AuthorizeRetrievalOptions(scope, SemanticSearchOptions{AllowedChannelIDs: []string{"chan-c"}}); !errors.Is(err, ErrCrossTenantAccessDenied) {
		t.Fatalf("expected unauthorized channel denial, got %v", err)
	}

	opts, err := AuthorizeRetrievalOptions(scope, SemanticSearchOptions{AllowGlobal: true})
	if err != nil {
		t.Fatalf("expected valid scope to succeed, got %v", err)
	}
	if opts.TenantID != "tenant-alpha" || opts.ProjectID != "proj-1" {
		t.Fatalf("unexpected locked scope: tenant=%q project=%q", opts.TenantID, opts.ProjectID)
	}
	if opts.AllowGlobal {
		t.Fatalf("expected AllowGlobal=false to override caller option")
	}
	if len(opts.AllowedChannelIDs) != 2 {
		t.Fatalf("expected 2 authorized channels propagated, got %v", opts.AllowedChannelIDs)
	}
}

func TestAuthorizeRetrievalOptions_ViewerExcludesRestrictedAndPrivate(t *testing.T) {
	scope := RetrievalScope{
		TenantID:     "default",
		CallerRole:   "viewer",
		AllowGlobal:  true,
		AllowPrivate: false,
	}

	if _, err := AuthorizeRetrievalOptions(scope, SemanticSearchOptions{Visibility: "private"}); !errors.Is(err, ErrCrossTenantAccessDenied) {
		t.Fatalf("expected viewer private visibility denial, got %v", err)
	}

	opts, err := AuthorizeRetrievalOptions(scope, SemanticSearchOptions{
		Types: []string{"company_knowledge", "user_private_context", "private"},
	})
	if err != nil {
		t.Fatalf("expected viewer search to succeed, got %v", err)
	}
	if !opts.ExcludeRestricted {
		t.Fatalf("expected ExcludeRestricted=true for viewer")
	}
	if len(opts.Types) != 1 || opts.Types[0] != "company_knowledge" {
		t.Fatalf("expected private types stripped, got %v", opts.Types)
	}
}

func TestValidateTenantID_RejectsUnsafeCharacters(t *testing.T) {
	if _, err := ValidateTenantID("tenant'; DROP TABLE context_vectors;--"); !errors.Is(err, ErrInvalidTenantScope) {
		t.Fatalf("expected ErrInvalidTenantScope for injection payload, got %v", err)
	}
	valid, err := ValidateTenantID(" org_42:prod.us-east ")
	if err != nil || valid != "org_42:prod.us-east" {
		t.Fatalf("expected valid normalized tenant ID, got %q err=%v", valid, err)
	}
}

func TestApplySessionTenantTx_ExecutesSetConfig(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	mock.ExpectBegin()
	mock.ExpectExec("SELECT set_config\\('app\\.current_tenant', \\$1, true\\)").
		WithArgs("tenant-alpha").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("begin tx: %v", err)
	}
	if err := ApplySessionTenantTx(context.Background(), tx, "tenant-alpha"); err != nil {
		t.Fatalf("ApplySessionTenantTx: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit tx: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql expectations: %v", err)
	}
}

func TestSemanticSearchWithOptions_ProjectChannelAndRestrictedPredicates(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	svc := NewServiceWithDB(db)
	now := time.Now().UTC()
	rows := sqlmock.NewRows([]string{"id", "content", "metadata", "score", "created_at"}).
		AddRow("vec-proj-1", "Scoped architecture note", `{"tenant_id":"tenant-alpha","project_id":"proj-1","channel_id":"chan-a"}`, 0.93, now)

	expectedSQL := strings.Join([]string{
		"SELECT id, content, metadata",
		"project_id",
		"channel_id",
		"sensitivity_class",
	}, ".*")
	mock.ExpectBegin()
	mock.ExpectExec("SELECT set_config\\('app\\.current_tenant', \\$1, true\\)").
		WithArgs("tenant-alpha").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(expectedSQL).
		WithArgs(sqlmock.AnyArg(), "tenant-alpha", "proj-1", "chan-a", 5).
		WillReturnRows(rows)
	mock.ExpectCommit()

	results, err := svc.SemanticSearchWithOptions(context.Background(), []float64{0.1, 0.2}, SemanticSearchOptions{
		Limit:             5,
		TenantID:          "tenant-alpha",
		ProjectID:         "proj-1",
		AllowedChannelIDs: []string{"chan-a"},
		ExcludeRestricted: true,
		AllowGlobal:       false,
	})
	if err != nil {
		t.Fatalf("SemanticSearchWithOptions: %v", err)
	}
	if len(results) != 1 || results[0].ID != "vec-proj-1" {
		t.Fatalf("unexpected results: %+v", results)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql expectations: %v", err)
	}
}
