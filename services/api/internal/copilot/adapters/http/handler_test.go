package httpadapter_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	copilothttp "github.com/accountings-pro/api/internal/copilot/adapters/http"
	"github.com/accountings-pro/api/internal/copilot/adapters/ruleengine"
	copilotapp "github.com/accountings-pro/api/internal/copilot/application"
	"github.com/accountings-pro/api/internal/copilot/domain"
	"github.com/accountings-pro/api/internal/ledger/adapters/goengine"
	ledgermem "github.com/accountings-pro/api/internal/ledger/adapters/memory"
	ledgerapp "github.com/accountings-pro/api/internal/ledger/application"
	templatesmem "github.com/accountings-pro/api/internal/templates/adapters/memory"
	templatesapp "github.com/accountings-pro/api/internal/templates/application"
)

type fixedIDGen struct{ id string }

func (f fixedIDGen) NewID() string { return f.id }

func TestCopilotHTTPHandler(t *testing.T) {
	fixedClock := func() time.Time {
		return time.Date(2026, time.December, 10, 14, 0, 0, 0, time.UTC)
	}

	tplSvc := templatesapp.NewService(templatesmem.NewSeededRepository(), fixedIDGen{id: "tpl-x"}, fixedClock)
	ledgerSvc := ledgerapp.NewService(goengine.NewValidator(), ledgermem.NewSeededRepository(), fixedIDGen{id: "je-x"}, fixedClock)
	engine := ruleengine.NewEngine(ledgerSvc, tplSvc, fixedIDGen{id: "cop-http-1"}, fixedClock)
	svc := copilotapp.NewService(engine)

	mux := http.NewServeMux()
	copilothttp.NewHandler(svc).RegisterRoutes(mux)

	t.Run("returns 200 with structured draft entry on valid prompt", func(t *testing.T) {
		body := bytes.NewBufferString(`{"prompt":"Draft a consulting invoice for $3,500 USD"}`)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/copilot/assist", body)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d; body=%s", rec.Code, http.StatusOK, rec.Body.String())
		}
		var resp domain.AssistResponse
		if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
			t.Fatalf("decode response: %v", err)
		}
		if resp.ID != "cop-http-1" || resp.Intent != domain.IntentDraftEntry || resp.DraftEntry == nil {
			t.Fatalf("unexpected copilot response: %+v", resp)
		}
	})

	t.Run("rejects invalid and blank prompts with 400", func(t *testing.T) {
		cases := []struct {
			name string
			body string
		}{
			{name: "blank prompt", body: `{"prompt":"   "}`},
			{name: "missing prompt", body: `{}`},
			{name: "malformed json", body: `{bad`},
		}

		for _, tt := range cases {
			t.Run(tt.name, func(t *testing.T) {
				req := httptest.NewRequest(http.MethodPost, "/api/v1/copilot/assist", bytes.NewBufferString(tt.body))
				rec := httptest.NewRecorder()
				mux.ServeHTTP(rec, req)
				if rec.Code != http.StatusBadRequest {
					t.Fatalf("status = %d, want %d; body=%s", rec.Code, http.StatusBadRequest, rec.Body.String())
				}
			})
		}
	})
}
