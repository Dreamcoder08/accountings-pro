package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/accountings-pro/api/internal/copilot/adapters/ruleengine"
	copilotapp "github.com/accountings-pro/api/internal/copilot/application"
	"github.com/accountings-pro/api/internal/copilot/domain"
	ledgerdomain "github.com/accountings-pro/api/internal/ledger/domain"
)

const (
	defaultEndpoint = "https://api.openai.com/v1/chat/completions"
	defaultModel    = "gpt-4o-mini"
	defaultTimeout  = 12 * time.Second
)

type IDGenerator interface {
	NewID() string
}

type Config struct {
	APIKey     string
	Endpoint   string
	Model      string
	Timeout    time.Duration
	HTTPClient *http.Client
}

// ConfigFromEnv builds HybridEngine configuration from standard environment variables.
func ConfigFromEnv() Config {
	apiKey := strings.TrimSpace(os.Getenv("COPILOT_LLM_API_KEY"))
	if apiKey == "" {
		apiKey = strings.TrimSpace(os.Getenv("OPENAI_API_KEY"))
	}
	endpoint := strings.TrimSpace(os.Getenv("COPILOT_LLM_URL"))
	if endpoint == "" {
		endpoint = defaultEndpoint
	}
	model := strings.TrimSpace(os.Getenv("COPILOT_LLM_MODEL"))
	if model == "" {
		model = defaultModel
	}
	return Config{
		APIKey:   apiKey,
		Endpoint: endpoint,
		Model:    model,
		Timeout:  defaultTimeout,
	}
}

// HybridEngine wraps a deterministic ruleengine fallback with an OpenAI-compatible LLM
// and enforces double-entry validation via LedgerValidatorPort on every drafted entry.
type HybridEngine struct {
	fallback  copilotapp.CopilotPort
	validator copilotapp.LedgerValidatorPort
	ids       IDGenerator
	clock     func() time.Time
	cfg       Config
	client    *http.Client
}

func NewHybridEngine(
	fallback copilotapp.CopilotPort,
	validator copilotapp.LedgerValidatorPort,
	ids IDGenerator,
	clock func() time.Time,
	cfg Config,
) *HybridEngine {
	if clock == nil {
		clock = time.Now
	}
	if strings.TrimSpace(cfg.Endpoint) == "" {
		cfg.Endpoint = defaultEndpoint
	}
	if strings.TrimSpace(cfg.Model) == "" {
		cfg.Model = defaultModel
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = defaultTimeout
	}
	client := cfg.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: cfg.Timeout}
	}
	return &HybridEngine{
		fallback:  fallback,
		validator: validator,
		ids:       ids,
		clock:     clock,
		cfg:       cfg,
		client:    client,
	}
}

// EngineLabel returns the active engine identifier reported in /health and Copilot responses.
func (h *HybridEngine) EngineLabel() string {
	if strings.TrimSpace(h.cfg.APIKey) != "" {
		return "hybrid-llm:" + h.cfg.Model
	}
	return ruleengine.EngineName
}

