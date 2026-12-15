package memory

import (
	"context"
	"slices"
	"sync"
	"time"

	"github.com/accountings-pro/api/internal/exceptions/domain"
)

type Repository struct {
	mu         sync.RWMutex
	exceptions []domain.AccountingException
}

// DefaultSeedExceptions returns the 2 open exceptions linked to seeded ledger entries je-seed-005 and je-seed-006.
func DefaultSeedExceptions() []domain.AccountingException {
	base := time.Date(2026, time.December, 8, 16, 0, 0, 0, time.UTC)
	return []domain.AccountingException{
		{
			ID:             "exc-seed-001",
			EntryID:        "je-seed-005",
			EntryReference: "JE-2026-005",
			RuleCode:       domain.RuleHighValue,
			Severity:       domain.SeverityMedium,
			Confidence:     0.92,
			AmountCents:    2850000,
			Currency:       "USD",
			Title:          "High-value posting threshold exceeded",
			Reason:         "Entry JE-2026-005 totals USD 28500.00, exceeding the $25,000.00 governed autonomy limit.",
			Status:         domain.StatusOpen,
			CreatedAt:      base,
		},
		{
			ID:             "exc-seed-002",
			EntryID:        "je-seed-006",
			EntryReference: "JE-2026-006",
			RuleCode:       domain.RuleLowConfidence,
			Severity:       domain.SeverityMedium,
			Confidence:     0.74,
			AmountCents:    325000,
			Currency:       "USD",
			Title:          "Low AI confidence score",
			Reason:         "Entry JE-2026-006 was posted with 74% confidence, below the 85% autonomous approval threshold.",
			Status:         domain.StatusOpen,
			CreatedAt:      base.Add(12 * time.Hour),
		},
	}
}

func NewSeededRepository() *Repository {
	return &Repository{
		exceptions: DefaultSeedExceptions(),
	}
}

func cloneException(ex domain.AccountingException) domain.AccountingException {
	copied := ex
	if ex.ResolvedAt != nil {
		t := *ex.ResolvedAt
		copied.ResolvedAt = &t
	}
	return copied
}

func matchesStatusFilter(status domain.ExceptionStatus, filter string) bool {
	switch filter {
	case "", "all":
		return true
	case "resolved":
		return status == domain.StatusApproved || status == domain.StatusDismissed
	default:
		return string(status) == filter
	}
}

func (r *Repository) List(_ context.Context, statusFilter string) ([]domain.AccountingException, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	out := make([]domain.AccountingException, 0, len(r.exceptions))
	for _, ex := range r.exceptions {
		if matchesStatusFilter(ex.Status, statusFilter) {
			out = append(out, cloneException(ex))
		}
	}
	slices.SortFunc(out, func(a, b domain.AccountingException) int {
		return b.CreatedAt.Compare(a.CreatedAt)
	})
	return out, nil
}

func (r *Repository) GetByID(_ context.Context, id string) (domain.AccountingException, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, ex := range r.exceptions {
		if ex.ID == id {
			return cloneException(ex), nil
		}
	}
	return domain.AccountingException{}, domain.ErrExceptionNotFound
}

func (r *Repository) Save(_ context.Context, ex domain.AccountingException) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.exceptions = append(r.exceptions, cloneException(ex))
	return nil
}

func (r *Repository) Update(_ context.Context, ex domain.AccountingException) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for i := range r.exceptions {
		if r.exceptions[i].ID == ex.ID {
			r.exceptions[i] = cloneException(ex)
			return nil
		}
	}
	return domain.ErrExceptionNotFound
}
