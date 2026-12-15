package httpadapter

import (
	"errors"
	"net/http"

	"github.com/accountings-pro/api/internal/exceptions/application"
	"github.com/accountings-pro/api/internal/exceptions/domain"
	"github.com/accountings-pro/api/internal/platform/httpx"
)

type Handler struct {
	service *application.Service
}

type listExceptionsResponse struct {
	Items []domain.AccountingException `json:"items"`
}

type resolveExceptionRequest struct {
	Action domain.ResolveAction `json:"action"`
	Note   string               `json:"note"`
}

func NewHandler(service *application.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/exceptions", h.list)
	mux.HandleFunc("POST /api/v1/exceptions/{id}/resolve", h.resolve)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	items, err := h.service.ListExceptions(r.Context(), status)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidStatusFilter) {
			httpx.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		httpx.WriteError(w, http.StatusInternalServerError, "failed to list exceptions")
		return
	}
	if items == nil {
		items = []domain.AccountingException{}
	}
	httpx.WriteJSON(w, http.StatusOK, listExceptionsResponse{Items: items})
}

func (h *Handler) resolve(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	req, err := httpx.DecodeJSON[resolveExceptionRequest](r)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid exception resolution payload")
		return
	}

	resolved, err := h.service.ResolveException(r.Context(), id, req.Action, req.Note)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidAction):
			httpx.WriteError(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, domain.ErrExceptionNotFound):
			httpx.WriteError(w, http.StatusNotFound, err.Error())
		case errors.Is(err, domain.ErrAlreadyResolved):
			httpx.WriteError(w, http.StatusConflict, err.Error())
		default:
			httpx.WriteError(w, http.StatusInternalServerError, "failed to resolve exception")
		}
		return
	}
	httpx.WriteJSON(w, http.StatusOK, resolved)
}
