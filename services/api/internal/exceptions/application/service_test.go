package application_test

import (
	"context"
	"errors"
	"testing"
	"time"

	exceptionsmem "github.com/accountings-pro/api/internal/exceptions/adapters/memory"
	"github.com/accountings-pro/api/internal/exceptions/application"
	"github.com/accountings-pro/api/internal/exceptions/domain"
)

type stubEntries struct {
	items []domain.EntrySnapshot
}

func (s stubEntries) ListSnapshots(_ context.Context) ([]domain.EntrySnapshot, error) {
	return s.items, nil
}

type fixedIDGen struct{ id string }

func (f fixedIDGen) NewID() string { return f.id }

func TestExceptionsService(t *testing.T) {
	fixedClock := func() time.Time {
		return time.Date(2026, time.December, 12, 11, 0, 0, 0, time.UTC)
	}

	t.Run("lists seeded open exceptions and filters by status", func(t *testing.T) {
		repo := exceptionsmem.NewSeededRepository()
		svc := application.NewService(repo, stubEntries{}, fixedIDGen{id: "exc-1"}, fixedClock)

		openItems, err := svc.ListExceptions(context.Background(), "open")
		if err != nil {
			t.Fatalf("ListExceptions(open) error = %v", err)
		}
		if len(openItems) != 2 {
			t.Fatalf("len(open) = %d, want 2", len(openItems))
		}

		if _, err := svc.ListExceptions(context.Background(), "bogus"); !errors.Is(err, domain.ErrInvalidStatusFilter) {
			t.Fatalf("ListExceptions(bogus) error = %v, want ErrInvalidStatusFilter", err)
		}
	})

	t.Run("evaluates and persists new exceptions for risky posted entries", func(t *testing.T) {
		repo := exceptionsmem.NewSeededRepository()
		svc := application.NewService(repo, stubEntries{
			items: []domain.EntrySnapshot{
				{ID: "je-1", Reference: "JE-PREV", Currency: "USD", AmountCents: 100000, Confidence: 1.0, Status: "posted"},
			},
		}, fixedIDGen{id: "exc-new"}, fixedClock)

		err := svc.EvaluateEntry(context.Background(), domain.EntrySnapshot{
			ID:          "je-2",
			Reference:   "JE-LOW",
			Currency:    "USD",
			AmountCents: 2600000,
			Confidence:  0.60,
			Status:      "posted",
		})
		if err != nil {
			t.Fatalf("EvaluateEntry() error = %v", err)
		}

		openItems, err := svc.ListExceptions(context.Background(), "open")
		if err != nil {
			t.Fatalf("ListExceptions() error = %v", err)
		}
		if len(openItems) != 4 {
			t.Fatalf("len(open) = %d, want 4 (2 seeded + 2 new)", len(openItems))
		}
	})

	t.Run("resolves open exception once and rejects double resolution", func(t *testing.T) {
		repo := exceptionsmem.NewSeededRepository()
		svc := application.NewService(repo, stubEntries{}, fixedIDGen{id: "exc-1"}, fixedClock)

		resolved, err := svc.ResolveException(context.Background(), "exc-seed-001", domain.ActionApprove, "CFO verified invoice")
		if err != nil {
			t.Fatalf("ResolveException() error = %v", err)
		}
		if resolved.Status != domain.StatusApproved || resolved.ResolutionNote != "CFO verified invoice" || resolved.ResolvedAt == nil {
			t.Fatalf("unexpected resolved exception: %+v", resolved)
		}

		if _, err := svc.ResolveException(context.Background(), "exc-seed-001", domain.ActionDismiss, "retry"); !errors.Is(err, domain.ErrAlreadyResolved) {
			t.Fatalf("second resolve error = %v, want ErrAlreadyResolved", err)
		}
	})
}