func (h *HybridEngine) Assist(ctx context.Context, prompt string) (domain.AssistResponse, error) {
	if strings.TrimSpace(h.cfg.APIKey) == "" {
		return h.fallback.Assist(ctx, prompt)
	}

	systemPrompt := `You are Accountings Pro Copilot. Return ONLY a JSON object with keys:
- "intent": one of "draft_entry", "recommend_templates", "analyze_ledger", "general"
- "summary": concise string
- "reasoning": array of concise strings
- "confidence": number between 0 and 1
- "draftEntry": optional object {"reference": string, "currency": "USD", "period": "2026-12", "lines": [{"accountCode": "1101..5301", "description": string, "debitCents": integer, "creditCents": integer}]}
- "suggestedFollowUps": array of strings
Ensure any draftEntry balances exact integer cents (sum debitCents == sum creditCents > 0).`

	payload, err := h.callLLM(ctx, systemPrompt, prompt)
	if err != nil {
		return h.fallback.Assist(ctx, prompt)
	}

	if !domain.IsValidIntent(payload.Intent) || strings.TrimSpace(payload.Summary) == "" {
		return h.fallback.Assist(ctx, prompt)
	}
	// If LLM suggests templates or ledger analysis, prefer live repository-backed fallback.
	if payload.Intent == domain.IntentRecommendTemplates || payload.Intent == domain.IntentAnalyzeLedger {
		return h.fallback.Assist(ctx, prompt)
	}

	conf := normalizeConfidence(payload.Confidence)
	prov := ledgerdomain.EntryProvenance{
		SourceType: ledgerdomain.SourceCopilot,
		SourceRef:  h.cfg.Model,
		Confidence: conf,
		Reasoning:  strings.TrimSpace(payload.Summary),
	}

	if payload.DraftEntry != nil {
		normalizeDraft(payload.DraftEntry, prov)
		if err := h.validateDraft(ctx, *payload.DraftEntry); err != nil {
			return h.fallback.Assist(ctx, prompt)
		}
	}

	return h.buildResponse(payload, conf, prov), nil
}

func (h *HybridEngine) IngestDocument(ctx context.Context, req domain.IngestRequest) (domain.AssistResponse, error) {
	if strings.TrimSpace(h.cfg.APIKey) == "" {
		return h.fallback.IngestDocument(ctx, req)
	}

	systemPrompt := `You are Accountings Pro Document Ingestion Engine. Extract accounting data from the document and return ONLY a JSON object:
- "intent": "ingest_document"
- "summary": concise string
- "reasoning": array of strings explaining extracted fields and account mapping
- "confidence": number between 0 and 1
- "draftEntry": REQUIRED balanced object {"reference": string, "currency": "USD", "period": "2026-12", "lines": [{"accountCode": "1101..5301", "description": string, "debitCents": integer, "creditCents": integer}]}
- "suggestedFollowUps": array of strings`

	userPrompt := fmt.Sprintf("FileName: %s\nMimeType: %s\nNotes: %s\n\nContent:\n%s", req.FileName, req.MimeType, req.Notes, req.Content)
	payload, err := h.callLLM(ctx, systemPrompt, userPrompt)
	if err != nil || payload.DraftEntry == nil || strings.TrimSpace(payload.Summary) == "" {
		return h.fallback.IngestDocument(ctx, req)
	}

	conf := normalizeConfidence(payload.Confidence)
	prov := ledgerdomain.EntryProvenance{
		SourceType: ledgerdomain.SourceDocument,
		SourceRef:  req.FileName,
		Confidence: conf,
		Reasoning:  strings.TrimSpace(payload.Summary),
	}

	payload.Intent = domain.IntentIngestDocument
	normalizeDraft(payload.DraftEntry, prov)
	if err := h.validateDraft(ctx, *payload.DraftEntry); err != nil {
		return h.fallback.IngestDocument(ctx, req)
	}

	return h.buildResponse(payload, conf, prov), nil
}

type chatCompletionRequest struct {
	Model          string          `json:"model"`
	Messages       []chatMessage   `json:"messages"`
	Temperature    float64         `json:"temperature"`
	ResponseFormat *responseFormat `json:"response_format,omitempty"`
}

