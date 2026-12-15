package httpadapter

import (
	"errors"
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

func NewHandler(service *application.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/ledger/validate", h.validate)
	mux.HandleFunc("GET /api/v1/ledger/entries", h.listEntries)
	mux.HandleFunc("POST /api/v1/ledger/entries", h.postEntry)
	mux.HandleFunc("DELETE /api/v1/ledger/entries/{id}", h.deleteEntry)
	mux.HandleFunc("GET /api/v1/ledger/summary", h.summary)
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
		if errors.Is(err, domain.ErrInvalidEntry) {
			httpx.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		httpx.WriteError(w, http.StatusInternalServerError, "failed to post journal entry")
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, posted)
}

func (h *Handler) deleteEntry(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := h.service.DeleteJournalEntry(r.Context(), id); err != nil {
		if errors.Is(err, domain.ErrEntryNotFound) {
			httpx.WriteError(w, http.StatusNotFound, err.Error())
			return
		}
		httpx.WriteError(w, http.StatusInternalServerError, "failed to delete journal entry")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) summary(w http.ResponseWriter, r *http.Request) {
	summary, err := h.service.GetLedgerSummary(r.Context())
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "failed to compute ledger summary")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, summary)
}
