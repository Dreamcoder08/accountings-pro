package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/accountings-pro/api/internal/copilot/adapters/llm"
	exceptionsmem "github.com/accountings-pro/api/internal/exceptions/adapters/memory"
	ledgermem "github.com/accountings-pro/api/internal/ledger/adapters/memory"
	templatesmem "github.com/accountings-pro/api/internal/templates/adapters/memory"
)

func TestCompositionRootEndToEnd(t *testing.T) {
	memLedger := ledgermem.NewSeededRepository()
	router, _ := buildRouter(
		templatesmem.NewSeededRepository(),
		memLedger,
		memLedger,
		exceptionsmem.NewSeededRepository(),
		"memory",
		llm.Config{},
	)

	// 1. Check /health reports storage and copilotEngine
	healthReq := httptest.NewRequest(http.MethodGet, "/health", nil)
	healthRec := httptest.NewRecorder()
	router.ServeHTTP(healthRec, healthReq)
	if healthRec.Code != http.StatusOK {
		t.Fatalf("GET /health = %d, want 200", healthRec.Code)
	}
	var health map[string]string
	if err := json.NewDecoder(healthRec.Body).Decode(&health); err != nil {
		t.Fatalf("decode health: %v", err)
	}
	if health["storage"] != "memory" || health["copilotEngine"] != "accountings-copilot-v1" {
		t.Fatalf("unexpected health payload: %+v", health)
	}

	// 2. Posting a high-value low-confidence entry triggers automatic exception evaluation + updates briefing
	postBody := bytes.NewBufferString(`{
		"reference": "JE-E2E-HIGH",
		"currency": "USD",
		"lines": [
			{"accountCode": "1501", "description": "Server rack", "debitCents": 3000000, "creditCents": 0},
			{"accountCode": "2101", "description": "Hardware payable", "debitCents": 0, "creditCents": 3000000}
		],
		"provenance": {
			"sourceType": "document",
			"sourceRef": "hw-quote.pdf",
			"confidence": 0.70,
			"reasoning": "Low confidence high value test"
		}
	}`)
	postReq := httptest.NewRequest(http.MethodPost, "/api/v1/ledger/entries", postBody)
	postRec := httptest.NewRecorder()
	router.ServeHTTP(postRec, postReq)
	if postRec.Code != http.StatusCreated {
		t.Fatalf("POST /entries = %d, want 201; body=%s", postRec.Code, postRec.Body.String())
	}

	excReq := httptest.NewRequest(http.MethodGet, "/api/v1/exceptions?status=open", nil)
	excRec := httptest.NewRecorder()
	router.ServeHTTP(excRec, excReq)
	if excRec.Code != http.StatusOK {
		t.Fatalf("GET /exceptions = %d, want 200", excRec.Code)
	}
	var excResp struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	if err := json.NewDecoder(excRec.Body).Decode(&excResp); err != nil {
		t.Fatalf("decode exceptions: %v", err)
	}
	// 2 seeded + 2 triggered (low_confidence + high_value) = 4
	if len(excResp.Items) != 4 {
		t.Fatalf("open exceptions len = %d, want 4", len(excResp.Items))
	}

	briefReq := httptest.NewRequest(http.MethodGet, "/api/v1/briefing", nil)
	briefRec := httptest.NewRecorder()
	router.ServeHTTP(briefRec, briefReq)
	if briefRec.Code != http.StatusOK {
		t.Fatalf("GET /briefing = %d, want 200", briefRec.Code)
	}
	var brief struct {
		OpenExceptionsCount int `json:"openExceptionsCount"`
		CloseReadinessScore int `json:"closeReadinessScore"`
	}
	if err := json.NewDecoder(briefRec.Body).Decode(&brief); err != nil {
		t.Fatalf("decode briefing: %v", err)
	}
	if brief.OpenExceptionsCount != 4 || brief.CloseReadinessScore != 50 {
		t.Fatalf("unexpected briefing after posting risky entry: %+v", brief)
	}
}
