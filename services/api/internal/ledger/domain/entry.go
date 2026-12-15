package domain

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
)

const DefaultPeriod = "2026-12"

var (
	ErrEntryNotFound        = errors.New("journal entry not found")
	ErrInvalidEntry         = errors.New("journal entry validation failed")
	ErrEntryAlreadyReversed = errors.New("journal entry has already been reversed")
	ErrPeriodClosed         = errors.New("accounting period is closed")
	ErrInvalidPeriod        = errors.New("invalid accounting period format, expected YYYY-MM")
	ErrPeriodNotFound       = errors.New("accounting period not found")
)

var periodPattern = regexp.MustCompile(`^[0-9]{4}-(0[1-9]|1[0-2])$`)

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

type EntryStatus string

const (
	EntryStatusPosted   EntryStatus = "posted"
	EntryStatusReversed EntryStatus = "reversed"
)

type SourceType string

const (
	SourceManual   SourceType = "manual"
	SourceCopilot  SourceType = "copilot"
	SourceDocument SourceType = "document"
	SourceReversal SourceType = "reversal"
)

type PeriodStatus string

const (
	PeriodOpen   PeriodStatus = "open"
	PeriodClosed PeriodStatus = "closed"
)

type AccountType string

const (
	AccountAsset     AccountType = "asset"
	AccountLiability AccountType = "liability"
	AccountEquity    AccountType = "equity"
	AccountRevenue   AccountType = "revenue"
	AccountExpense   AccountType = "expense"
)

type Account struct {
	Code string      `json:"code"`
	Name string      `json:"name"`
	Type AccountType `json:"type"`
}

type AccountingPeriod struct {
	Period    string       `json:"period"`
	Status    PeriodStatus `json:"status"`
	ClosedAt  *time.Time   `json:"closedAt"`
	UpdatedAt time.Time    `json:"updatedAt"`
}

type EntryProvenance struct {
	SourceType SourceType `json:"sourceType"`
	SourceRef  string     `json:"sourceRef,omitempty"`
	Confidence float64    `json:"confidence"`
	Reasoning  string     `json:"reasoning,omitempty"`
}

// LedgerLine uses integer minor units (cents) to avoid floating-point drift.
type LedgerLine struct {
	AccountCode string `json:"accountCode"`
	Description string `json:"description"`
	DebitCents  int64  `json:"debitCents"`
	CreditCents int64  `json:"creditCents"`
}

type JournalEntry struct {
	Reference  string           `json:"reference"`
	Currency   string           `json:"currency"`
	Period     string           `json:"period,omitempty"`
	Lines      []LedgerLine     `json:"lines"`
	Provenance *EntryProvenance `json:"provenance,omitempty"`
}

type ValidationResult struct {
	Balanced         bool     `json:"balanced"`
	Valid            bool     `json:"valid"`
	TotalDebitCents  int64    `json:"totalDebitCents"`
	TotalCreditCents int64    `json:"totalCreditCents"`
	DifferenceCents  int64    `json:"differenceCents"`
	Engine           string   `json:"engine"`
	Errors           []string `json:"errors"`
}

type PostedEntry struct {
	ID                string          `json:"id"`
	Reference         string          `json:"reference"`
	Currency          string          `json:"currency"`
	Period            string          `json:"period"`
	Status            EntryStatus     `json:"status"`
	ReversalOfEntryID *string         `json:"reversalOfEntryId"`
	ReversedByEntryID *string         `json:"reversedByEntryId"`
	Lines             []LedgerLine    `json:"lines"`
	TotalDebitCents   int64           `json:"totalDebitCents"`
	TotalCreditCents  int64           `json:"totalCreditCents"`
	Engine            string          `json:"engine"`
	Provenance        EntryProvenance `json:"provenance"`
	PostedAt          time.Time       `json:"postedAt"`
}

type TrialBalanceRow struct {
	AccountCode      string `json:"accountCode"`
	AccountName      string `json:"accountName"`
	DebitCents       int64  `json:"debitCents"`
	CreditCents      int64  `json:"creditCents"`
	TotalDebitCents  int64  `json:"totalDebitCents"`
	TotalCreditCents int64  `json:"totalCreditCents"`
	NetBalanceCents  int64  `json:"netBalanceCents"`
	EntryCount       int    `json:"entryCount"`
}

