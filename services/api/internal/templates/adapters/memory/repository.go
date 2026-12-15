package memory

import (
	"context"
	"slices"
	"sync"
	"time"

	"github.com/accountings-pro/api/internal/templates/domain"
)

type Repository struct {
	mu        sync.RWMutex
	templates []domain.Template
}

// DefaultSeedTemplates returns the canonical starter templates shared across memory and Postgres stores.
func DefaultSeedTemplates() []domain.Template {
	base := time.Date(2026, time.December, 1, 12, 0, 0, 0, time.UTC)
	return []domain.Template{
		{
			ID:          "tpl-balance-001",
			Title:       "IFRS General Balance Sheet",
			Description: "Automated double-entry balance sheet workbook with asset, liability, and equity checks.",
			Category:    domain.CategoryBalance,
			Tier:        domain.TierBasic,
			Format:      "xlsx",
			CreatedAt:   base,
		},
		{
			ID:          "tpl-cashflow-002",
			Title:       "13-Week Cash Flow Forecast",
			Description: "Operating, investing, and financing cash flow projection model for SMB advisory.",
			Category:    domain.CategoryCashflow,
			Tier:        domain.TierPro,
			Format:      "xlsx",
			CreatedAt:   base.Add(24 * time.Hour),
		},
		{
			ID:          "tpl-tax-003",
			Title:       "Monthly VAT & Tax Reconciliation",
			Description: "Purchase and sales ledger reconciliation sheet ready for monthly tax filings.",
			Category:    domain.CategoryTax,
			Tier:        domain.TierPro,
			Format:      "xlsx",
			CreatedAt:   base.Add(48 * time.Hour),
		},
		{
			ID:          "tpl-audit-004",
			Title:       "External Audit Sampling Matrix",
			Description: "Materiality threshold calculator and substantive test workpaper template.",
			Category:    domain.CategoryAudit,
			Tier:        domain.TierPremium,
			Format:      "xlsx",
			CreatedAt:   base.Add(72 * time.Hour),
		},
		{
			ID:          "tpl-payroll-005",
			Title:       "Global Payroll & Tax Accrual Sheet",
			Description: "Multi-jurisdiction payroll register with employer taxes, withholdings, and accrual journal breakdown.",
			Category:    domain.CategoryPayroll,
			Tier:        domain.TierPro,
			Format:      "xlsx",
			CreatedAt:   base.Add(96 * time.Hour),
		},
	}
}

func NewSeededRepository() *Repository {
	return &Repository{
		templates: DefaultSeedTemplates(),
	}
}

func (r *Repository) List(_ context.Context, category domain.Category) ([]domain.Template, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]domain.Template, 0, len(r.templates))
	for _, tpl := range r.templates {
		if category == "" || tpl.Category == category {
			result = append(result, tpl)
		}
	}
	slices.SortFunc(result, func(a, b domain.Template) int {
		return b.CreatedAt.Compare(a.CreatedAt)
	})
	return result, nil
}

func (r *Repository) GetByID(_ context.Context, id string) (domain.Template, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, tpl := range r.templates {
		if tpl.ID == id {
			return tpl, nil
		}
	}
	return domain.Template{}, domain.ErrNotFound
}

func (r *Repository) Save(_ context.Context, tpl domain.Template) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.templates = append(r.templates, tpl)
	return nil
}

func (r *Repository) Update(_ context.Context, tpl domain.Template) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for i := range r.templates {
		if r.templates[i].ID == tpl.ID {
			r.templates[i] = tpl
			return nil
		}
	}
	return domain.ErrNotFound
}

func (r *Repository) Delete(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for i := range r.templates {
		if r.templates[i].ID == id {
			r.templates = slices.Delete(r.templates, i, i+1)
			return nil
		}
	}
	return domain.ErrNotFound
}
