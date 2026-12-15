package domain

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	ErrEntryNotFound = errors.New("journal entry not found")
	ErrInvalidEntry  = errors.New("journal entry validation failed")
)

// ValidationError wraps domain validation errors returned when posting an invalid or unbalanced entry.
type ValidationError struct {
	Errors []string
}

func (e ValidationError) Error() string {
	if len(e.Errors) == 0 {
		return ErrInvalidEntry.Error()
	}
	return strings.Join(e.Errors, "; ")
}

func (e ValidationError) Unwrap() error {
	return ErrInvalidEntry
}

// LedgerLine uses integer minor units (cents) to avoid floating-point drift.
type LedgerLine struct {
	AccountCode string `json:"accountCode"`
	Description string `json:"description"`
	DebitCents  int64  `json:"debitCents"`
	CreditCents int64  `json:"creditCents"`
}

type JournalEntry struct {
	Reference string       `json:"reference"`
	Currency  string       `json:"currency"`
	Lines     []LedgerLine `json:"lines"`
}

type ValidationResult struct {
	Balanced         bool     `json:"balanced"`
	TotalDebitCents  int64    `json:"totalDebitCents"`
	TotalCreditCents int64    `json:"totalCreditCents"`
	DifferenceCents  int64    `json:"differenceCents"`
	Engine           string   `json:"engine"`
	Errors           []string `json:"errors"`
}

type PostedEntry struct {
	ID               string       `json:"id"`
	Reference        string       `json:"reference"`
	Currency         string       `json:"currency"`
	Lines            []LedgerLine `json:"lines"`
	TotalDebitCents  int64        `json:"totalDebitCents"`
	TotalCreditCents int64        `json:"totalCreditCents"`
	Engine           string       `json:"engine"`
	PostedAt         time.Time    `json:"postedAt"`
}

type TrialBalanceRow struct {
	AccountCode     string `json:"accountCode"`
	AccountName     string `json:"accountName"`
	DebitCents      int64  `json:"debitCents"`
	CreditCents     int64  `json:"creditCents"`
	NetBalanceCents int64  `json:"netBalanceCents"`
}

type LedgerSummary struct {
	EntryCount         int               `json:"entryCount"`
	BalancedCount      int               `json:"balancedCount"`
	TotalDebitCents    int64             `json:"totalDebitCents"`
	TotalCreditCents   int64             `json:"totalCreditCents"`
	ActiveAccountCount int               `json:"activeAccountCount"`
	Engine             string            `json:"engine"`
	Accounts           []TrialBalanceRow `json:"accounts"`
}

var chartOfAccounts = map[string]string{
	"1101": "Cash & Equivalents",
	"1201": "Accounts Receivable",
	"1501": "Software & Equipment",
	"2101": "Accounts Payable",
	"2201": "Payroll Liabilities",
	"2301": "Tax Payable",
	"3101": "Owner Equity",
	"4101": "Consulting Revenue",
	"4102": "SaaS Subscription Revenue",
	"5101": "Payroll Expense",
	"5201": "Cloud Infrastructure",
	"5301": "Operating Expenses",
}

// AccountName resolves a human-readable account label from the standard chart of accounts.
func AccountName(code string) string {
	trimmed := strings.TrimSpace(code)
	if name, ok := chartOfAccounts[trimmed]; ok {
		return name
	}
	return fmt.Sprintf("Account %s", trimmed)
}

// ValidateDoubleEntry enforces core double-entry accounting invariants.
func ValidateDoubleEntry(entry JournalEntry, engineName string) ValidationResult {
	errs := make([]string, 0)

	if strings.TrimSpace(entry.Reference) == "" {
		errs = append(errs, "journal reference is required")
	}
	if len(strings.TrimSpace(entry.Currency)) != 3 {
		errs = append(errs, "currency must be a 3-letter ISO code")
	}
	if len(entry.Lines) < 2 {
		errs = append(errs, "a double-entry journal requires at least 2 lines")
	}

	var totalDebit int64
	var totalCredit int64

	for idx, line := range entry.Lines {
		lineNum := idx + 1
		if strings.TrimSpace(line.AccountCode) == "" {
			errs = append(errs, fmt.Sprintf("line %d: accountCode is required", lineNum))
		}
		if line.DebitCents < 0 || line.CreditCents < 0 {
			errs = append(errs, fmt.Sprintf("line %d: debit and credit amounts must be non-negative", lineNum))
		}
		if line.DebitCents > 0 && line.CreditCents > 0 {
			errs = append(errs, fmt.Sprintf("line %d: a line cannot have both debit and credit", lineNum))
		}
		if line.DebitCents == 0 && line.CreditCents == 0 {
			errs = append(errs, fmt.Sprintf("line %d: either debit or credit must be greater than zero", lineNum))
		}
		totalDebit += line.DebitCents
		totalCredit += line.CreditCents
	}

	diff := totalDebit - totalCredit
	if diff != 0 {
		errs = append(errs, fmt.Sprintf("entry is out of balance by %d cents", diff))
	}
	if totalDebit == 0 && totalCredit == 0 && len(entry.Lines) >= 2 {
		errs = append(errs, "total journal amount must be greater than zero")
	}

	return ValidationResult{
		Balanced:         len(errs) == 0 && diff == 0,
		TotalDebitCents:  totalDebit,
		TotalCreditCents: totalCredit,
		DifferenceCents:  diff,
		Engine:           engineName,
		Errors:           errs,
	}
}
