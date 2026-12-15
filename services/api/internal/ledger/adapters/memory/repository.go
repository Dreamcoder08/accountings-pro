package memory

import (
	"context"
	"slices"
	"sync"
	"time"

	"github.com/accountings-pro/api/internal/ledger/adapters/goengine"
	"github.com/accountings-pro/api/internal/ledger/domain"
)

type Repository struct {
	mu      sync.RWMutex
	entries []domain.PostedEntry
}

func NewSeededRepository() *Repository {
	base := time.Date(2026, time.December, 5, 14, 0, 0, 0, time.UTC)
	return &Repository{
		entries: []domain.PostedEntry{
			{
				ID:        "je-seed-001",
				Reference: "JE-2026-001",
				Currency:  "USD",
				Lines: []domain.LedgerLine{
					{AccountCode: "1101", Description: "Client advisory wire receipt", DebitCents: 1250000, CreditCents: 0},
					{AccountCode: "4101", Description: "Q4 financial advisory revenue", DebitCents: 0, CreditCents: 1250000},
				},
				TotalDebitCents:  1250000,
				TotalCreditCents: 1250000,
				Engine:           goengine.EngineName,
				PostedAt:         base,
			},
			{
				ID:        "je-seed-002",
				Reference: "JE-2026-002",
				Currency:  "USD",
				Lines: []domain.LedgerLine{
					{AccountCode: "5201", Description: "Production cloud compute & storage", DebitCents: 185000, CreditCents: 0},
					{AccountCode: "2101", Description: "Cloud vendor invoice payable", DebitCents: 0, CreditCents: 185000},
				},
				TotalDebitCents:  185000,
				TotalCreditCents: 185000,
				Engine:           goengine.EngineName,
				PostedAt:         base.Add(24 * time.Hour),
			},
			{
				ID:        "je-seed-003",
				Reference: "JE-2026-003",
				Currency:  "USD",
				Lines: []domain.LedgerLine{
					{AccountCode: "5101", Description: "Monthly engineering & finance payroll", DebitCents: 640000, CreditCents: 0},
					{AccountCode: "2201", Description: "Net salaries payable to staff", DebitCents: 0, CreditCents: 512000},
					{AccountCode: "2301", Description: "Payroll tax withholdings payable", DebitCents: 0, CreditCents: 128000},
				},
				TotalDebitCents:  640000,
				TotalCreditCents: 640000,
				Engine:           goengine.EngineName,
				PostedAt:         base.Add(48 * time.Hour),
			},
			{
				ID:        "je-seed-004",
				Reference: "JE-2026-004",
				Currency:  "USD",
				Lines: []domain.LedgerLine{
					{AccountCode: "1201", Description: "Enterprise annual plan invoice", DebitCents: 490000, CreditCents: 0},
					{AccountCode: "4102", Description: "SaaS platform subscription revenue", DebitCents: 0, CreditCents: 490000},
				},
				TotalDebitCents:  490000,
				TotalCreditCents: 490000,
				Engine:           goengine.EngineName,
				PostedAt:         base.Add(72 * time.Hour),
			},
		},
	}
}

func (r *Repository) List(_ context.Context) ([]domain.PostedEntry, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]domain.PostedEntry, 0, len(r.entries))
	for _, e := range r.entries {
		copied := e
		copied.Lines = slices.Clone(e.Lines)
		result = append(result, copied)
	}
	slices.SortFunc(result, func(a, b domain.PostedEntry) int {
		return b.PostedAt.Compare(a.PostedAt)
	})
	return result, nil
}

func (r *Repository) Save(_ context.Context, entry domain.PostedEntry) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	copied := entry
	copied.Lines = slices.Clone(entry.Lines)
	r.entries = append(r.entries, copied)
	return nil
}

func (r *Repository) Delete(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for i := range r.entries {
		if r.entries[i].ID == id {
			r.entries = slices.Delete(r.entries, i, i+1)
			return nil
		}
	}
	return domain.ErrEntryNotFound
}
