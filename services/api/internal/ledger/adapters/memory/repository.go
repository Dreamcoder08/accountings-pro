package memory

import (
	"context"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/accountings-pro/api/internal/ledger/adapters/goengine"
	"github.com/accountings-pro/api/internal/ledger/domain"
)

type Repository struct {
	mu      sync.RWMutex
	entries []domain.PostedEntry
	periods map[string]domain.AccountingPeriod
}

// DefaultSeedPeriods returns the initial accounting periods used across memory and Postgres stores.
func DefaultSeedPeriods() []domain.AccountingPeriod {
	base := time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC)
	closedAt := base
	return []domain.AccountingPeriod{
		{
			Period:    "2026-11",
			Status:    domain.PeriodClosed,
			ClosedAt:  &closedAt,
			UpdatedAt: base,
		},
		{
			Period:    "2026-12",
			Status:    domain.PeriodOpen,
			ClosedAt:  nil,
			UpdatedAt: base,
		},
	}
}

// DefaultSeedEntries returns the initial posted journal entries used across memory and Postgres stores.
func DefaultSeedEntries() []domain.PostedEntry {
	base := time.Date(2026, time.December, 5, 14, 0, 0, 0, time.UTC)
	return []domain.PostedEntry{
		{
			ID:        "je-seed-001",
			Reference: "JE-2026-001",
			Currency:  "USD",
			Period:    "2026-12",
			Status:    domain.EntryStatusPosted,
			Lines: []domain.LedgerLine{
				{AccountCode: "1101", Description: "Client advisory wire receipt", DebitCents: 1250000, CreditCents: 0},
				{AccountCode: "4101", Description: "Q4 financial advisory revenue", DebitCents: 0, CreditCents: 1250000},
			},
			TotalDebitCents:  1250000,
			TotalCreditCents: 1250000,
			Engine:           goengine.EngineName,
			Provenance: domain.EntryProvenance{
				SourceType: domain.SourceManual,
				Confidence: 1.0,
				Reasoning:  "Seeded Q4 advisory wire receipt",
			},
			PostedAt: base,
		},
		{
			ID:        "je-seed-002",
			Reference: "JE-2026-002",
			Currency:  "USD",
			Period:    "2026-12",
			Status:    domain.EntryStatusPosted,
			Lines: []domain.LedgerLine{
				{AccountCode: "5201", Description: "Production cloud compute & storage", DebitCents: 185000, CreditCents: 0},
				{AccountCode: "2101", Description: "Cloud vendor invoice payable", DebitCents: 0, CreditCents: 185000},
			},
			TotalDebitCents:  185000,
			TotalCreditCents: 185000,
			Engine:           goengine.EngineName,
			Provenance: domain.EntryProvenance{
				SourceType: domain.SourceCopilot,
				SourceRef:  "cop-seed-002",
				Confidence: 0.94,
				Reasoning:  "Drafted from monthly cloud infrastructure billing statement",
			},
			PostedAt: base.Add(24 * time.Hour),
		},
		{
			ID:        "je-seed-003",
			Reference: "JE-2026-003",
			Currency:  "USD",
			Period:    "2026-12",
			Status:    domain.EntryStatusPosted,
			Lines: []domain.LedgerLine{
				{AccountCode: "5101", Description: "Monthly engineering & finance payroll", DebitCents: 640000, CreditCents: 0},
				{AccountCode: "2201", Description: "Net salaries payable to staff", DebitCents: 0, CreditCents: 512000},
				{AccountCode: "2301", Description: "Payroll tax withholdings payable", DebitCents: 0, CreditCents: 128000},
			},
			TotalDebitCents:  640000,
			TotalCreditCents: 640000,
			Engine:           goengine.EngineName,
			Provenance: domain.EntryProvenance{
				SourceType: domain.SourceManual,
				Confidence: 1.0,
				Reasoning:  "Seeded monthly payroll accrual",
			},
			PostedAt: base.Add(48 * time.Hour),
		},
		{
			ID:        "je-seed-004",
			Reference: "JE-2026-004",
			Currency:  "USD",
			Period:    "2026-12",
			Status:    domain.EntryStatusPosted,
			Lines: []domain.LedgerLine{
				{AccountCode: "1201", Description: "Enterprise annual plan invoice", DebitCents: 490000, CreditCents: 0},
				{AccountCode: "4102", Description: "SaaS platform subscription revenue", DebitCents: 0, CreditCents: 490000},
			},
			TotalDebitCents:  490000,
			TotalCreditCents: 490000,
			Engine:           goengine.EngineName,
			Provenance: domain.EntryProvenance{
				SourceType: domain.SourceDocument,
				SourceRef:  "invoice-ent-2026-004.json",
				Confidence: 0.91,
				Reasoning:  "Ingested enterprise SaaS annual subscription invoice",
			},
			PostedAt: base.Add(72 * time.Hour),
		},
		{
			ID:        "je-seed-005",
			Reference: "JE-2026-005",
			Currency:  "USD",
			Period:    "2026-12",
			Status:    domain.EntryStatusPosted,
			Lines: []domain.LedgerLine{
				{AccountCode: "1501", Description: "Enterprise cluster & security hardware", DebitCents: 2850000, CreditCents: 0},
				{AccountCode: "2101", Description: "Equipment vendor payable", DebitCents: 0, CreditCents: 2850000},
			},
			TotalDebitCents:  2850000,
			TotalCreditCents: 2850000,
			Engine:           goengine.EngineName,
			Provenance: domain.EntryProvenance{
				SourceType: domain.SourceCopilot,
				SourceRef:  "cop-seed-005",
				Confidence: 0.92,
				Reasoning:  "High-value capital equipment purchase drafted by Copilot",
			},
			PostedAt: base.Add(84 * time.Hour),
		},
		{
			ID:        "je-seed-006",
			Reference: "JE-2026-006",
			Currency:  "USD",
			Period:    "2026-12",
			Status:    domain.EntryStatusPosted,
			Lines: []domain.LedgerLine{
				{AccountCode: "5301", Description: "Vendor consulting & travel receipt", DebitCents: 325000, CreditCents: 0},
				{AccountCode: "2101", Description: "Unclassified vendor payable", DebitCents: 0, CreditCents: 325000},
			},
			TotalDebitCents:  325000,
			TotalCreditCents: 325000,
			Engine:           goengine.EngineName,
			Provenance: domain.EntryProvenance{
				SourceType: domain.SourceDocument,
				SourceRef:  "receipt-scan-006.txt",
				Confidence: 0.74,
				Reasoning:  "Ingested plain-text vendor receipt with ambiguous expense classification",
			},
			PostedAt: base.Add(96 * time.Hour),
		},
	}
}

