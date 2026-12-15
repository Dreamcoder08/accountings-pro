package domain_test

import (
	"testing"

	"github.com/accountings-pro/api/internal/ledger/domain"
)

func TestValidateDoubleEntry(t *testing.T) {
	tests := []struct {
		name         string
		entry        domain.JournalEntry
		wantBalanced bool
		wantDiff     int64
		wantErrCount int
	}{
		{
			name: "balanced journal entry passes",
			entry: domain.JournalEntry{
				Reference: "JE-2026-001",
				Currency:  "USD",
				Lines: []domain.LedgerLine{
					{AccountCode: "1101", Description: "Cash", DebitCents: 150000, CreditCents: 0},
					{AccountCode: "4101", Description: "Consulting Revenue", DebitCents: 0, CreditCents: 150000},
				},
			},
			wantBalanced: true,
			wantDiff:     0,
			wantErrCount: 0,
		},
		{
			name: "unbalanced journal entry reports exact cent difference",
			entry: domain.JournalEntry{
				Reference: "JE-2026-002",
				Currency:  "USD",
				Lines: []domain.LedgerLine{
					{AccountCode: "1101", DebitCents: 150050, CreditCents: 0},
					{AccountCode: "4101", DebitCents: 0, CreditCents: 150000},
				},
			},
			wantBalanced: false,
			wantDiff:     50,
			wantErrCount: 1,
		},
		{
			name: "rejects line with both debit and credit",
			entry: domain.JournalEntry{
				Reference: "JE-2026-003",
				Currency:  "PEN",
				Lines: []domain.LedgerLine{
					{AccountCode: "1101", DebitCents: 1000, CreditCents: 1000},
					{AccountCode: "4101", DebitCents: 0, CreditCents: 0},
				},
			},
			wantBalanced: false,
			wantDiff:     0,
			wantErrCount: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := domain.ValidateDoubleEntry(tt.entry, "go-native-v1")
			if got.Balanced != tt.wantBalanced {
				t.Errorf("Balanced = %v, want %v (errors: %v)", got.Balanced, tt.wantBalanced, got.Errors)
			}
			if got.DifferenceCents != tt.wantDiff {
				t.Errorf("DifferenceCents = %d, want %d", got.DifferenceCents, tt.wantDiff)
			}
			if len(got.Errors) != tt.wantErrCount {
				t.Errorf("len(Errors) = %d (%v), want %d", len(got.Errors), got.Errors, tt.wantErrCount)
			}
		})
	}
}

func TestAccountName(t *testing.T) {
	tests := []struct {
		name string
		code string
		want string
	}{
		{name: "known cash account", code: "1101", want: "Cash & Equivalents"},
		{name: "known payroll expense with whitespace", code: " 5101 ", want: "Payroll Expense"},
		{name: "unknown account falls back to Account code", code: "9999", want: "Account 9999"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := domain.AccountName(tt.code); got != tt.want {
				t.Errorf("AccountName(%q) = %q, want %q", tt.code, got, tt.want)
			}
		})
	}
}
