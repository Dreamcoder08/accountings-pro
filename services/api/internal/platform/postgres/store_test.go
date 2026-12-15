package postgres_test

import (
	"context"
	"os"
	"testing"

	exceptionsapp "github.com/accountings-pro/api/internal/exceptions/application"
	ledgerapp "github.com/accountings-pro/api/internal/ledger/application"
	"github.com/accountings-pro/api/internal/platform/postgres"
	templatesapp "github.com/accountings-pro/api/internal/templates/application"
)

// Compile-time assertions that Postgres adapters implement every application repository port.
var (
	_ templatesapp.TemplateRepository   = (*postgres.TemplateStore)(nil)
	_ ledgerapp.EntryRepository         = (*postgres.LedgerStore)(nil)
	_ ledgerapp.PeriodRepository        = (*postgres.LedgerStore)(nil)
	_ exceptionsapp.ExceptionRepository = (*postgres.ExceptionStore)(nil)
)

func TestPostgresStoreIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping Postgres integration test in -short mode")
	}
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		t.Skip("DATABASE_URL not set; skipping Postgres integration test")
	}

	ctx := context.Background()
	store, err := postgres.NewStore(ctx, dbURL)
	if err != nil {
		t.Fatalf("NewStore() error = %v", err)
	}
	defer store.Close()

	tpls, err := store.Templates().List(ctx, "")
	if err != nil || len(tpls) == 0 {
		t.Fatalf("Templates().List() = (%d, %v), want seeded templates", len(tpls), err)
	}

	entries, err := store.Ledger().List(ctx)
	if err != nil || len(entries) == 0 {
		t.Fatalf("Ledger().List() = (%d, %v), want seeded entries", len(entries), err)
	}

	periods, err := store.Ledger().ListPeriods(ctx)
	if err != nil || len(periods) < 2 {
		t.Fatalf("Ledger().ListPeriods() = (%d, %v), want seeded periods", len(periods), err)
	}

	exs, err := store.Exceptions().List(ctx, "open")
	if err != nil || len(exs) == 0 {
		t.Fatalf("Exceptions().List(open) = (%d, %v), want seeded exceptions", len(exs), err)
	}
}