type responseFormat struct {
	Type string `json:"type"`
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatCompletionResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

type llmPayload struct {
	Intent             domain.Intent              `json:"intent"`
	Summary            string                     `json:"summary"`
	Reasoning          []string                   `json:"reasoning"`
	Confidence         float64                    `json:"confidence"`
	DraftEntry         *ledgerdomain.JournalEntry `json:"draftEntry,omitempty"`
	SuggestedFollowUps []string                   `json:"suggestedFollowUps"`
}

func (h *HybridEngine) callLLM(ctx context.Context, systemPrompt, userPrompt string) (llmPayload, error) {
	reqBody := chatCompletionRequest{
		Model: h.cfg.Model,
		Messages: []chatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPrompt},
		},
		Temperature:    0.1,
		ResponseFormat: &responseFormat{Type: "json_object"},
	}
	encoded, err := json.Marshal(reqBody)
	if err != nil {
		return llmPayload{}, err
	}

	reqCtx, cancel := context.WithTimeout(ctx, h.cfg.Timeout)
	defer cancel()

	httpReq, err := http.NewRequestWithContext(reqCtx, http.MethodPost, h.cfg.Endpoint, bytes.NewReader(encoded))
	if err != nil {
		return llmPayload{}, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+h.cfg.APIKey)

	resp, err := h.client.Do(httpReq)
	if err != nil {
		return llmPayload{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return llmPayload{}, fmt.Errorf("llm endpoint returned status %d", resp.StatusCode)
	}

	rawBody, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return llmPayload{}, err
	}

	var completion chatCompletionResponse
	if err := json.Unmarshal(rawBody, &completion); err != nil {
		return llmPayload{}, err
	}
	if len(completion.Choices) == 0 {
		return llmPayload{}, errors.New("empty choices from llm")
	}

	content := stripJSONFences(completion.Choices[0].Message.Content)
	var payload llmPayload
	if err := json.Unmarshal([]byte(content), &payload); err != nil {
		return llmPayload{}, err
	}
	return payload, nil
}

func (h *HybridEngine) validateDraft(ctx context.Context, draft ledgerdomain.JournalEntry) error {
	if h.validator == nil {
		res := ledgerdomain.ValidateDoubleEntry(draft, "fallback-check")
		if !res.Balanced || len(res.Errors) > 0 {
			return ledgerdomain.ValidationError{Errors: res.Errors}
		}
		return nil
	}
	res, err := h.validator.ValidateJournalEntry(ctx, draft)
	if err != nil {
		return err
	}
	if !res.Balanced || len(res.Errors) > 0 {
		return ledgerdomain.ValidationError{Errors: res.Errors}
	}
	return nil
}

func (h *HybridEngine) buildResponse(payload llmPayload, conf float64, prov ledgerdomain.EntryProvenance) domain.AssistResponse {
	reasoning := payload.Reasoning
	if len(reasoning) == 0 {
		reasoning = []string{"Generated structured accounting proposal and verified double-entry balance."}
	}
	followUps := payload.SuggestedFollowUps
	if len(followUps) == 0 {
		followUps = []string{
			"Post this entry to the immutable ledger",
			"Analyze current trial balance summary",
		}
	}
	return domain.AssistResponse{
		ID:                 h.ids.NewID(),
		Intent:             payload.Intent,
		Summary:            strings.TrimSpace(payload.Summary),
		Reasoning:          reasoning,
		Engine:             h.EngineLabel(),
		Confidence:         conf,
		Provenance:         prov,
		DraftEntry:         payload.DraftEntry,
		SuggestedFollowUps: followUps,
		CreatedAt:          h.clock().UTC(),
	}
}

func normalizeDraft(draft *ledgerdomain.JournalEntry, prov ledgerdomain.EntryProvenance) {
	if strings.TrimSpace(draft.Period) == "" {
		draft.Period = ledgerdomain.DefaultPeriod
	}
	if strings.TrimSpace(draft.Currency) == "" {
		draft.Currency = "USD"
	} else {
		draft.Currency = strings.ToUpper(strings.TrimSpace(draft.Currency))
	}
	copiedProv := prov
	draft.Provenance = &copiedProv
}

func normalizeConfidence(c float64) float64 {
	if c <= 0 {
		return 0.88
	}
	if c > 1 {
		return 1.0
	}
	return c
}

func stripJSONFences(s string) string {
	trimmed := strings.TrimSpace(s)
	trimmed = strings.TrimPrefix(trimmed, "```json")
	trimmed = strings.TrimPrefix(trimmed, "```")
	trimmed = strings.TrimSuffix(trimmed, "```")
	return strings.TrimSpace(trimmed)
}
