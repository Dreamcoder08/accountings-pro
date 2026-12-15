package application

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/accountings-pro/api/internal/ledger/domain"
)

const defaultEngineName = "go-native-v1"

type Option func(*Service)

// WithEntryObserver registers an observer invoked after a new entry is posted.
func WithEntryObserver(obs EntryPostedObserver) Option {
	return func(s *Service) {
		s.observer = obs
	}
}

type Service struct {
	validator LedgerValidatorPort
	repo      EntryRepository
	periods   PeriodRepository
	ids       IDGenerator
	clock     func() time.Time
	observer  EntryPostedObserver
}

func NewService(
	validator LedgerValidatorPort,
	repo EntryRepository,
	periods PeriodRepository,
	ids IDGenerator,
	clock func() time.Time,
	opts ...Option,
) *Service {
	if clock == nil {
		clock = time.Now
	}
	svc := &Service{
		validator: validator,
		repo:      repo,
		periods:   periods,
		ids:       ids,
		clock:     clock,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(svc)
		}
	}
	return svc
}

// SetEntryObserver attaches a post-commit observer after composition wiring.
func (s *Service) SetEntryObserver(obs EntryPostedObserver) {
	s.observer = obs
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

	if err := s.ensurePeriodOpen(ctx, normalized.Period); err != nil {
		return domain.PostedEntry{}, err
	}

	provenance := resolveProvenance(normalized.Provenance)
	posted := domain.PostedEntry{
		ID:               s.ids.NewID(),
		Reference:        normalized.Reference,
		Currency:         normalized.Currency,
		Period:           normalized.Period,
		Status:           domain.EntryStatusPosted,
		Lines:            normalized.Lines,
		TotalDebitCents:  validation.TotalDebitCents,
		TotalCreditCents: validation.TotalCreditCents,
		Engine:           validation.Engine,
		Provenance:       provenance,
		PostedAt:         s.clock().UTC(),
	}
	if err := s.repo.Save(ctx, posted); err != nil {
		return domain.PostedEntry{}, err
	}
	if s.observer != nil {
		if err := s.observer.OnEntryPosted(ctx, posted); err != nil {
			return domain.PostedEntry{}, err
		}
	}
	return posted, nil
}

func (s *Service) ReverseJournalEntry(ctx context.Context, id string, reason string) (domain.PostedEntry, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return domain.PostedEntry{}, domain.ErrEntryNotFound
	}

	orig, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return domain.PostedEntry{}, err
	}
	if orig.Status == domain.EntryStatusReversed || orig.ReversedByEntryID != nil {
		return domain.PostedEntry{}, domain.ErrEntryAlreadyReversed
	}
	if err := s.ensurePeriodOpen(ctx, orig.Period); err != nil {
		return domain.PostedEntry{}, err
	}

	reversalLines := domain.BuildReversalLines(orig.Lines)
	reasonText := strings.TrimSpace(reason)
	if reasonText == "" {
		reasonText = "Immutable reversal of " + orig.Reference
	}

	reversalCandidate := domain.JournalEntry{
		Reference: "REV-" + orig.Reference,
		Currency:  orig.Currency,
		Period:    orig.Period,
		Lines:     reversalLines,
		Provenance: &domain.EntryProvenance{
			SourceType: domain.SourceReversal,
			SourceRef:  orig.ID,
			Confidence: 1.0,
			Reasoning:  reasonText,
		},
	}

	validation, err := s.validator.Validate(ctx, reversalCandidate)
	if err != nil {
		return domain.PostedEntry{}, err
	}
	if !validation.Balanced || len(validation.Errors) > 0 {
		return domain.PostedEntry{}, domain.ValidationError{Errors: validation.Errors}
	}

	origID := orig.ID
	reversal := domain.PostedEntry{
		ID:                s.ids.NewID(),
		Reference:         reversalCandidate.Reference,
		Currency:          reversalCandidate.Currency,
		Period:            reversalCandidate.Period,
		Status:            domain.EntryStatusPosted,
		ReversalOfEntryID: &origID,
		Lines:             reversalLines,
		TotalDebitCents:   validation.TotalDebitCents,
		TotalCreditCents:  validation.TotalCreditCents,
		Engine:            validation.Engine,
		Provenance:        *reversalCandidate.Provenance,
		PostedAt:          s.clock().UTC(),
	}

	if err := s.repo.Save(ctx, reversal); err != nil {
		return domain.PostedEntry{}, err
	}
	if err := s.repo.MarkReversed(ctx, orig.ID, reversal.ID); err != nil {
		return domain.PostedEntry{}, err
	}
	return reversal, nil
}

