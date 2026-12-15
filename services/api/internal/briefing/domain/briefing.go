package domain

import (
	"fmt"
	"time"
)

type ActionSeverity string

const (
	SeverityInfo     ActionSeverity = "info"
	SeverityWarning  ActionSeverity = "warning"
	SeverityCritical ActionSeverity = "critical"
)

type BriefingAction struct {
	ID          string         `json:"id"`
	Title       string         `json:"title"`
	Description string         `json:"description"`
	Severity    ActionSeverity `json:"severity"`
	TargetRoute string         `json:"targetRoute"`
	CTALabel    string         `json:"ctaLabel"`
}

type ExecutiveBriefing struct {
	ActivePeriod         string           `json:"activePeriod"`
	PeriodStatus         string           `json:"periodStatus"`
	CloseReadinessScore  int              `json:"closeReadinessScore"`
	OpenExceptionsCount  int              `json:"openExceptionsCount"`
	PostedEntriesCount   int              `json:"postedEntriesCount"`
	ReversedEntriesCount int              `json:"reversedEntriesCount"`
	TotalVolumeCents     int64            `json:"totalVolumeCents"`
	CashBalanceCents     int64            `json:"cashBalanceCents"`
	Balanced             bool             `json:"balanced"`
	Summary              string           `json:"summary"`
	Actions              []BriefingAction `json:"actions"`
	GeneratedAt          time.Time        `json:"generatedAt"`
}

type BriefingInput struct {
	ActivePeriod         string
	PeriodStatus         string
	PostedEntriesCount   int
	ReversedEntriesCount int
	TotalVolumeCents     int64
	CashBalanceCents     int64
	Balanced             bool
	OpenExceptionsCount  int
	Now                  time.Time
}

// ComputeBriefing synthesizes close readiness score, live KPIs, and prioritized actions.
func ComputeBriefing(in BriefingInput) ExecutiveBriefing {
	period := in.ActivePeriod
	if period == "" {
		period = "2026-12"
	}
	periodStatus := in.PeriodStatus
	if periodStatus == "" {
		periodStatus = "open"
	}

	score := 100
	if !in.Balanced {
		score -= 40
	}
	if in.OpenExceptionsCount > 0 {
		penalty := in.OpenExceptionsCount * 15
		if penalty > 50 {
			penalty = 50
		}
		score -= penalty
	}
	if periodStatus == "open" && in.PostedEntriesCount == 0 {
		score -= 20
	}
	if score < 0 {
		score = 0
	}

	actions := make([]BriefingAction, 0, 4)
	if in.OpenExceptionsCount > 0 {
		sev := SeverityWarning
		if in.OpenExceptionsCount >= 3 {
			sev = SeverityCritical
		}
		actions = append(actions, BriefingAction{
			ID:          "act-exceptions",
			Title:       fmt.Sprintf("Review %d open governed autonomy exception(s)", in.OpenExceptionsCount),
			Description: "Low-confidence, high-value, or suspected duplicate postings require human sign-off before period close.",
			Severity:    sev,
			TargetRoute: "/exceptions",
			CTALabel:    "Open Exception Queue",
		})
	}
	if !in.Balanced {
		actions = append(actions, BriefingAction{
			ID:          "act-trial-balance",
			Title:       "Resolve out-of-balance trial balance",
			Description: "Total debits and credits do not reconcile. Inspect account postings before closing the period.",
			Severity:    SeverityCritical,
			TargetRoute: "/trial-balance",
			CTALabel:    "Inspect Trial Balance",
		})
	} else {
		actions = append(actions, BriefingAction{
			ID:          "act-trial-balance",
			Title:       "Verify trial balance net positions",
			Description: "Double-entry ledger is balanced; review account net balances prior to close sign-off.",
			Severity:    SeverityInfo,
			TargetRoute: "/trial-balance",
			CTALabel:    "View Trial Balance",
		})
	}

	if periodStatus == "open" {
		actions = append(actions, BriefingAction{
			ID:          "act-period-close",
			Title:       fmt.Sprintf("Prepare period %s for immutable close", period),
			Description: "Lock the open accounting period once all entries and exceptions are reconciled.",
			Severity:    SeverityInfo,
			TargetRoute: "/ledger",
			CTALabel:    "Manage Ledger & Periods",
		})
	}

	actions = append(actions, BriefingAction{
		ID:          "act-copilot-ingest",
		Title:       "Ingest pending invoices or receipts with Copilot",
		Description: "Drop CSV, JSON, XML, or receipt text files to generate double-entry validated drafts.",
		Severity:    SeverityInfo,
		TargetRoute: "/copilot",
		CTALabel:    "Launch Copilot",
	})

	summary := fmt.Sprintf(
		"Period %s is %s with %d%% close readiness, %d open exception(s), and %d posted entries.",
		period, periodStatus, score, in.OpenExceptionsCount, in.PostedEntriesCount,
	)

	return ExecutiveBriefing{
		ActivePeriod:         period,
		PeriodStatus:         periodStatus,
		CloseReadinessScore:  score,
		OpenExceptionsCount:  in.OpenExceptionsCount,
		PostedEntriesCount:   in.PostedEntriesCount,
		ReversedEntriesCount: in.ReversedEntriesCount,
		TotalVolumeCents:     in.TotalVolumeCents,
		CashBalanceCents:     in.CashBalanceCents,
		Balanced:             in.Balanced,
		Summary:              summary,
		Actions:              actions,
		GeneratedAt:          in.Now.UTC(),
	}
}
