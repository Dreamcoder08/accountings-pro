package llm_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/accountings-pro/api/internal/copilot/adapters/llm"
	"github.com/accountings-pro/api/internal/copilot/adapters/ruleengine"
	"github.com/accountings-pro/api/internal/copilot/domain"
	"github.com/accountings-pro/api/internal/ledger/adapters/goengine"
	ledgermem "github.com/accountings-pro/api/internal/ledger/adapters/memory"
	ledgerapp "github.com/accountings-pro/api/internal/ledger/application"
	templatesmem "github.com/accountings-pro/api/internal/templates/adapters/memory"
	templatesapp "github.com/accountings-pro/api/internal/templates/application"
)

type fixedIDGen struct{ id string }

func (f fixedIDGen) NewID() string { return f.id }

func TestHybridEngine(t *testing.T) {
	fixedClock := func() time.Time {
		return time.Date(2026, time.December, 14, 10, 0, 0, 0, time.UTC)
	}
	tplSvc := templatesapp.NewService(templatesmem.NewSeededRepository(), fixedIDGen{id: "tpl-x"}, fixedClock)
	ledgerRepo := ledgermem.NewSeededRepository()
	ledgerSvc := ledgerapp.NewService(goengine.NewValidator(), ledgerRepo, ledgerRepo, fixedIDGen{id: "je-x"}, fixedClock)
	fallback := ruleengine.NewEngine(ledgerSvc, tplSvc, fixedIDGen{id: "cop-fallback"}, fixedClock)

	t.Run("uses deterministic ruleengine when no API key is configured", func(t *testing.T) {
		hybrid := llm.NewHybridEngine(fallback, ledgerSvc, fixedIDGen{id: "cop-llm"}, fixedClock, llm.Config{})
		if hybrid.EngineLabel() != ruleengine.EngineName {
			t.Fatalf("EngineLabel = %q, want %q", hybrid.EngineLabel(), ruleengine.EngineName)
		}
		resp, err := hybrid.Assist(context.Background(), "Draft AWS cloud server bill for $1,200 USD")
		if err != nil {
			t.Fatalf("Assist() error = %v", err)
		}
		if resp.Engine != ruleengine.EngineName || resp.DraftEntry == nil {
			t.Fatalf("unexpected fallback response: %+v", resp)
		}
	})

	t.Run("uses LLM response when valid and double-entry balanced", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"choices": []map[string]any{
					{
						"message": map[string]any{
							"content": `{
								"intent": "draft_entry",
								"summary": "Drafted LLM-assisted AWS accrual for $1,500 USD.",
								"reasoning": ["Mapped AWS invoice to 5201 Cloud Infrastructure."],
								"confidence": 0.93,
								"draftEntry": {
									"reference": "JE-LLM-1500",
									"currency": "USD",
									"lines": [
										{"accountCode": "5201", "description": "AWS Compute", "debitCents": 150000, "creditCents": 0},
										{"accountCode": "2101", "description": "AWS Payable", "debitCents": 0, "creditCents": 150000}
									]
								},
								"suggestedFollowUps": ["Post entry"]
							}`,
						},
					},
				},
			})
		}))
		defer server.Close()

		hybrid := llm.NewHybridEngine(fallback, ledgerSvc, fixedIDGen{id: "cop-llm-1"}, fixedClock, llm.Config{
			APIKey:   "test-key",
			Endpoint: server.URL,
			Model:    "gpt-4o-mini",
		})
		if hybrid.EngineLabel() != "hybrid-llm:gpt-4o-mini" {
			t.Fatalf("EngineLabel = %q, want hybrid-llm:gpt-4o-mini", hybrid.EngineLabel())
		}

		resp, err := hybrid.Assist(context.Background(), "Book AWS invoice for $1,500")
		if err != nil {
			t.Fatalf("Assist() error = %v", err)
		}
		if resp.Engine != "hybrid-llm:gpt-4o-mini" || resp.Confidence != 0.93 || resp.DraftEntry == nil {
			t.Fatalf("unexpected LLM response: %+v", resp)
		}
		if resp.DraftEntry.Period != "2026-12" || resp.Provenance.SourceType != "copilot" {
			t.Fatalf("unexpected draft metadata: %+v", resp.DraftEntry)
		}
	})

	t.Run("falls back to ruleengine when LLM produces unbalanced draft or HTTP 500", func(t *testing.T) {
		cases := []struct {
			name    string
			handler http.HandlerFunc
		}{
			{
				name: "unbalanced draft from LLM",
				handler: func(w http.ResponseWriter, r *http.Request) {
					_ = json.NewEncoder(w).Encode(map[string]any{
						"choices": []map[string]any{
							{
								"message": map[string]any{
									"content": `{
										"intent": "draft_entry",
										"summary": "Broken unbalanced draft",
										"confidence": 0.9,
										"draftEntry": {
											"reference": "JE-BAD",
											"currency": "USD",
											"lines": [
												{"accountCode": "5201", "debitCents": 150000, "creditCents": 0},
												{"accountCode": "2101", "debitCents": 0, "creditCents": 100000}
											]
										}
									}`,
								},
							},
						},
					})
				},
			},
			{
				name: "upstream LLM 500 error",
				handler: func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusInternalServerError)
				},
			},
			{
				name: "malformed JSON from LLM",
				handler: func(w http.ResponseWriter, r *http.Request) {
					_ = json.NewEncoder(w).Encode(map[string]any{
						"choices": []map[string]any{
							{"message": map[string]any{"content": "not-json"}},
						},
					})
				},
			},
		}

		for _, tt := range cases {
			t.Run(tt.name, func(t *testing.T) {
				srv := httptest.NewServer(tt.handler)
				defer srv.Close()

				hybrid := llm.NewHybridEngine(fallback, ledgerSvc, fixedIDGen{id: "cop-llm-fb"}, fixedClock, llm.Config{
					APIKey:   "test-key",
					Endpoint: srv.URL,
					Model:    "gpt-4o-mini",
				})
				resp, err := hybrid.Assist(context.Background(), "Draft AWS cloud bill for $1,500 USD")
				if err != nil {
					t.Fatalf("Assist() fallback error = %v", err)
				}
				if resp.Engine != ruleengine.EngineName || resp.DraftEntry == nil {
					t.Fatalf("expected deterministic ruleengine fallback, got engine=%q draft=%v", resp.Engine, resp.DraftEntry)
				}
				val := resp.DraftEntry.Lines[0].DebitCents
				if val != 150000 {
					t.Fatalf("fallback amount = %d, want 150000", val)
				}
			})
		}
	})

	t.Run("ingests document via fallback when LLM returns invalid draft", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusBadGateway)
		}))
		defer srv.Close()

		hybrid := llm.NewHybridEngine(fallback, ledgerSvc, fixedIDGen{id: "cop-doc"}, fixedClock, llm.Config{
			APIKey:   "test-key",
			Endpoint: srv.URL,
		})
		resp, err := hybrid.IngestDocument(context.Background(), domain.IngestRequest{
			FileName: "aws-bill.json",
			Content:  `{"invoiceNumber":"INV-AWS-77","vendor":"AWS Cloud","currency":"USD","total":1850.00}`,
		})
		if err != nil {
			t.Fatalf("IngestDocument() error = %v", err)
		}
		if resp.Intent != domain.IntentIngestDocument || resp.Provenance.SourceType != "document" || resp.Provenance.SourceRef != "aws-bill.json" {
			t.Fatalf("unexpected ingest fallback response: %+v", resp)
		}
	})
}
