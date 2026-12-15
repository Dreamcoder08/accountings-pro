package application

import "context"

type PeriodSnapshot struct {
	Period string
	Status string
}

type LedgerSnapshot struct {
	PostedCount   int
	ReversedCount int
	TotalVolume   int64
	CashBalance   int64
	Balanced      bool
}

// LedgerReader abstracts read-only ledger & period state for the briefing slice.
type LedgerReader interface {
	ReadLedgerSnapshot(ctx context.Context) (LedgerSnapshot, error)
	ReadPeriods(ctx context.Context) ([]PeriodSnapshot, error)
}

// ExceptionReader abstracts open exception count lookup for the briefing slice.
type ExceptionReader interface {
	CountOpenExceptions(ctx context.Context) (int, error)
}
