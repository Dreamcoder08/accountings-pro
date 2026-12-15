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

func TestImmutabilityAndPeriodLocksRegression(t *testing.T) {
	memLedger := ledgermem.NewSeededRepository()
	router, _ := buildRouter(
		templatesmem.NewSeededRepository(),
		memLedger,
		memLedger,
		exceptionsmem.NewSeededRepository(),
		"memory",
		llm.Config{},
	)

	// S1/S2: DELETE /api/v1/ledger/entries/{id} must not exist
	delReq := httptest.NewRequest(http.MethodDelete, "/api/v1/ledger/entries/je-seed-001", nil)
	delRec := httptest.NewRecorder()
	router.ServeHTTP(delRec, delReq)
	if delRec.Code != http.StatusNotFound && delRec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("DELETE /entries/je-seed-001 = %d, want 404 or 405", delRec.Code)
	}

	// S1/S2: Posting into closed period 2026-11 returns 409
	closedPost := httptest.NewRequest(http.MethodPost, "/api/v1/ledger/entries", bytes.NewBufferString(`{
		"reference":"JE-CLOSED-REG","currency":"USD","period":"2026-11",
		"lines":[{"accountCode":"1101","debitCents":1000,"creditCents":0},{"accountCode":"4101","debitCents":0,"creditCents":1000}]
	}`))
	closedRec := httptest.NewRecorder()
	router.ServeHTTP(closedRec, closedPost)
	if closedRec.Code != http.StatusConflict {
		t.Fatalf("POST into closed period = %d, want 409", closedRec.Code)
	}

	// S1/S2: Close 2026-12 blocks reversal with 409; reopen restores 201 reversal, duplicate reverse returns 409
	closeReq := httptest.NewRequest(http.MethodPost, "/api/v1/ledger/periods/2026-12/close", nil)
	closeRec := httptest.NewRecorder()
	router.ServeHTTP(closeRec, closeReq)
	if closeRec.Code != http.StatusOK {
		t.Fatalf("POST close 2026-12 = %d, want 200", closeRec.Code)
	}

	revClosedReq := httptest.NewRequest(http.MethodPost, "/api/v1/ledger/entries/je-seed-001/reverse", bytes.NewBufferString(`{}`))
	revClosedRec := httptest.NewRecorder()
	router.ServeHTTP(revClosedRec, revClosedReq)
	if revClosedRec.Code != http.StatusConflict {
		t.Fatalf("reverse in closed period = %d, want 409", revClosedRec.Code)
	}

	reopenReq := httptest.NewRequest(http.MethodPost, "/api/v1/ledger/periods/2026-12/reopen", nil)
	reopenRec := httptest.NewRecorder()
	router.ServeHTTP(reopenRec, reopenReq)
	if reopenRec.Code != http.StatusOK {
		t.Fatalf("POST reopen 2026-12 = %d, want 200", reopenRec.Code)
	}

	revReq := httptest.NewRequest(http.MethodPost, "/api/v1/ledger/entries/je-seed-001/reverse", bytes.NewBufferString(`{"reason":"Regression check"}`))
	revRec := httptest.NewRecorder()
	router.ServeHTTP(revRec, revReq)
	if revRec.Code != http.StatusCreated {
		t.Fatalf("reverse in reopened period = %d, want 201; body=%s", revRec.Code, revRec.Body.String())
	}

	dupRevReq := httptest.NewRequest(http.MethodPost, "/api/v1/ledger/entries/je-seed-001/reverse", bytes.NewBufferString(`{}`))
	dupRevRec := httptest.NewRecorder()
	router.ServeHTTP(dupRevRec, dupRevReq)
	if dupRevRec.Code != http.StatusConflict {
		t.Fatalf("duplicate reverse = %d, want 409", dupRevRec.Code)
	}

	// S3: Empty document ingest returns 400
	ingReq := httptest.NewRequest(http.MethodPost, "/api/v1/copilot/ingest", bytes.NewBufferString(`{"fileName":"","content":""}`))
	ingRec := httptest.NewRecorder()
	router.ServeHTTP(ingRec, ingReq)
	if ingRec.Code != http.StatusBadRequest {
		t.Fatalf("empty ingest = %d, want 400", ingRec.Code)
	}
}
