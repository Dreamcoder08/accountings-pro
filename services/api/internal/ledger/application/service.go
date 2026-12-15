package application

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/accountings-pro/api/internal/ledger/domain"
)

const defaultEngineName = "go-native-v1"

type Service struct {
	validator LedgerValidatorPort
	repo      EntryRepository
	ids       IDGenerator
	clock     func() time.Time
}

func NewService(validator LedgerValidatorPort, repo EntryRepository, ids IDGenerator, clock func() time.Time) *Service {
	if clock == nil {
		clock = time.Now
	}
	return &Service{
		validator: validator,
		repo:      repo,
		ids:       ids,
		clock:     clock,
	}
}

func (s *Service) ValidateJournalEntry(ctx context.Context, entry domain.JournalEntry) (domain.ValidationResult, error) {
	return s.validator.Validate(ctx, entry)
}

func (s *Service) PostJournalEntry(ctx context.Context, entry domain.JournalEntry) (domain.PostedEntry, error) {
	normalized := normalizeJournalEntry(entry)

	validation, err := s.validator.Validate(ctx, normalized)
	if err != nil {
		return domain.PostedEntry{}, err
	}
	if !validation.Balanced || len(validation.Errors) > 0 {
		return domain.PostedEntry{}, domain.ValidationError{Errors: validation.Errors}
	}

	posted := domain.PostedEntry{
		ID:               s.ids.NewID(),
		Reference:        normalized.Reference,
		Currency:         normalized.Currency,
		Lines:            normalized.Lines,
		TotalDebitCents:  validation.TotalDebitCents,
		TotalCreditCents: validation.TotalCreditCents,
		Engine:           validation.Engine,
		PostedAt:         s.clock().UTC(),
	}
	if err := s.repo.Save(ctx, posted); err != nil {
		return domain.PostedEntry{}, err
	}
	return posted, nil
}

func (s *Service) ListJournalEntries(ctx context.Context) ([]domain.PostedEntry, error) {
	return s.repo.List(ctx)
}

func (s *Service) DeleteJournalEntry(ctx context.Context, id string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return domain.ErrEntryNotFound
	}
	return s.repo.Delete(ctx, id)
}

func (s *Service) GetLedgerSummary(ctx context.Context) (domain.LedgerSummary, error) {
	entries, err := s.repo.List(ctx)
	if err != nil {
		return domain.LedgerSummary{}, err
	}

	accountTotals := make(map[string]*domain.TrialBalanceRow)
	var totalDebit int64
	var totalCredit int64
	balancedCount := 0
	engine := defaultEngineName

	for _, entry := range entries {
		if engine == defaultEngineName && entry.Engine != "" {
			engine = entry.Engine
		}
		if entry.TotalDebitCents == entry.TotalCreditCents && entry.TotalDebitCents > 0 {
			balancedCount++
		}
		totalDebit += entry.TotalDebitCents
		totalCredit += entry.TotalCreditCents

		for _, line := range entry.Lines {
			code := strings.TrimSpace(line.AccountCode)
			row, exists := accountTotals[code]
			if !exists {
				row = &domain.TrialBalanceRow{
					AccountCode: code,
					AccountName: domain.AccountName(code),
				}
				accountTotals[code] = row
			}
			row.DebitCents += line.DebitCents
			row.CreditCents += line.CreditCents
			row.NetBalanceCents = row.DebitCents - row.CreditCents
		}
	}

	accounts := make([]domain.TrialBalanceRow, 0, len(accountTotals))
	for _, row := range accountTotals {
		accounts = append(accounts, *row)
	}
	slices.SortFunc(accounts, func(a, b domain.TrialBalanceRow) int {
		return strings.Compare(a.AccountCode, b.AccountCode)
	})

	return domain.LedgerSummary{
		EntryCount:         len(entries),
		BalancedCount:      balancedCount,
		TotalDebitCents:    totalDebit,
		TotalCreditCents:   totalCredit,
		ActiveAccountCount: len(accounts),
		Engine:             engine,
		Accounts:           accounts,
	}, nil
}

func normalizeJournalEntry(entry domain.JournalEntry) domain.JournalEntry {
	lines := make([]domain.LedgerLine, len(entry.Lines))
	for i, l := range entry.Lines {
		lines[i] = domain.LedgerLine{
			AccountCode: strings.TrimSpace(l.AccountCode),
			Description: strings.TrimSpace(l.Description),
			DebitCents:  l.DebitCents,
			CreditCents: l.CreditCents,
		}
	}
	return domain.JournalEntry{
		Reference: strings.TrimSpace(entry.Reference),
		Currency:  strings.ToUpper(strings.TrimSpace(entry.Currency)),
		Lines:     lines,
	}
}
