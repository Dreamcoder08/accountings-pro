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
	IntentIngestDocument     Intent = "ingest_document"
	IntentGeneral            Intent = "general"
)

var (
	ErrEmptyPrompt   = errors.New("copilot prompt is required")
	ErrEmptyDocument = errors.New("document fileName and content are required")
)

type AssistRequest struct {
	Prompt string `json:"prompt"`
}

type IngestRequest struct {
	FileName string `json:"fileName"`
	MimeType string `json:"mimeType,omitempty"`
	Content  string `json:"content"`
	Notes    string `json:"notes,omitempty"`
}

type AssistResponse struct {
	ID                   string                       `json:"id"`
	Intent               Intent                       `json:"intent"`
	Summary              string                       `json:"summary"`
	Reasoning            []string                     `json:"reasoning"`
	Engine               string                       `json:"engine"`
	Confidence           float64                      `json:"confidence"`
	Provenance           ledgerdomain.EntryProvenance `json:"provenance"`
	DraftEntry           *ledgerdomain.JournalEntry   `json:"draftEntry,omitempty"`
	RecommendedTemplates []tpldomain.Template         `json:"recommendedTemplates,omitempty"`
	SuggestedFollowUps   []string                     `json:"suggestedFollowUps"`
	CreatedAt            time.Time                    `json:"createdAt"`
}

func IsValidIntent(intent Intent) bool {
	switch intent {
	case IntentDraftEntry, IntentRecommendTemplates, IntentAnalyzeLedger, IntentIngestDocument, IntentGeneral:
		return true
	default:
		return false
	}
}
