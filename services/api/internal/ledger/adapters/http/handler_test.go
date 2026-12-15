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
	svc := application.NewService(goengine.NewValidator(), repo, fixedIDGen{id: "je-http-1"}, func() time.Time {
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
		if !result.Balanced || result.Engine != goengine.EngineName {
			t.Fatalf("unexpected validation result: %+v", result)
		}
	})

	t.Run("lists seeded entries, posts new entry, checks summary, and deletes entry", func(t *testing.T) {
		// GET entries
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
		if len(listResp.Items) != 4 {
			t.Fatalf("seeded entries len = %d, want 4", len(listResp.Items))
		}

		// POST balanced entry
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
		if posted.ID != "je-http-1" || posted.TotalDebitCents != 50000 {
			t.Fatalf("unexpected posted entry: %+v", posted)
		}

		// GET summary
		sumReq := httptest.NewRequest(http.MethodGet, "/api/v1/ledger/summary", nil)
		sumRec := httptest.NewRecorder()
		mux.ServeHTTP(sumRec, sumReq)
		if sumRec.Code != http.StatusOK {
			t.Fatalf("GET summary status = %d, want %d", sumRec.Code, http.StatusOK)
		}
		var summary domain.LedgerSummary
		if err := json.NewDecoder(sumRec.Body).Decode(&summary); err != nil {
			t.Fatalf("decode summary: %v", err)
		}
		if summary.EntryCount != 5 || summary.BalancedCount != 5 || len(summary.Accounts) == 0 {
			t.Fatalf("unexpected summary: %+v", summary)
		}

		// DELETE entry
		delReq := httptest.NewRequest(http.MethodDelete, "/api/v1/ledger/entries/je-http-1", nil)
		delRec := httptest.NewRecorder()
		mux.ServeHTTP(delRec, delReq)
		if delRec.Code != http.StatusNoContent {
			t.Fatalf("DELETE entry status = %d, want %d", delRec.Code, http.StatusNoContent)
		}
	})

	t.Run("error responses for malformed JSON, unbalanced post, and missing delete", func(t *testing.T) {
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
				name:       "delete non-existent entry",
				method:     http.MethodDelete,
				path:       "/api/v1/ledger/entries/je-unknown",
				wantStatus: http.StatusNotFound,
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
