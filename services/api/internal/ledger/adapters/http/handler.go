package httpadapter

import (
	"errors"
	"io"
	"net/http"

	"github.com/accountings-pro/api/internal/ledger/application"
	"github.com/accountings-pro/api/internal/ledger/domain"
	"github.com/accountings-pro/api/internal/platform/httpx"
)

type Handler struct {
	service *application.Service
}

type listEntriesResponse struct {
	Items []domain.PostedEntry `json:"items"`
}

type listAccountsResponse struct {
	Items []domain.Account `json:"items"`
}

type listPeriodsResponse struct {
	Items []domain.AccountingPeriod `json:"items"`
}

type reverseEntryRequest struct {
	Reason string `json:"reason"`
}

func NewHandler(service *application.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/ledger/accounts", h.listAccounts)
	mux.HandleFunc("GET /api/v1/ledger/periods", h.listPeriods)
	mux.HandleFunc("POST /api/v1/ledger/periods/{period}/close", h.closePeriod)
	mux.HandleFunc("POST /api/v1/ledger/periods/{period}/reopen", h.reopenPeriod)
	mux.HandleFunc("POST /api/v1/ledger/validate", h.validate)
	mux.HandleFunc("GET /api/v1/ledger/entries", h.listEntries)
	mux.HandleFunc("POST /api/v1/ledger/entries", h.postEntry)
	mux.HandleFunc("POST /api/v1/ledger/entries/{id}/reverse", h.reverseEntry)
	mux.HandleFunc("GET /api/v1/ledger/summary", h.summary)
}

func (h *Handler) listAccounts(w http.ResponseWriter, r *http.Request) {
	items := h.service.ListAccounts(r.Context())
	httpx.WriteJSON(w, http.StatusOK, listAccountsResponse{Items: items})
}

func (h *Handler) listPeriods(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.ListPeriods(r.Context())
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "failed to list accounting periods")
		return
	}
	if items == nil {
		items = []domain.AccountingPeriod{}
	}
	httpx.WriteJSON(w, http.StatusOK, listPeriodsResponse{Items: items})
}

func (h *Handler) closePeriod(w http.ResponseWriter, r *http.Request) {
	period := r.PathValue("period")
	updated, err := h.service.ClosePeriod(r.Context(), period)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidPeriod) {
			httpx.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		httpx.WriteError(w, http.StatusInternalServerError, "failed to close accounting period")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, updated)
}

func (h *Handler) reopenPeriod(w http.ResponseWriter, r *http.Request) {
	period := r.PathValue("period")
	updated, err := h.service.ReopenPeriod(r.Context(), period)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidPeriod) {
			httpx.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		httpx.WriteError(w, http.StatusInternalServerError, "failed to reopen accounting period")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, updated)
}

func (h *Handler) validate(w http.ResponseWriter, r *http.Request) {
	entry, err := httpx.DecodeJSON[domain.JournalEntry](r)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid journal entry payload")
		return
	}
	result, err := h.service.ValidateJournalEntry(r.Context(), entry)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "ledger validation engine failed")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, result)
}

func (h *Handler) listEntries(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.ListJournalEntries(r.Context())
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "failed to list journal entries")
		return
	}
	if items == nil {
		items = []domain.PostedEntry{}
	}
	httpx.WriteJSON(w, http.StatusOK, listEntriesResponse{Items: items})
}

func (h *Handler) postEntry(w http.ResponseWriter, r *http.Request) {
	entry, err := httpx.DecodeJSON[domain.JournalEntry](r)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid journal entry payload")
		return
	}
	posted, err := h.service.PostJournalEntry(r.Context(), entry)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidEntry):
			httpx.WriteError(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, domain.ErrPeriodClosed):
			httpx.WriteError(w, http.StatusConflict, err.Error())
		default:
			httpx.WriteError(w, http.StatusInternalServerError, "failed to post journal entry")
		}
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, posted)
}

func (h *Handler) reverseEntry(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req reverseEntryRequest
	if r.Body != nil {
		decoded, err := httpx.DecodeJSON[reverseEntryRequest](r)
		if err != nil && !errors.Is(err, io.EOF) {
			httpx.WriteError(w, http.StatusBadRequest, "invalid reversal request payload")
			return
		}
		req = decoded
	}

	reversal, err := h.service.ReverseJournalEntry(r.Context(), id, req.Reason)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrEntryNotFound):
			httpx.WriteError(w, http.StatusNotFound, err.Error())
		case errors.Is(err, domain.ErrEntryAlreadyReversed), errors.Is(err, domain.ErrPeriodClosed):
			httpx.WriteError(w, http.StatusConflict, err.Error())
		case errors.Is(err, domain.ErrInvalidEntry):
			httpx.WriteError(w, http.StatusBadRequest, err.Error())
		default:
			httpx.WriteError(w, http.StatusInternalServerError, "failed to reverse journal entry")
		}
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, reversal)
}

func (h *Handler) summary(w http.ResponseWriter, r *http.Request) {
	summary, err := h.service.GetLedgerSummary(r.Context())
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "failed to compute ledger summary")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, summary)
}
