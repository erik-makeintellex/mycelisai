package exchange

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/mycelis/core/internal/memory"
)

func TestService_NonDefaultTenantPinsRLSSessionAndFiltersQueries(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	svc := NewService(db, nil, nil)
	ctx := WithActor(context.Background(), Actor{
		UserID:   "u-b",
		TenantID: "tenant-b",
		Role:     "admin",
		Scopes:   []string{"*"},
	})

	now := time.Now().UTC()
	chID := uuid.New()

	mock.ExpectBegin()
	mock.ExpectExec("SELECT set_config\\('app\\.current_tenant', \\$1, true\\)").
		WithArgs("tenant-b").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("FROM exchange_channels.*WHERE tenant_id = \\$1").
		WithArgs("tenant-b").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "name", "channel_type", "owner", "participants", "reviewers",
			"schema_id", "retention_policy", "visibility", "sensitivity_class",
			"description", "metadata", "created_at",
		}).AddRow(
			chID.String(), "work", "work", "soma", `[]`, `[]`,
			"WorkItem", "30d", "default", "team_scoped", "Work channel", []byte(`{}`), now,
		))
	mock.ExpectCommit()

	channels, err := svc.ListChannels(ctx)
	if err != nil {
		t.Fatalf("ListChannels: %v", err)
	}
	if len(channels) != 1 || channels[0].Name != "work" {
		t.Fatalf("unexpected channels: %+v", channels)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql expectations: %v", err)
	}
}

type stubScopedVectorStore struct {
	lastOpts memory.SemanticSearchOptions
	results  []memory.VectorResult
}

func (s *stubScopedVectorStore) StoreVector(_ context.Context, _ string, _ []float64, _ map[string]any) error {
	return nil
}

func (s *stubScopedVectorStore) SemanticSearch(_ context.Context, _ []float64, _ int) ([]memory.VectorResult, error) {
	return s.results, nil
}

func (s *stubScopedVectorStore) SemanticSearchWithOptions(_ context.Context, _ []float64, opts memory.SemanticSearchOptions) ([]memory.VectorResult, error) {
	s.lastOpts = opts
	return s.results, nil
}

func TestService_SearchScopesVectorLookupToCallerTenant(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	vecStore := &stubScopedVectorStore{
		results: []memory.VectorResult{
			{
				ID:      "v-foreign",
				Content: "foreign tenant secret",
				Metadata: map[string]any{
					"source":           "exchange_item",
					"tenant_id":        "tenant-a",
					"exchange_item_id": uuid.New().String(),
				},
			},
		},
	}
	svc := NewService(db, func(_ context.Context, _ string) ([]float64, error) {
		return []float64{0.1, 0.2}, nil
	}, vecStore)

	ctx := WithActor(context.Background(), Actor{
		UserID:   "u-b",
		TenantID: "tenant-b",
		Role:     "admin",
	})
	hits, err := svc.Search(ctx, "secret", 5)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if vecStore.lastOpts.TenantID != "tenant-b" {
		t.Fatalf("expected vector search pinned to tenant-b, got %q", vecStore.lastOpts.TenantID)
	}
	if len(hits) != 0 {
		t.Fatalf("expected foreign tenant hit filtered out, got %d hits", len(hits))
	}
}