type LedgerSummary struct {
	EntryCount         int               `json:"entryCount"`
	BalancedCount      int               `json:"balancedCount"`
	Balanced           bool              `json:"balanced"`
	TotalDebitCents    int64             `json:"totalDebitCents"`
	TotalCreditCents   int64             `json:"totalCreditCents"`
	ActiveAccountCount int               `json:"activeAccountCount"`
	Engine             string            `json:"engine"`
	Accounts           []TrialBalanceRow `json:"accounts"`
}

var canonicalAccounts = []Account{
	{Code: "1101", Name: "Cash & Equivalents", Type: AccountAsset},
	{Code: "1201", Name: "Accounts Receivable", Type: AccountAsset},
	{Code: "1501", Name: "Software & Equipment", Type: AccountAsset},
	{Code: "2101", Name: "Accounts Payable", Type: AccountLiability},
	{Code: "2201", Name: "Payroll Liabilities", Type: AccountLiability},
	{Code: "2301", Name: "Tax Payable", Type: AccountLiability},
	{Code: "3101", Name: "Owner Equity", Type: AccountEquity},
	{Code: "4101", Name: "Consulting Revenue", Type: AccountRevenue},
	{Code: "4102", Name: "SaaS Subscription Revenue", Type: AccountRevenue},
	{Code: "5101", Name: "Payroll Expense", Type: AccountExpense},
	{Code: "5201", Name: "Cloud Infrastructure", Type: AccountExpense},
	{Code: "5301", Name: "Operating Expenses", Type: AccountExpense},
}

// CanonicalAccounts returns a copy of the canonical Chart of Accounts ordered by code.
func CanonicalAccounts() []Account {
	return slices.Clone(canonicalAccounts)
}

// AccountName resolves a human-readable account label from the standard chart of accounts.
func AccountName(code string) string {
	trimmed := strings.TrimSpace(code)
	for _, acct := range canonicalAccounts {
		if acct.Code == trimmed {
			return acct.Name
		}
	}
	return fmt.Sprintf("Account %s", trimmed)
}

// IsValidPeriod verifies YYYY-MM format with a valid calendar month (01..12).
func IsValidPeriod(period string) bool {
	return periodPattern.MatchString(strings.TrimSpace(period))
}

// IsValidSourceType checks whether the provenance source type is supported.
func IsValidSourceType(s SourceType) bool {
	switch s {
	case SourceManual, SourceCopilot, SourceDocument, SourceReversal:
		return true
	default:
		return false
	}
}

// BuildReversalLines swaps debit and credit amounts for each line of a posted entry.
func BuildReversalLines(lines []LedgerLine) []LedgerLine {
	reversed := make([]LedgerLine, len(lines))
	for i, l := range lines {
		desc := strings.TrimSpace(l.Description)
		if desc == "" {
			desc = "Reversal entry line"
		} else if !strings.HasPrefix(desc, "Reversal: ") {
			desc = "Reversal: " + desc
		}
		reversed[i] = LedgerLine{
			AccountCode: l.AccountCode,
			Description: desc,
			DebitCents:  l.CreditCents,
			CreditCents: l.DebitCents,
		}
	}
	return reversed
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
	if period := strings.TrimSpace(entry.Period); period != "" && !IsValidPeriod(period) {
		errs = append(errs, "period must match YYYY-MM format")
	}
	if entry.Provenance != nil {
		if entry.Provenance.SourceType != "" && !IsValidSourceType(entry.Provenance.SourceType) {
			errs = append(errs, "provenance sourceType must be manual, copilot, document, or reversal")
		}
		if entry.Provenance.Confidence < 0 || entry.Provenance.Confidence > 1 {
			errs = append(errs, "provenance confidence must be between 0 and 1")
		}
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

	isValid := len(errs) == 0 && diff == 0
	return ValidationResult{
		Balanced:         isValid,
		Valid:            isValid,
		TotalDebitCents:  totalDebit,
		TotalCreditCents: totalCredit,
		DifferenceCents:  diff,
		Engine:           engineName,
		Errors:           errs,
	}
}
