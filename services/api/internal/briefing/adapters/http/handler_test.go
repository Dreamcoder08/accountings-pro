package httpadapter_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	httpadapter "github.com/accountings-pro/api/internal/briefing/adapters/http"
	"github.com/accountings-pro/api/internal/briefing/application"
	"github.com/accountings-pro/api/internal/briefing/domain"
)

type mockLedger struct{}

func (mockLedger) ReadLedgerSnapshot(_ context.Context) (application.LedgerSnapshot, error) {
	return application.LedgerSnapshot{
		PostedCount: 6,
		TotalVolume: 5740000,
		CashBalance: 1250000,
		Balanced:    true,
	}, nil
}

func (mockLedger) ReadPeriods(_ context.Context) ([]application.PeriodSnapshot, error) {
	return []application.PeriodSnapshot{{Period: "2026-12", Status: "open"}}, nil
}

type mockExceptions struct{}

func (mockExceptions) CountOpenExceptions(_ context.Context) (int, error) { return 2, nil }

func TestBriefingHTTPHandler(t *testing.T) {
	svc := application.NewService(mockLedger{}, mockExceptions{}, func() time.Time {
		return time.Date(2026, time.December, 15, 10, 0, 0, 0, time.UTC)
	})
	mux := http.NewServeMux()
	httpadapter.NewHandler(svc).RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/briefing", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var resp domain.ExecutiveBriefing
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.CloseReadinessScore != 70 || resp.OpenExceptionsCount != 2 || resp.ActivePeriod != "2026-12" {
		t.Fatalf("unexpected briefing response: %+v", resp)
	}
}
