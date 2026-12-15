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

// EntryRepository is the outbound persistence port for posted journal entries.
type EntryRepository interface {
	List(ctx context.Context) ([]domain.PostedEntry, error)
	Save(ctx context.Context, entry domain.PostedEntry) error
	Delete(ctx context.Context, id string) error
}

// IDGenerator abstracts identifier generation to keep use cases deterministic in tests.
type IDGenerator interface {
	NewID() string
}
