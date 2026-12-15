package httpadapter_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	httpadapter "github.com/accountings-pro/api/internal/exceptions/adapters/http"
	exceptionsmem "github.com/accountings-pro/api/internal/exceptions/adapters/memory"
	"github.com/accountings-pro/api/internal/exceptions/application"
	"github.com/accountings-pro/api/internal/exceptions/domain"
)

type fixedIDGen struct{ id string }

func (f fixedIDGen) NewID() string { return f.id }

func TestExceptionsHTTPHandler(t *testing.T) {
	repo := exceptionsmem.NewSeededRepository()
	svc := application.NewService(repo, nil, fixedIDGen{id: "exc-http-1"}, func() time.Time {
		return time.Date(2026, time.December, 12, 12, 0, 0, 0, time.UTC)
	})
	mux := http.NewServeMux()
	httpadapter.NewHandler(svc).RegisterRoutes(mux)

	t.Run("lists open exceptions and resolves one with 200", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/exceptions?status=open", nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /exceptions status = %d, want 200", rec.Code)
		}
		var listResp struct {
			Items []domain.AccountingException `json:"items"`
		}
		if err := json.NewDecoder(rec.Body).Decode(&listResp); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if len(listResp.Items) != 2 {
			t.Fatalf("open count = %d, want 2", len(listResp.Items))
		}

		resReq := httptest.NewRequest(http.MethodPost, "/api/v1/exceptions/exc-seed-001/resolve", bytes.NewBufferString(`{"action":"approve","note":"Verified capital expenditure"}`))
		resRec := httptest.NewRecorder()
		mux.ServeHTTP(resRec, resReq)
		if resRec.Code != http.StatusOK {
			t.Fatalf("POST resolve status = %d, want 200; body=%s", resRec.Code, resRec.Body.String())
		}
		var resolved domain.AccountingException
		if err := json.NewDecoder(resRec.Body).Decode(&resolved); err != nil {
			t.Fatalf("decode resolved: %v", err)
		}
		if resolved.Status != domain.StatusApproved {
			t.Fatalf("Status = %q, want approved", resolved.Status)
		}

		// Re-resolving returns 409 Conflict
		dupReq := httptest.NewRequest(http.MethodPost, "/api/v1/exceptions/exc-seed-001/resolve", bytes.NewBufferString(`{"action":"dismiss"}`))
		dupRec := httptest.NewRecorder()
		mux.ServeHTTP(dupRec, dupReq)
		if dupRec.Code != http.StatusConflict {
			t.Fatalf("duplicate resolve status = %d, want 409", dupRec.Code)
		}
	})

	t.Run("returns 400 and 404 for invalid inputs", func(t *testing.T) {
		cases := []struct {
			name       string
			method     string
			path       string
			body       string
			wantStatus int
		}{
			{
				name:       "invalid status filter",
				method:     http.MethodGet,
				path:       "/api/v1/exceptions?status=invalid",
				wantStatus: http.StatusBadRequest,
			},
			{
				name:       "missing exception returns 404",
				method:     http.MethodPost,
				path:       "/api/v1/exceptions/exc-missing/resolve",
				body:       `{"action":"approve"}`,
				wantStatus: http.StatusNotFound,
			},
			{
				name:       "invalid action returns 400",
				method:     http.MethodPost,
				path:       "/api/v1/exceptions/exc-seed-002/resolve",
				body:       `{"action":"delete"}`,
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