func NewSeededRepository() *Repository {
	periods := make(map[string]domain.AccountingPeriod)
	for _, p := range DefaultSeedPeriods() {
		periods[p.Period] = p
	}
	return &Repository{
		entries: DefaultSeedEntries(),
		periods: periods,
	}
}

func cloneEntry(e domain.PostedEntry) domain.PostedEntry {
	copied := e
	copied.Lines = slices.Clone(e.Lines)
	if e.ReversalOfEntryID != nil {
		v := *e.ReversalOfEntryID
		copied.ReversalOfEntryID = &v
	}
	if e.ReversedByEntryID != nil {
		v := *e.ReversedByEntryID
		copied.ReversedByEntryID = &v
	}
	return copied
}

func (r *Repository) List(_ context.Context) ([]domain.PostedEntry, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]domain.PostedEntry, 0, len(r.entries))
	for _, e := range r.entries {
		result = append(result, cloneEntry(e))
	}
	slices.SortFunc(result, func(a, b domain.PostedEntry) int {
		return b.PostedAt.Compare(a.PostedAt)
	})
	return result, nil
}

func (r *Repository) GetByID(_ context.Context, id string) (domain.PostedEntry, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, e := range r.entries {
		if e.ID == id {
			return cloneEntry(e), nil
		}
	}
	return domain.PostedEntry{}, domain.ErrEntryNotFound
}

func (r *Repository) Save(_ context.Context, entry domain.PostedEntry) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.entries = append(r.entries, cloneEntry(entry))
	return nil
}

func (r *Repository) MarkReversed(_ context.Context, id string, reversedByID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for i := range r.entries {
		if r.entries[i].ID == id {
			if r.entries[i].Status == domain.EntryStatusReversed {
				return domain.ErrEntryAlreadyReversed
			}
			revID := reversedByID
			r.entries[i].Status = domain.EntryStatusReversed
			r.entries[i].ReversedByEntryID = &revID
			return nil
		}
	}
	return domain.ErrEntryNotFound
}

func (r *Repository) ListPeriods(_ context.Context) ([]domain.AccountingPeriod, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	out := make([]domain.AccountingPeriod, 0, len(r.periods))
	for _, p := range r.periods {
		copied := p
		if p.ClosedAt != nil {
			t := *p.ClosedAt
			copied.ClosedAt = &t
		}
		out = append(out, copied)
	}
	slices.SortFunc(out, func(a, b domain.AccountingPeriod) int {
		return strings.Compare(b.Period, a.Period)
	})
	return out, nil
}

func (r *Repository) GetPeriod(_ context.Context, period string) (domain.AccountingPeriod, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	p, ok := r.periods[period]
	if !ok {
		return domain.AccountingPeriod{}, domain.ErrPeriodNotFound
	}
	copied := p
	if p.ClosedAt != nil {
		t := *p.ClosedAt
		copied.ClosedAt = &t
	}
	return copied, nil
}

func (r *Repository) UpsertPeriod(_ context.Context, period domain.AccountingPeriod) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	copied := period
	if period.ClosedAt != nil {
		t := *period.ClosedAt
		copied.ClosedAt = &t
	}
	r.periods[period.Period] = copied
	return nil
}
