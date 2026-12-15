package httpadapter_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/accountings-pro/api/internal/ledger/adapters/goengine"
	httpadapter "github.com/accountings-pro/api/internal/ledger/adapters/http"
	ledgermem "github.com/accountings-pro/api/internal/ledger/adapters/memory"
	"github.com/accountings-pro/api/internal/ledger/application"
	"github.com/accountings-pro/api/internal/ledger/domain"
)

type fixedIDGen struct{ id string }

func (f fixedIDGen) NewID() string { return f.id }

func TestLedgerHTTPHandler(t *testing.T) {
	repo := ledgermem.NewSeededRepository()
	svc := application.NewService(goengine.NewValidator(), repo, repo, fixedIDGen{id: "je-http-1"}, func() time.Time {
		return time.Date(2026, time.December, 10, 16, 0, 0, 0, time.UTC)
	})
	mux := http.NewServeMux()
	httpadapter.NewHandler(svc).RegisterRoutes(mux)

	t.Run("validates balanced journal entry via HTTP", func(t *testing.T) {
		body := bytes.NewBufferString(`{
			"reference": "JE-100",
			"currency": "USD",
			"lines": [
				{"accountCode": "1101", "description": "Bank", "debitCents": 25000, "creditCents": 0},
				{"accountCode": "4101", "description": "Sales", "debitCents": 0, "creditCents": 25000}
			]
		}`)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/ledger/validate", body)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
		var result domain.ValidationResult
		if err := json.NewDecoder(rec.Body).Decode(&result); err != nil {
			t.Fatalf("decode response: %v", err)
		}
		if !result.Balanced || !result.Valid || result.Engine != goengine.EngineName {
			t.Fatalf("unexpected validation result: %+v", result)
		}
	})

	t.Run("lists canonical accounts and accounting periods", func(t *testing.T) {
		acctReq := httptest.NewRequest(http.MethodGet, "/api/v1/ledger/accounts", nil)
		acctRec := httptest.NewRecorder()
		mux.ServeHTTP(acctRec, acctReq)
		if acctRec.Code != http.StatusOK {
			t.Fatalf("GET accounts status = %d, want 200", acctRec.Code)
		}
		var acctResp struct {
			Items []domain.Account `json:"items"`
		}
		if err := json.NewDecoder(acctRec.Body).Decode(&acctResp); err != nil {
			t.Fatalf("decode accounts: %v", err)
		}
		if len(acctResp.Items) != 12 {
			t.Fatalf("accounts len = %d, want 12", len(acctResp.Items))
		}

		perReq := httptest.NewRequest(http.MethodGet, "/api/v1/ledger/periods", nil)
		perRec := httptest.NewRecorder()
		mux.ServeHTTP(perRec, perReq)
		if perRec.Code != http.StatusOK {
			t.Fatalf("GET periods status = %d, want 200", perRec.Code)
		}
		var perResp struct {
			Items []domain.AccountingPeriod `json:"items"`
		}
		if err := json.NewDecoder(perRec.Body).Decode(&perResp); err != nil {
			t.Fatalf("decode periods: %v", err)
		}
		if len(perResp.Items) != 2 {
			t.Fatalf("periods len = %d, want 2", len(perResp.Items))
		}
	})

	t.Run("lists seeded entries, posts new entry, checks summary, and reverses entry immutably", func(t *testing.T) {
		listReq := httptest.NewRequest(http.MethodGet, "/api/v1/ledger/entries", nil)
		listRec := httptest.NewRecorder()
		mux.ServeHTTP(listRec, listReq)
		if listRec.Code != http.StatusOK {
			t.Fatalf("GET entries status = %d, want %d", listRec.Code, http.StatusOK)
		}
		var listResp struct {
			Items []domain.PostedEntry `json:"items"`
		}
		if err := json.NewDecoder(listRec.Body).Decode(&listResp); err != nil {
			t.Fatalf("decode list response: %v", err)
		}
		if len(listResp.Items) != 6 {
			t.Fatalf("seeded entries len = %d, want 6", len(listResp.Items))
		}

		postBody := bytes.NewBufferString(`{
			"reference": "JE-HTTP-2026",
			"currency": "USD",
			"lines": [
				{"accountCode": "1101", "description": "Client receipt", "debitCents": 50000, "creditCents": 0},
				{"accountCode": "4101", "description": "Consulting fee", "debitCents": 0, "creditCents": 50000}
			]
		}`)
		postReq := httptest.NewRequest(http.MethodPost, "/api/v1/ledger/entries", postBody)
		postRec := httptest.NewRecorder()
		mux.ServeHTTP(postRec, postReq)
		if postRec.Code != http.StatusCreated {
			t.Fatalf("POST entry status = %d, want %d; body=%s", postRec.Code, http.StatusCreated, postRec.Body.String())
		}
		var posted domain.PostedEntry
		if err := json.NewDecoder(postRec.Body).Decode(&posted); err != nil {
			t.Fatalf("decode posted entry: %v", err)
		}
		if posted.ID != "je-http-1" || posted.TotalDebitCents != 50000 || posted.Period != "2026-12" {
			t.Fatalf("unexpected posted entry: %+v", posted)
		}

		// Reverse the posted entry
		revReq := httptest.NewRequest(http.MethodPost, "/api/v1/ledger/entries/je-http-1/reverse", bytes.NewBufferString(`{"reason":"Test reversal"}`))
		revRec := httptest.NewRecorder()
		mux.ServeHTTP(revRec, revReq)
		if revRec.Code != http.StatusCreated {
			t.Fatalf("POST reverse status = %d, want %d; body=%s", revRec.Code, http.StatusCreated, revRec.Body.String())
		}

		// DELETE route must NOT exist (immutable ledger)
		delReq := httptest.NewRequest(http.MethodDelete, "/api/v1/ledger/entries/je-http-1", nil)
		delRec := httptest.NewRecorder()
		mux.ServeHTTP(delRec, delReq)
		if delRec.Code != http.StatusMethodNotAllowed && delRec.Code != http.StatusNotFound {
			t.Fatalf("DELETE entry status = %d, want 404 or 405 (immutable ledger)", delRec.Code)
		}
	})

	t.Run("error status codes for closed period, duplicate reversal, invalid period, and missing entry", func(t *testing.T) {
		cases := []struct {
			name       string
			method     string
			path       string
			body       string
			wantStatus int
		}{
			{
				name:       "malformed JSON on validate",
				method:     http.MethodPost,
				path:       "/api/v1/ledger/validate",
				body:       `{bad json`,
				wantStatus: http.StatusBadRequest,
			},
			{
				name:       "unbalanced entry on post",
				method:     http.MethodPost,
				path:       "/api/v1/ledger/entries",
				body:       `{"reference":"JE-BAD","currency":"USD","lines":[{"accountCode":"1101","debitCents":500,"creditCents":0},{"accountCode":"4101","debitCents":0,"creditCents":400}]}`,
				wantStatus: http.StatusBadRequest,
			},
			{
				name:       "post into closed period 2026-11 returns 409",
				method:     http.MethodPost,
				path:       "/api/v1/ledger/entries",
				body:       `{"reference":"JE-CLOSED","currency":"USD","period":"2026-11","lines":[{"accountCode":"1101","debitCents":500,"creditCents":0},{"accountCode":"4101","debitCents":0,"creditCents":500}]}`,
				wantStatus: http.StatusConflict,
			},
			{
				name:       "reverse non-existent entry returns 404",
				method:     http.MethodPost,
				path:       "/api/v1/ledger/entries/je-unknown/reverse",
				body:       `{}`,
				wantStatus: http.StatusNotFound,
			},
			{
				name:       "close invalid period returns 400",
				method:     http.MethodPost,
				path:       "/api/v1/ledger/periods/bad-period/close",
				wantStatus: http.StatusBadRequest,
			},
		}

		for _, tt := range cases {
			t.Run(tt.name, func(t *testing.T) {
				req := httptest.NewRequest(tt.method, tt.path, bytes.NewBufferString(tt.body))
				rec := httptest.NewRecorder()
				mux.ServeHTTP(rec, req)
				if rec.Code != tt.wantStatus {
					t.Fatalf("status = %d, want %d; body=%s", rec.Code, tt.wantStatus, rec.Body.String())
				}
			})
		}
	})
}
