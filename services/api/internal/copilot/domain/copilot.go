package domain

import (
	"errors"
	"time"

	ledgerdomain "github.com/accountings-pro/api/internal/ledger/domain"
	tpldomain "github.com/accountings-pro/api/internal/templates/domain"
)

type Intent string

const (
	IntentDraftEntry         Intent = "draft_entry"
	IntentRecommendTemplates Intent = "recommend_templates"
	IntentAnalyzeLedger      Intent = "analyze_ledger"
	IntentGeneral            Intent = "general"
)

var ErrEmptyPrompt = errors.New("copilot prompt is required")

type AssistRequest struct {
	Prompt string `json:"prompt"`
}

type AssistResponse struct {
	ID                   string                     `json:"id"`
	Intent               Intent                     `json:"intent"`
	Summary              string                     `json:"summary"`
	Reasoning            []string                   `json:"reasoning"`
	Engine               string                     `json:"engine"`
	DraftEntry           *ledgerdomain.JournalEntry `json:"draftEntry,omitempty"`
	RecommendedTemplates []tpldomain.Template       `json:"recommendedTemplates,omitempty"`
	SuggestedFollowUps   []string                   `json:"suggestedFollowUps"`
	CreatedAt            time.Time                  `json:"createdAt"`
}
