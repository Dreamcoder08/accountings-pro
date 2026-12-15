package application_test

import (
	"context"
	"errors"
	"testing"
	"time"

	ledgermem "github.com/accountings-pro/api/internal/ledger/adapters/memory"
	"github.com/accountings-pro/api/internal/ledger/application"
	"github.com/accountings-pro/api/internal/ledger/domain"
)

// stubRustEngine simulates swapping the Phase 1 Go engine for a Phase 2 Rust adapter
// behind the exact same LedgerValidatorPort.
type stubRustEngine struct{}

func (stubRustEngine) Validate(_ context.Context, entry domain.JournalEntry) (domain.ValidationResult, error) {
	return domain.ValidateDoubleEntry(entry, "rust-grpc-v2-mock"), nil
}

type fixedIDGen struct{ id string }

func (f fixedIDGen) NewID() string { return f.id }

func TestLedgerService(t *testing.T) {
	fixedClock := func() time.Time {
		return time.Date(2026, time.December, 10, 15, 0, 0, 0, time.UTC)
	}

	t.Run("delegates validation to pluggable LedgerValidatorPort", func(t *testing.T) {
		svc := application.NewService(stubRustEngine{}, ledgermem.NewSeededRepository(), fixedIDGen{id: "je-1"}, fixedClock)

		res, err := svc.ValidateJournalEntry(context.Background(), domain.JournalEntry{
			Reference: "JE-RUST-PORT",
			Currency:  "USD",
			Lines: []domain.LedgerLine{
				{AccountCode: "1101", DebitCents: 5000, CreditCents: 0},
				{AccountCode: "4101", DebitCents: 0, CreditCents: 5000},
			},
		})
		if err != nil {
			t.Fatalf("ValidateJournalEntry() error = %v", err)
		}
		if !res.Balanced || res.Engine != "rust-grpc-v2-mock" {
			t.Fatalf("unexpected result: %+v", res)
		}
	})

	t.Run("posts valid balanced entry and updates trial balance summary", func(t *testing.T) {
		repo := ledgermem.NewSeededRepository()
		svc := application.NewService(stubRustEngine{}, repo, fixedIDGen{id: "je-posted-1"}, fixedClock)

		posted, err := svc.PostJournalEntry(context.Background(), domain.JournalEntry{
			Reference: "  JE-2026-099  ",
			Currency:  "usd",
			Lines: []domain.LedgerLine{
				{AccountCode: "1101", Description: "Consulting wire", DebitCents: 100000, CreditCents: 0},
				{AccountCode: "4101", Description: "Advisory fee", DebitCents: 0, CreditCents: 100000},
			},
		})
		if err != nil {
			t.Fatalf("PostJournalEntry() error = %v", err)
		}
		if posted.ID != "je-posted-1" || posted.Reference != "JE-2026-099" || posted.Currency != "USD" || posted.Engine != "rust-grpc-v2-mock" {
			t.Fatalf("unexpected posted entry: %+v", posted)
		}

		entries, err := svc.ListJournalEntries(context.Background())
		if err != nil {
			t.Fatalf("ListJournalEntries() error = %v", err)
		}
		if len(entries) != 5 || entries[0].ID != "je-posted-1" {
			t.Fatalf("expected newest entry first (count=5), got count=%d first=%s", len(entries), entries[0].ID)
		}

		summary, err := svc.GetLedgerSummary(context.Background())
		if err != nil {
			t.Fatalf("GetLedgerSummary() error = %v", err)
		}
		if summary.EntryCount != 5 || summary.BalancedCount != 5 {
			t.Fatalf("unexpected summary counts: %+v", summary)
		}
		if summary.TotalDebitCents != summary.TotalCreditCents || summary.TotalDebitCents != 2665000 {
			t.Fatalf("unexpected summary totals: debit=%d credit=%d", summary.TotalDebitCents, summary.TotalCreditCents)
		}
		if summary.ActiveAccountCount != 9 {
			t.Fatalf("ActiveAccountCount = %d, want 9", summary.ActiveAccountCount)
		}
	})

	t.Run("rejects unbalanced entry when posting", func(t *testing.T) {
		repo := ledgermem.NewSeededRepository()
		svc := application.NewService(stubRustEngine{}, repo, fixedIDGen{id: "je-bad"}, fixedClock)

		_, err := svc.PostJournalEntry(context.Background(), domain.JournalEntry{
			Reference: "JE-UNBALANCED",
			Currency:  "USD",
			Lines: []domain.LedgerLine{
				{AccountCode: "1101", DebitCents: 10000, CreditCents: 0},
				{AccountCode: "4101", DebitCents: 0, CreditCents: 9000},
			},
		})
		if !errors.Is(err, domain.ErrInvalidEntry) {
			t.Fatalf("PostJournalEntry() error = %v, want ErrInvalidEntry", err)
		}
	})

	t.Run("deletes existing entry and returns ErrEntryNotFound for unknown id", func(t *testing.T) {
		repo := ledgermem.NewSeededRepository()
		svc := application.NewService(stubRustEngine{}, repo, fixedIDGen{id: "je-x"}, fixedClock)

		if err := svc.DeleteJournalEntry(context.Background(), "je-seed-001"); err != nil {
			t.Fatalf("DeleteJournalEntry() unexpected error: %v", err)
		}
		if err := svc.DeleteJournalEntry(context.Background(), "je-seed-001"); !errors.Is(err, domain.ErrEntryNotFound) {
			t.Fatalf("DeleteJournalEntry() second call error = %v, want ErrEntryNotFound", err)
		}
	})
}
