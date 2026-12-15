package application

import (
	"context"
	"time"

	"github.com/accountings-pro/api/internal/briefing/domain"
)

type Service struct {
	ledger     LedgerReader
	exceptions ExceptionReader
	clock      func() time.Time
}

func NewService(ledger LedgerReader, exceptions ExceptionReader, clock func() time.Time) *Service {
	if clock == nil {
		clock = time.Now
	}
	return &Service{
		ledger:     ledger,
		exceptions: exceptions,
		clock:      clock,
	}
}

func (s *Service) GetExecutiveBriefing(ctx context.Context) (domain.ExecutiveBriefing, error) {
	ledgerSnap, err := s.ledger.ReadLedgerSnapshot(ctx)
	if err != nil {
		return domain.ExecutiveBriefing{}, err
	}

	periods, err := s.ledger.ReadPeriods(ctx)
	if err != nil {
		return domain.ExecutiveBriefing{}, err
	}

	openExceptions, err := s.exceptions.CountOpenExceptions(ctx)
	if err != nil {
		return domain.ExecutiveBriefing{}, err
	}

	activePeriod, periodStatus := selectActivePeriod(periods)

	return domain.ComputeBriefing(domain.BriefingInput{
		ActivePeriod:         activePeriod,
		PeriodStatus:         periodStatus,
		PostedEntriesCount:   ledgerSnap.PostedCount,
		ReversedEntriesCount: ledgerSnap.ReversedCount,
		TotalVolumeCents:     ledgerSnap.TotalVolume,
		CashBalanceCents:     ledgerSnap.CashBalance,
		Balanced:             ledgerSnap.Balanced,
		OpenExceptionsCount:  openExceptions,
		Now:                  s.clock(),
	}), nil
}

func selectActivePeriod(periods []PeriodSnapshot) (string, string) {
	if len(periods) == 0 {
		return "2026-12", "open"
	}
	for _, p := range periods {
		if p.Status == "open" {
			return p.Period, p.Status
		}
	}
	return periods[0].Period, periods[0].Status
}
