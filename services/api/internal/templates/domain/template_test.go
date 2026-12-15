package domain_test

import (
	"errors"
	"testing"
	"time"

	"github.com/accountings-pro/api/internal/templates/domain"
)

func TestNewTemplate(t *testing.T) {
	now := time.Date(2026, time.December, 10, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name        string
		title       string
		description string
		category    domain.Category
		tier        domain.PlanTier
		format      string
		wantErr     error
	}{
		{
			name:        "creates valid template and normalizes format",
			title:       "  Annual Balance Sheet  ",
			description: "Complete IFRS balance sheet",
			category:    domain.CategoryBalance,
			tier:        domain.TierPro,
			format:      " XLSX ",
			wantErr:     nil,
		},
		{
			name:        "rejects empty title",
			title:       "   ",
			description: "desc",
			category:    domain.CategoryTax,
			tier:        domain.TierBasic,
			format:      "xlsx",
			wantErr:     domain.ErrEmptyTitle,
		},
		{
			name:        "rejects invalid category",
			title:       "Tax Sheet",
			description: "desc",
			category:    domain.Category("unknown"),
			tier:        domain.TierBasic,
			format:      "xlsx",
			wantErr:     domain.ErrInvalidCategory,
		},
		{
			name:        "rejects invalid plan tier",
			title:       "Tax Sheet",
			description: "desc",
			category:    domain.CategoryTax,
			tier:        domain.PlanTier("enterprise"),
			format:      "xlsx",
			wantErr:     domain.ErrInvalidTier,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := domain.NewTemplate("tpl-1", tt.title, tt.description, tt.category, tt.tier, tt.format, now)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewTemplate() error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr == nil {
				if got.Format != "xlsx" {
					t.Errorf("got format %q, want %q", got.Format, "xlsx")
				}
				if got.Title != "Annual Balance Sheet" {
					t.Errorf("got trimmed title %q, want %q", got.Title, "Annual Balance Sheet")
				}
			}
		})
	}
}
