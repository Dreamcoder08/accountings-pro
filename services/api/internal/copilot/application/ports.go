package application

import (
	"context"

	"github.com/accountings-pro/api/internal/copilot/domain"
	ledgerdomain "github.com/accountings-pro/api/internal/ledger/domain"
)

// CopilotPort abstracts the accounting intelligence engine.
// Phase 1 uses a deterministic rule engine; Phase 2 plugs in HybridEngine (LLM + ruleengine fallback).
type CopilotPort interface {
	Assist(ctx context.Context, prompt string) (domain.AssistResponse, error)
	IngestDocument(ctx context.Context, req domain.IngestRequest) (domain.AssistResponse, error)
}

// LedgerValidatorPort abstracts double-entry verification for any LLM or document-extracted draft.
type LedgerValidatorPort interface {
	ValidateJournalEntry(ctx context.Context, entry ledgerdomain.JournalEntry) (ledgerdomain.ValidationResult, error)
}
