package domain

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	LowConfidenceThreshold = 0.85
	HighValueThreshold     = int64(2500000) // $25,000.00 in cents
)

var (
	ErrExceptionNotFound   = errors.New("accounting exception not found")
	ErrAlreadyResolved     = errors.New("accounting exception has already been resolved")
	ErrInvalidAction       = errors.New("resolution action must be approve or dismiss")
	ErrInvalidStatusFilter = errors.New("invalid exception status filter")
)

type RuleCode string

const (
	RuleLowConfidence      RuleCode = "low_confidence"
	RuleHighValue          RuleCode = "high_value"
	RuleDuplicateSuspected RuleCode = "duplicate_suspected"
	RuleUnusualAccount     RuleCode = "unusual_account"
)

type Severity string

const (
	SeverityLow    Severity = "low"
	SeverityMedium Severity = "medium"
	SeverityHigh   Severity = "high"
)

type ExceptionStatus string

const (
	StatusOpen      ExceptionStatus = "open"
	StatusApproved  ExceptionStatus = "approved"
	StatusDismissed ExceptionStatus = "dismissed"
)

type ResolveAction string

const (
	ActionApprove ResolveAction = "approve"
	ActionDismiss ResolveAction = "dismiss"
)

type AccountingException struct {
	ID             string          `json:"id"`
	EntryID        string          `json:"entryId"`
	EntryReference string          `json:"entryReference"`
	RuleCode       RuleCode        `json:"ruleCode"`
	Severity       Severity        `json:"severity"`
	Confidence     float64         `json:"confidence"`
	AmountCents    int64           `json:"amountCents"`
	Currency       string          `json:"currency"`
	Title          string          `json:"title"`
	Reason         string          `json:"reason"`
	Status         ExceptionStatus `json:"status"`
	ResolutionNote string          `json:"resolutionNote"`
	CreatedAt      time.Time       `json:"createdAt"`
	ResolvedAt     *time.Time      `json:"resolvedAt"`
}

// EntrySnapshot is a bounded-context projection of a posted entry used for exception evaluation.
type EntrySnapshot struct {
	ID          string
	Reference   string
	Currency    string
	AmountCents int64
	Confidence  float64
	Status      string
}

// IsValidStatusFilter verifies supported query values for GET /api/v1/exceptions.
func IsValidStatusFilter(status string) bool {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "", "all", "open", "approved", "dismissed", "resolved":
		return true
	default:
		return false
	}
}

// EvaluateEntry checks a newly posted entry against Governed Autonomy rules.
func EvaluateEntry(
	entry EntrySnapshot,
	existing []EntrySnapshot,
	newID func() string,
	now time.Time,
) []AccountingException {
	exceptions := make([]AccountingException, 0, 3)
	ts := now.UTC()

	if entry.Confidence < LowConfidenceThreshold {
		sev := SeverityMedium
		if entry.Confidence < 0.65 {
			sev = SeverityHigh
		}
		exceptions = append(exceptions, AccountingException{
			ID:             newID(),
			EntryID:        entry.ID,
			EntryReference: entry.Reference,
			RuleCode:       RuleLowConfidence,
			Severity:       sev,
			Confidence:     entry.Confidence,
			AmountCents:    entry.AmountCents,
			Currency:       entry.Currency,
			Title:          "Low AI confidence score",
			Reason: fmt.Sprintf(
				"Entry %s was posted with %.0f%% confidence, below the %.0f%% autonomous approval threshold.",
				entry.Reference, entry.Confidence*100, LowConfidenceThreshold*100,
			),
			Status:    StatusOpen,
			CreatedAt: ts,
		})
	}

	if entry.AmountCents >= HighValueThreshold {
		sev := SeverityMedium
		if entry.AmountCents >= 5000000 {
			sev = SeverityHigh
		}
		exceptions = append(exceptions, AccountingException{
			ID:             newID(),
			EntryID:        entry.ID,
			EntryReference: entry.Reference,
			RuleCode:       RuleHighValue,
			Severity:       sev,
			Confidence:     entry.Confidence,
			AmountCents:    entry.AmountCents,
			Currency:       entry.Currency,
			Title:          "High-value posting threshold exceeded",
			Reason: fmt.Sprintf(
				"Entry %s totals %s %.2f, exceeding the $25,000.00 governed autonomy limit.",
				entry.Reference, entry.Currency, float64(entry.AmountCents)/100.0,
			),
			Status:    StatusOpen,
			CreatedAt: ts,
		})
	}

	normRef := strings.TrimSpace(entry.Reference)
	normCurr := strings.ToUpper(strings.TrimSpace(entry.Currency))
	for _, prev := range existing {
		if prev.ID == entry.ID || strings.EqualFold(prev.Status, "reversed") {
			continue
		}
		sameRef := normRef != "" && strings.EqualFold(strings.TrimSpace(prev.Reference), normRef)
		sameAmtCurr := prev.AmountCents == entry.AmountCents && strings.EqualFold(strings.TrimSpace(prev.Currency), normCurr)
		if sameRef || sameAmtCurr {
			sev := SeverityMedium
			reason := fmt.Sprintf(
				"Entry %s shares identical amount and currency (%s %.2f) with previously posted entry %s.",
				entry.Reference, normCurr, float64(entry.AmountCents)/100.0, prev.Reference,
			)
			if sameRef {
				sev = SeverityHigh
				reason = fmt.Sprintf(
					"Entry reference %s matches previously posted entry %s (%s %.2f).",
					entry.Reference, prev.Reference, normCurr, float64(entry.AmountCents)/100.0,
				)
			}
			exceptions = append(exceptions, AccountingException{
				ID:             newID(),
				EntryID:        entry.ID,
				EntryReference: entry.Reference,
				RuleCode:       RuleDuplicateSuspected,
				Severity:       sev,
				Confidence:     entry.Confidence,
				AmountCents:    entry.AmountCents,
				Currency:       entry.Currency,
				Title:          "Potential duplicate journal entry",
				Reason:         reason,
				Status:         StatusOpen,
				CreatedAt:      ts,
			})
			break
		}
	}

	return exceptions
}
