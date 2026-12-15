package domain

import (
	"errors"
	"strings"
	"time"
)

type Category string

const (
	CategoryBalance  Category = "balance"
	CategoryCashflow Category = "cashflow"
	CategoryTax      Category = "tax"
	CategoryPayroll  Category = "payroll"
	CategoryAudit    Category = "audit"
)

type PlanTier string

const (
	TierBasic   PlanTier = "basic"
	TierPro     PlanTier = "pro"
	TierPremium PlanTier = "premium"
)

var (
	ErrNotFound         = errors.New("template not found")
	ErrEmptyTitle       = errors.New("template title is required")
	ErrEmptyDescription = errors.New("template description is required")
	ErrInvalidCategory  = errors.New("invalid template category")
	ErrInvalidTier      = errors.New("invalid plan tier")
	ErrInvalidFormat    = errors.New("template format is required")
)

type Template struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Category    Category  `json:"category"`
	Tier        PlanTier  `json:"tier"`
	Format      string    `json:"format"`
	CreatedAt   time.Time `json:"createdAt"`
}

func IsValidCategory(c Category) bool {
	switch c {
	case CategoryBalance, CategoryCashflow, CategoryTax, CategoryPayroll, CategoryAudit:
		return true
	default:
		return false
	}
}

func IsValidTier(t PlanTier) bool {
	switch t {
	case TierBasic, TierPro, TierPremium:
		return true
	default:
		return false
	}
}

func NewTemplate(id, title, description string, category Category, tier PlanTier, format string, now time.Time) (Template, error) {
	title = strings.TrimSpace(title)
	description = strings.TrimSpace(description)
	format = strings.TrimSpace(strings.ToLower(format))

	if title == "" {
		return Template{}, ErrEmptyTitle
	}
	if description == "" {
		return Template{}, ErrEmptyDescription
	}
	if !IsValidCategory(category) {
		return Template{}, ErrInvalidCategory
	}
	if !IsValidTier(tier) {
		return Template{}, ErrInvalidTier
	}
	if format == "" {
		return Template{}, ErrInvalidFormat
	}

	return Template{
		ID:          id,
		Title:       title,
		Description: description,
		Category:    category,
		Tier:        tier,
		Format:      format,
		CreatedAt:   now.UTC(),
	}, nil
}
