package ruleengine_test

import (
	"context"
	"testing"
	"time"

	"github.com/accountings-pro/api/internal/copilot/adapters/ruleengine"
	"github.com/accountings-pro/api/internal/copilot/domain"
	"github.com/accountings-pro/api/internal/ledger/adapters/goengine"
	ledgermem "github.com/accountings-pro/api/internal/ledger/adapters/memory"
	ledgerapp "github.com/accountings-pro/api/internal/ledger/application"
	ledgerdomain "github.com/accountings-pro/api/internal/ledger/domain"
	templatesmem "github.com/accountings-pro/api/internal/templates/adapters/memory"
	templatesapp "github.com/accountings-pro/api/internal/templates/application"
)

type fixedIDGen struct{ id string }

func (f fixedIDGen) NewID() string { return f.id }

func TestRuleEngineAssist(t *testing.T) {
	fixedClock := func() time.Time {
		return time.Date(2026, time.December, 10, 12, 30, 0, 0, time.UTC)
	}

	tplSvc := templatesapp.NewService(templatesmem.NewSeededRepository(), fixedIDGen{id: "tpl-x"}, fixedClock)
	ledgerSvc := ledgerapp.NewService(goengine.NewValidator(), ledgermem.NewSeededRepository(), fixedIDGen{id: "je-x"}, fixedClock)
	engine := ruleengine.NewEngine(ledgerSvc, tplSvc, fixedIDGen{id: "cop-1"}, fixedClock)

	t.Run("drafts valid balanced journal entries across EN and ES prompts", func(t *testing.T) {
		cases := []struct {
			name         string
			prompt       string
			wantCurrency string
			wantDebit    int64
			wantLines    int
		}{
			{
				name:         "english payroll accrual with dollar amount",
				prompt:       "Draft a monthly payroll accrual for $6,400 USD",
				wantCurrency: "USD",
				wantDebit:    640000,
				wantLines:    3,
			},
			{
				name:         "spanish payroll prompt in PEN",
				prompt:       "Contabilizar nómina de sueldos por 4500 PEN",
				wantCurrency: "PEN",
				wantDebit:    450000,
				wantLines:    3,
			},
			{
				name:         "consulting invoice with decimals in EUR",
				prompt:       "Record consulting invoice for 1,500.50 EUR",
				wantCurrency: "EUR",
				wantDebit:    150050,
				wantLines:    2,
			},
			{
				name:         "cloud aws bill",
				prompt:       "Draft AWS cloud server bill for $2,400",
				wantCurrency: "USD",
				wantDebit:    240000,
				wantLines:    2,
			},
			{
				name:         "spanish tax payment in MXN",
				prompt:       "Registrar pago de impuesto IVA 3200 MXN",
				wantCurrency: "MXN",
				wantDebit:    320000,
				wantLines:    2,
			},
		}

		for _, tt := range cases {
			t.Run(tt.name, func(t *testing.T) {
				resp, err := engine.Assist(context.Background(), tt.prompt)
				if err != nil {
					t.Fatalf("Assist() unexpected error: %v", err)
				}
				if resp.Intent != domain.IntentDraftEntry {
					t.Fatalf("Intent = %q, want %q", resp.Intent, domain.IntentDraftEntry)
				}
				if resp.Engine != ruleengine.EngineName {
					t.Fatalf("Engine = %q, want %q", resp.Engine, ruleengine.EngineName)
				}
				if resp.DraftEntry == nil {
					t.Fatalf("expected non-nil DraftEntry")
				}
				if resp.DraftEntry.Currency != tt.wantCurrency {
					t.Fatalf("Currency = %q, want %q", resp.DraftEntry.Currency, tt.wantCurrency)
				}
				if len(resp.DraftEntry.Lines) != tt.wantLines {
					t.Fatalf("Lines len = %d, want %d", len(resp.DraftEntry.Lines), tt.wantLines)
				}
				validation := ledgerdomain.ValidateDoubleEntry(*resp.DraftEntry, goengine.EngineName)
				if !validation.Balanced || validation.TotalDebitCents != tt.wantDebit {
					t.Fatalf("draft entry failed double-entry validation: %+v (wantDebit=%d)", validation, tt.wantDebit)
				}
			})
		}
	})

	t.Run("recommends matching live templates", func(t *testing.T) {
		resp, err := engine.Assist(context.Background(), "Recommend payroll templates")
		if err != nil {
			t.Fatalf("Assist() unexpected error: %v", err)
		}
		if resp.Intent != domain.IntentRecommendTemplates {
			t.Fatalf("Intent = %q, want %q", resp.Intent, domain.IntentRecommendTemplates)
		}
		if len(resp.RecommendedTemplates) != 1 || resp.RecommendedTemplates[0].Category != "payroll" {
			t.Fatalf("unexpected recommended templates: %+v", resp.RecommendedTemplates)
		}
	})

	t.Run("analyzes live ledger summary", func(t *testing.T) {
		resp, err := engine.Assist(context.Background(), "Show me the trial balance summary")
		if err != nil {
			t.Fatalf("Assist() unexpected error: %v", err)
		}
		if resp.Intent != domain.IntentAnalyzeLedger {
			t.Fatalf("Intent = %q, want %q", resp.Intent, domain.IntentAnalyzeLedger)
		}
		if resp.Summary == "" || len(resp.Reasoning) < 2 {
			t.Fatalf("expected non-empty summary and reasoning, got %+v", resp)
		}
	})

	t.Run("handles general workspace prompts", func(t *testing.T) {
		resp, err := engine.Assist(context.Background(), "Hello, what can you help me with?")
		if err != nil {
			t.Fatalf("Assist() unexpected error: %v", err)
		}
		if resp.Intent != domain.IntentGeneral {
			t.Fatalf("Intent = %q, want %q", resp.Intent, domain.IntentGeneral)
		}
		if len(resp.SuggestedFollowUps) == 0 {
			t.Fatalf("expected suggested follow-ups")
		}
	})
}