func (s *Service) ListJournalEntries(ctx context.Context) ([]domain.PostedEntry, error) {
	return s.repo.List(ctx)
}

func (s *Service) ListAccounts(_ context.Context) []domain.Account {
	return domain.CanonicalAccounts()
}

func (s *Service) ListPeriods(ctx context.Context) ([]domain.AccountingPeriod, error) {
	if s.periods == nil {
		return []domain.AccountingPeriod{}, nil
	}
	return s.periods.ListPeriods(ctx)
}

func (s *Service) ClosePeriod(ctx context.Context, period string) (domain.AccountingPeriod, error) {
	return s.setPeriodStatus(ctx, period, domain.PeriodClosed)
}

func (s *Service) ReopenPeriod(ctx context.Context, period string) (domain.AccountingPeriod, error) {
	return s.setPeriodStatus(ctx, period, domain.PeriodOpen)
}

func (s *Service) setPeriodStatus(ctx context.Context, period string, status domain.PeriodStatus) (domain.AccountingPeriod, error) {
	trimmed := strings.TrimSpace(period)
	if !domain.IsValidPeriod(trimmed) {
		return domain.AccountingPeriod{}, domain.ErrInvalidPeriod
	}
	now := s.clock().UTC()
	var closedAt *time.Time
	if status == domain.PeriodClosed {
		closedAt = &now
	}
	updated := domain.AccountingPeriod{
		Period:    trimmed,
		Status:    status,
		ClosedAt:  closedAt,
		UpdatedAt: now,
	}
	if err := s.periods.UpsertPeriod(ctx, updated); err != nil {
		return domain.AccountingPeriod{}, err
	}
	return updated, nil
}

func (s *Service) ensurePeriodOpen(ctx context.Context, period string) error {
	if s.periods == nil {
		return nil
	}
	p, err := s.periods.GetPeriod(ctx, period)
	if err != nil {
		if errors.Is(err, domain.ErrPeriodNotFound) {
			return nil
		}
		return err
	}
	if p.Status == domain.PeriodClosed {
		return domain.ErrPeriodClosed
	}
	return nil
}

func (s *Service) GetLedgerSummary(ctx context.Context) (domain.LedgerSummary, error) {
	entries, err := s.repo.List(ctx)
	if err != nil {
		return domain.LedgerSummary{}, err
	}

	accountTotals := make(map[string]*domain.TrialBalanceRow)
	accountEntries := make(map[string]map[string]struct{})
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
				accountEntries[code] = make(map[string]struct{})
			}
			row.DebitCents += line.DebitCents
			row.CreditCents += line.CreditCents
			row.TotalDebitCents += line.DebitCents
			row.TotalCreditCents += line.CreditCents
			row.NetBalanceCents = row.DebitCents - row.CreditCents
			accountEntries[code][entry.ID] = struct{}{}
			row.EntryCount = len(accountEntries[code])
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
		Balanced:           totalDebit == totalCredit,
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
	period := strings.TrimSpace(entry.Period)
	if period == "" {
		period = domain.DefaultPeriod
	}
	return domain.JournalEntry{
		Reference:  strings.TrimSpace(entry.Reference),
		Currency:   strings.ToUpper(strings.TrimSpace(entry.Currency)),
		Period:     period,
		Lines:      lines,
		Provenance: entry.Provenance,
	}
}

func resolveProvenance(p *domain.EntryProvenance) domain.EntryProvenance {
	if p == nil {
		return domain.EntryProvenance{
			SourceType: domain.SourceManual,
			Confidence: 1.0,
			Reasoning:  "Manual ledger posting",
		}
	}
	src := p.SourceType
	if src == "" {
		src = domain.SourceManual
	}
	return domain.EntryProvenance{
		SourceType: src,
		SourceRef:  strings.TrimSpace(p.SourceRef),
		Confidence: p.Confidence,
		Reasoning:  strings.TrimSpace(p.Reasoning),
	}
}
