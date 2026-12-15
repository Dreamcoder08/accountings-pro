package domain_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/accountings-pro/api/internal/exceptions/domain"
)

func TestEvaluateEntry(t *testing.T) {
	now := time.Date(2026, time.December, 12, 10, 0, 0, 0, time.UTC)
	existing := []domain.EntrySnapshot{
		{
			ID:          "je-existing-1",
			Reference:   "JE-2026-001",
			Currency:    "USD",
			AmountCents: 1250000,
			Confidence:  1.0,
			Status:      "posted",
		},
		{
			ID:          "je-reversed-1",
			Reference:   "JE-2026-REV",
			Currency:    "USD",
			AmountCents: 333000,
			Confidence:  1.0,
			Status:      "reversed",
		},
	}

	tests := []struct {
		name      string
		entry     domain.EntrySnapshot
		wantRules []domain.RuleCode
	}{
		{
			name: "clean ordinary entry produces no exceptions",
			entry: domain.EntrySnapshot{
				ID:          "je-new-1",
				Reference:   "JE-2026-900",
				Currency:    "USD",
				AmountCents: 50000,
				Confidence:  0.95,
				Status:      "posted",
			},
			wantRules: nil,
		},
		{
			name: "low confidence below 0.85 triggers low_confidence",
			entry: domain.EntrySnapshot{
				ID:          "je-new-2",
				Reference:   "JE-2026-901",
				Currency:    "USD",
				AmountCents: 45000,
				Confidence:  0.72,
				Status:      "posted",
			},
			wantRules: []domain.RuleCode{domain.RuleLowConfidence},
		},
		{
			name: "high value >= $25,000 triggers high_value",
			entry: domain.EntrySnapshot{
				ID:          "je-new-3",
				Reference:   "JE-2026-902",
				Currency:    "USD",
				AmountCents: 2500000,
				Confidence:  0.96,
				Status:      "posted",
			},
			wantRules: []domain.RuleCode{domain.RuleHighValue},
		},
		{
			name: "matching reference triggers duplicate_suspected",
			entry: domain.EntrySnapshot{
				ID:          "je-new-4",
				Reference:   "je-2026-001",
				Currency:    "EUR",
				AmountCents: 10000,
				Confidence:  0.95,
				Status:      "posted",
			},
			wantRules: []domain.RuleCode{domain.RuleDuplicateSuspected},
		},
		{
			name: "matching amount and currency triggers duplicate_suspected",
			entry: domain.EntrySnapshot{
				ID:          "je-new-5",
				Reference:   "JE-2026-DIFFERENT",
				Currency:    "usd",
				AmountCents: 1250000,
				Confidence:  0.95,
				Status:      "posted",
			},
			wantRules: []domain.RuleCode{domain.RuleDuplicateSuspected},
		},
		{
			name: "does not flag duplicate against reversed entry",
			entry: domain.EntrySnapshot{
				ID:          "je-new-6",
				Reference:   "JE-2026-REV",
				Currency:    "USD",
				AmountCents: 333000,
				Confidence:  0.95,
				Status:      "posted",
			},
			wantRules: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			seq := 0
			idGen := func() string {
				seq++
				return fmt.Sprintf("exc-%d", seq)
			}
			got := domain.EvaluateEntry(tt.entry, existing, idGen, now)
			if len(got) != len(tt.wantRules) {
				t.Fatalf("len(exceptions) = %d (%+v), want %d (%v)", len(got), got, len(tt.wantRules), tt.wantRules)
			}
			for i, wantRule := range tt.wantRules {
				if got[i].RuleCode != wantRule {
					t.Errorf("exception[%d].RuleCode = %q, want %q", i, got[i].RuleCode, wantRule)
				}
				if got[i].Status != domain.StatusOpen {
					t.Errorf("exception[%d].Status = %q, want open", i, got[i].Status)
				}
			}
		})
	}
}
