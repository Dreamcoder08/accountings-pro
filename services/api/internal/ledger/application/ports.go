package application

import (
	"context"

	"github.com/accountings-pro/api/internal/ledger/domain"
)

// LedgerValidatorPort abstracts the double-entry validation engine.
// Phase 1 uses the pure Go adapter; Phase 2 can plug in a Rust (gRPC or WASM) adapter
// without modifying domain or HTTP layers.
type LedgerValidatorPort interface {
	Validate(ctx context.Context, entry domain.JournalEntry) (domain.ValidationResult, error)
}

// EntryRepository is the outbound persistence port for immutable posted journal entries.
type EntryRepository interface {
	List(ctx context.Context) ([]domain.PostedEntry, error)
	GetByID(ctx context.Context, id string) (domain.PostedEntry, error)
	Save(ctx context.Context, entry domain.PostedEntry) error
	MarkReversed(ctx context.Context, id string, reversedByID string) error
}

// PeriodRepository is the outbound persistence port for accounting periods.
type PeriodRepository interface {
	ListPeriods(ctx context.Context) ([]domain.AccountingPeriod, error)
	GetPeriod(ctx context.Context, period string) (domain.AccountingPeriod, error)
	UpsertPeriod(ctx context.Context, period domain.AccountingPeriod) error
}

// EntryPostedObserver receives newly posted entries for governed autonomy policy evaluation.
type EntryPostedObserver interface {
	OnEntryPosted(ctx context.Context, entry domain.PostedEntry) error
}

// IDGenerator abstracts identifier generation to keep use cases deterministic in tests.
type IDGenerator interface {
	NewID() string
}
