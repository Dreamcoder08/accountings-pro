package application

import (
	"context"

	"github.com/accountings-pro/api/internal/exceptions/domain"
)

// ExceptionRepository is the outbound persistence port for governed autonomy exceptions.
type ExceptionRepository interface {
	List(ctx context.Context, statusFilter string) ([]domain.AccountingException, error)
	GetByID(ctx context.Context, id string) (domain.AccountingException, error)
	Save(ctx context.Context, ex domain.AccountingException) error
	Update(ctx context.Context, ex domain.AccountingException) error
}

// ExistingEntryReader reads posted ledger snapshots for duplicate detection.
type ExistingEntryReader interface {
	ListSnapshots(ctx context.Context) ([]domain.EntrySnapshot, error)
}

// IDGenerator abstracts identifier generation to keep use cases deterministic in tests.
type IDGenerator interface {
	NewID() string
}
