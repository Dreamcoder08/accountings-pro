package application_test

import (
	"context"
	"testing"
	"time"

	"github.com/accountings-pro/api/internal/briefing/application"
)

type stubLedgerReader struct {
	snap    application.LedgerSnapshot
	periods []application.PeriodSnapshot
}

func (s stubLedgerReader) ReadLedgerSnapshot(_ context.Context) (application.LedgerSnapshot, error) {
	return s.snap, nil
}

func (s stubLedgerReader) ReadPeriods(_ context.Context) ([]application.PeriodSnapshot, error) {
	return s.periods, nil
}

type stubExceptionReader struct {
	open int
}

func (s stubExceptionReader) CountOpenExceptions(_ context.Context) (int, error) {
	return s.open, nil
}

func TestBriefingService(t *testing.T) {
	fixedClock := func() time.Time {
		return time.Date(2026, time.December, 15, 9, 0, 0, 0, time.UTC)
	}

	tests := []struct {
		name      string
		ledger    stubLedgerReader
		openEx    int
		wantScore int
		wantFirst string
	}{
		{
			name: "open exceptions reduce close readiness score and prioritize /exceptions",
			ledger: stubLedgerReader{
				snap: application.LedgerSnapshot{
					PostedCount:   6,
					ReversedCount: 1,
					TotalVolume:   5740000,
					CashBalance:   1250000,
					Balanced:      true,
				},
				periods: []application.PeriodSnapshot{
					{Period: "2026-12", Status: "open"},
					{Period: "2026-11", Status: "closed"},
				},
			},
			openEx:    2,
			wantScore: 70,
			wantFirst: "/exceptions",
		},
		{
			name: "clean balanced books with zero exceptions score 100",
			ledger: stubLedgerReader{
				snap: application.LedgerSnapshot{
					PostedCount: 4,
					TotalVolume: 2500000,
					CashBalance: 1250000,
					Balanced:    true,
				},
				periods: []application.PeriodSnapshot{
					{Period: "2026-12", Status: "open"},
				},
			},
			openEx:    0,
			wantScore: 100,
			wantFirst: "/trial-balance",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := application.NewService(tt.ledger, stubExceptionReader{open: tt.openEx}, fixedClock)
			got, err := svc.GetExecutiveBriefing(context.Background())
			if err != nil {
				t.Fatalf("GetExecutiveBriefing() error = %v", err)
			}
			if got.CloseReadinessScore != tt.wantScore {
				t.Errorf("CloseReadinessScore = %d, want %d", got.CloseReadinessScore, tt.wantScore)
			}
			if len(got.Actions) == 0 || got.Actions[0].TargetRoute != tt.wantFirst {
				t.Errorf("first action route = %v, want %s", got.Actions, tt.wantFirst)
			}
			if got.ActivePeriod != "2026-12" || got.CashBalanceCents != 1250000 {
				t.Errorf("unexpected briefing metadata: %+v", got)
			}
		})
	}
}
