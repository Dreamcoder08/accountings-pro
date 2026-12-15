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

type seqIDGen struct {
	ids []string
	idx int
}

func (g *seqIDGen) NewID() string {
	if g.idx >= len(g.ids) {
		return "je-extra"
	}
	id := g.ids[g.idx]
	g.idx++
	return id
}

type recordingObserver struct {
	entries []domain.PostedEntry
}

func (o *recordingObserver) OnEntryPosted(_ context.Context, entry domain.PostedEntry) error {
	o.entries = append(o.entries, entry)
	return nil
}

func TestLedgerService(t *testing.T) {
	fixedClock := func() time.Time {
		return time.Date(2026, time.December, 10, 15, 0, 0, 0, time.UTC)
	}

	t.Run("delegates validation to pluggable LedgerValidatorPort", func(t *testing.T) {
		repo := ledgermem.NewSeededRepository()
		svc := application.NewService(stubRustEngine{}, repo, repo, &seqIDGen{ids: []string{"je-1"}}, fixedClock)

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
		if !res.Balanced || !res.Valid || res.Engine != "rust-grpc-v2-mock" {
			t.Fatalf("unexpected result: %+v", res)
		}
	})

	t.Run("posts valid balanced entry with default period, provenance, observer hook, and updates summary", func(t *testing.T) {
		repo := ledgermem.NewSeededRepository()
		obs := &recordingObserver{}
		svc := application.NewService(stubRustEngine{}, repo, repo, &seqIDGen{ids: []string{"je-posted-1"}}, fixedClock, application.WithEntryObserver(obs))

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
		if posted.ID != "je-posted-1" || posted.Reference != "JE-2026-099" || posted.Currency != "USD" {
			t.Fatalf("unexpected posted entry: %+v", posted)
		}
		if posted.Period != domain.DefaultPeriod || posted.Status != domain.EntryStatusPosted {
			t.Fatalf("expected default period %s and status posted, got period=%q status=%q", domain.DefaultPeriod, posted.Period, posted.Status)
		}
		if posted.Provenance.SourceType != domain.SourceManual || posted.Provenance.Confidence != 1.0 {
			t.Fatalf("expected default manual provenance, got %+v", posted.Provenance)
		}
		if len(obs.entries) != 1 || obs.entries[0].ID != "je-posted-1" {
			t.Fatalf("expected observer to receive posted entry, got %+v", obs.entries)
		}

		entries, err := svc.ListJournalEntries(context.Background())
		if err != nil {
			t.Fatalf("ListJournalEntries() error = %v", err)
		}
		if len(entries) != 7 || entries[0].ID != "je-posted-1" {
			t.Fatalf("expected newest entry first (count=7), got count=%d first=%s", len(entries), entries[0].ID)
		}

		summary, err := svc.GetLedgerSummary(context.Background())
		if err != nil {
			t.Fatalf("GetLedgerSummary() error = %v", err)
		}
		if summary.EntryCount != 7 || summary.BalancedCount != 7 || !summary.Balanced {
			t.Fatalf("unexpected summary counts: %+v", summary)
		}
		if summary.TotalDebitCents != summary.TotalCreditCents {
			t.Fatalf("summary out of balance: debit=%d credit=%d", summary.TotalDebitCents, summary.TotalCreditCents)
		}
	})

	t.Run("rejects unbalanced entry when posting", func(t *testing.T) {
		repo := ledgermem.NewSeededRepository()
		svc := application.NewService(stubRustEngine{}, repo, repo, &seqIDGen{ids: []string{"je-bad"}}, fixedClock)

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

	t.Run("rejects posting into closed period and allows after reopen", func(t *testing.T) {
		repo := ledgermem.NewSeededRepository()
		svc := application.NewService(stubRustEngine{}, repo, repo, &seqIDGen{ids: []string{"je-closed-ok"}}, fixedClock)

		_, err := svc.PostJournalEntry(context.Background(), domain.JournalEntry{
			Reference: "JE-NOV-BLOCKED",
			Currency:  "USD",
			Period:    "2026-11",
			Lines: []domain.LedgerLine{
				{AccountCode: "1101", DebitCents: 10000, CreditCents: 0},
				{AccountCode: "4101", DebitCents: 0, CreditCents: 10000},
			},
		})
		if !errors.Is(err, domain.ErrPeriodClosed) {
			t.Fatalf("PostJournalEntry(2026-11) error = %v, want ErrPeriodClosed", err)
		}

		reopened, err := svc.ReopenPeriod(context.Background(), "2026-11")
		if err != nil || reopened.Status != domain.PeriodOpen {
			t.Fatalf("ReopenPeriod() = (%+v, %v)", reopened, err)
		}

		posted, err := svc.PostJournalEntry(context.Background(), domain.JournalEntry{
			Reference: "JE-NOV-ALLOWED",
			Currency:  "USD",
			Period:    "2026-11",
			Lines: []domain.LedgerLine{
				{AccountCode: "1101", DebitCents: 10000, CreditCents: 0},
				{AccountCode: "4101", DebitCents: 0, CreditCents: 10000},
			},
		})
		if err != nil || posted.Period != "2026-11" {
			t.Fatalf("expected post into reopened period to succeed, got (%+v, %v)", posted, err)
		}
	})

	t.Run("reverses posted entry immutably and rejects duplicate reversal or closed period reversal", func(t *testing.T) {
		repo := ledgermem.NewSeededRepository()
		svc := application.NewService(stubRustEngine{}, repo, repo, &seqIDGen{ids: []string{"je-rev-1", "je-rev-2"}}, fixedClock)

		rev, err := svc.ReverseJournalEntry(context.Background(), "je-seed-001", "Client canceled engagement")
		if err != nil {
			t.Fatalf("ReverseJournalEntry() unexpected error: %v", err)
		}
		if rev.ID != "je-rev-1" || rev.ReversalOfEntryID == nil || *rev.ReversalOfEntryID != "je-seed-001" {
			t.Fatalf("unexpected reversal link: %+v", rev)
		}
		if rev.Provenance.SourceType != domain.SourceReversal || rev.Provenance.SourceRef != "je-seed-001" {
			t.Fatalf("unexpected reversal provenance: %+v", rev.Provenance)
		}
		if rev.Lines[0].CreditCents != 1250000 || rev.Lines[1].DebitCents != 1250000 {
			t.Fatalf("expected reversal lines to swap debit/credit: %+v", rev.Lines)
		}

		orig, err := repo.GetByID(context.Background(), "je-seed-001")
		if err != nil {
			t.Fatalf("GetByID(orig) error = %v", err)
		}
		if orig.Status != domain.EntryStatusReversed || orig.ReversedByEntryID == nil || *orig.ReversedByEntryID != "je-rev-1" {
			t.Fatalf("expected original entry marked reversed, got %+v", orig)
		}

		if _, err := svc.ReverseJournalEntry(context.Background(), "je-seed-001", "Again"); !errors.Is(err, domain.ErrEntryAlreadyReversed) {
			t.Fatalf("second reverse error = %v, want ErrEntryAlreadyReversed", err)
		}

		if _, err := svc.ClosePeriod(context.Background(), "2026-12"); err != nil {
			t.Fatalf("ClosePeriod() error = %v", err)
		}
		if _, err := svc.ReverseJournalEntry(context.Background(), "je-seed-002", "In closed period"); !errors.Is(err, domain.ErrPeriodClosed) {
			t.Fatalf("reverse in closed period error = %v, want ErrPeriodClosed", err)
		}

		if _, err := svc.ReverseJournalEntry(context.Background(), "je-unknown", "Missing"); !errors.Is(err, domain.ErrEntryNotFound) {
			t.Fatalf("reverse missing entry error = %v, want ErrEntryNotFound", err)
		}
	})
}
