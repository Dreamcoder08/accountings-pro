package httpadapter_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	httpadapter "github.com/accountings-pro/api/internal/templates/adapters/http"
	"github.com/accountings-pro/api/internal/templates/adapters/memory"
	"github.com/accountings-pro/api/internal/templates/application"
	"github.com/accountings-pro/api/internal/templates/domain"
)

type fixedIDGen struct{ id string }

func (f fixedIDGen) NewID() string { return f.id }

func TestTemplatesHTTPHandler(t *testing.T) {
	repo := memory.NewSeededRepository()
	svc := application.NewService(repo, fixedIDGen{id: "tpl-custom-1"}, func() time.Time {
		return time.Date(2026, time.December, 10, 12, 0, 0, 0, time.UTC)
	})
	mux := http.NewServeMux()
	httpadapter.NewHandler(svc).RegisterRoutes(mux)

	t.Run("lists all 5 seeded categories including payroll", func(t *testing.T) {
		categories := []domain.Category{
			domain.CategoryBalance,
			domain.CategoryCashflow,
			domain.CategoryTax,
			domain.CategoryPayroll,
			domain.CategoryAudit,
		}
		for _, cat := range categories {
			req := httptest.NewRequest(http.MethodGet, "/api/v1/templates?category="+string(cat), nil)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("category=%s status = %d, want %d", cat, rec.Code, http.StatusOK)
			}
			var payload struct {
				Items []domain.Template `json:"items"`
			}
			if err := json.NewDecoder(rec.Body).Decode(&payload); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if len(payload.Items) < 1 || payload.Items[0].Category != cat {
				t.Fatalf("expected seeded template for category %s, got %+v", cat, payload.Items)
			}
		}
	})

	t.Run("creates, gets, updates, and deletes a template", func(t *testing.T) {
		createBody := bytes.NewBufferString(`{"title":"Payroll Ledger","description":"Monthly payroll breakdown","category":"payroll","tier":"pro","format":"xlsx"}`)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/templates", createBody)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf("POST status = %d, want %d; body=%s", rec.Code, http.StatusCreated, rec.Body.String())
		}
		var created domain.Template
		if err := json.NewDecoder(rec.Body).Decode(&created); err != nil {
			t.Fatalf("decode response: %v", err)
		}
		if created.ID != "tpl-custom-1" || created.Category != domain.CategoryPayroll {
			t.Fatalf("unexpected created template: %+v", created)
		}

		// GET by ID
		getReq := httptest.NewRequest(http.MethodGet, "/api/v1/templates/tpl-custom-1", nil)
		getRec := httptest.NewRecorder()
		mux.ServeHTTP(getRec, getReq)
		if getRec.Code != http.StatusOK {
			t.Fatalf("GET by ID status = %d, want %d", getRec.Code, http.StatusOK)
		}

		// PUT update
		putBody := bytes.NewBufferString(`{"title":"Payroll Ledger v2","description":"Updated payroll breakdown","category":"payroll","tier":"premium","format":"csv"}`)
		putReq := httptest.NewRequest(http.MethodPut, "/api/v1/templates/tpl-custom-1", putBody)
		putRec := httptest.NewRecorder()
		mux.ServeHTTP(putRec, putReq)
		if putRec.Code != http.StatusOK {
			t.Fatalf("PUT status = %d, want %d; body=%s", putRec.Code, http.StatusOK, putRec.Body.String())
		}
		var updated domain.Template
		if err := json.NewDecoder(putRec.Body).Decode(&updated); err != nil {
			t.Fatalf("decode PUT response: %v", err)
		}
		if updated.Title != "Payroll Ledger v2" || updated.Tier != domain.TierPremium || updated.Format != "csv" {
			t.Fatalf("unexpected updated template: %+v", updated)
		}

		// DELETE
		delReq := httptest.NewRequest(http.MethodDelete, "/api/v1/templates/tpl-custom-1", nil)
		delRec := httptest.NewRecorder()
		mux.ServeHTTP(delRec, delReq)
		if delRec.Code != http.StatusNoContent {
			t.Fatalf("DELETE status = %d, want %d", delRec.Code, http.StatusNoContent)
		}

		// GET after DELETE returns 404
		getAfterReq := httptest.NewRequest(http.MethodGet, "/api/v1/templates/tpl-custom-1", nil)
		getAfterRec := httptest.NewRecorder()
		mux.ServeHTTP(getAfterRec, getAfterReq)
		if getAfterRec.Code != http.StatusNotFound {
			t.Fatalf("GET after DELETE status = %d, want %d", getAfterRec.Code, http.StatusNotFound)
		}
	})

	t.Run("error status codes for invalid requests and missing templates", func(t *testing.T) {
		cases := []struct {
			name       string
			method     string
			path       string
			body       string
			wantStatus int
		}{
			{
				name:       "invalid category filter",
				method:     http.MethodGet,
				path:       "/api/v1/templates?category=invalid",
				wantStatus: http.StatusBadRequest,
			},
			{
				name:       "get non-existent template",
				method:     http.MethodGet,
				path:       "/api/v1/templates/tpl-does-not-exist",
				wantStatus: http.StatusNotFound,
			},
			{
				name:       "update non-existent template",
				method:     http.MethodPut,
				path:       "/api/v1/templates/tpl-does-not-exist",
				body:       `{"title":"Valid","description":"Valid","category":"tax","tier":"pro","format":"xlsx"}`,
				wantStatus: http.StatusNotFound,
			},
			{
				name:       "update with invalid domain fields",
				method:     http.MethodPut,
				path:       "/api/v1/templates/tpl-balance-001",
				body:       `{"title":"","description":"Valid","category":"tax","tier":"pro","format":"xlsx"}`,
				wantStatus: http.StatusBadRequest,
			},
			{
				name:       "delete non-existent template",
				method:     http.MethodDelete,
				path:       "/api/v1/templates/tpl-does-not-exist",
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
