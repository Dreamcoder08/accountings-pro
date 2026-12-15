package httpadapter

import (
	"errors"
	"net/http"

	"github.com/accountings-pro/api/internal/platform/httpx"
	"github.com/accountings-pro/api/internal/templates/application"
	"github.com/accountings-pro/api/internal/templates/domain"
)

type Handler struct {
	service *application.Service
}

type listResponse struct {
	Items []domain.Template `json:"items"`
}

func NewHandler(service *application.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/templates", h.list)
	mux.HandleFunc("POST /api/v1/templates", h.create)
	mux.HandleFunc("GET /api/v1/templates/{id}", h.getByID)
	mux.HandleFunc("PUT /api/v1/templates/{id}", h.update)
	mux.HandleFunc("DELETE /api/v1/templates/{id}", h.delete)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	category := domain.Category(r.URL.Query().Get("category"))
	items, err := h.service.ListTemplates(r.Context(), category)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidCategory) {
			httpx.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		httpx.WriteError(w, http.StatusInternalServerError, "failed to list templates")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, listResponse{Items: items})
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	input, err := httpx.DecodeJSON[application.CreateTemplateInput](r)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid request payload")
		return
	}
	created, err := h.service.CreateTemplate(r.Context(), input)
	if err != nil {
		if isDomainValidationError(err) {
			httpx.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		httpx.WriteError(w, http.StatusInternalServerError, "failed to create template")
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, created)
}

func (h *Handler) getByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	tpl, err := h.service.GetTemplate(r.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			httpx.WriteError(w, http.StatusNotFound, err.Error())
			return
		}
		httpx.WriteError(w, http.StatusInternalServerError, "failed to fetch template")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, tpl)
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	input, err := httpx.DecodeJSON[application.UpdateTemplateInput](r)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid request payload")
		return
	}
	updated, err := h.service.UpdateTemplate(r.Context(), id, input)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			httpx.WriteError(w, http.StatusNotFound, err.Error())
			return
		}
		if isDomainValidationError(err) {
			httpx.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		httpx.WriteError(w, http.StatusInternalServerError, "failed to update template")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, updated)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := h.service.DeleteTemplate(r.Context(), id); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			httpx.WriteError(w, http.StatusNotFound, err.Error())
			return
		}
		httpx.WriteError(w, http.StatusInternalServerError, "failed to delete template")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func isDomainValidationError(err error) bool {
	return errors.Is(err, domain.ErrEmptyTitle) ||
		errors.Is(err, domain.ErrEmptyDescription) ||
		errors.Is(err, domain.ErrInvalidCategory) ||
		errors.Is(err, domain.ErrInvalidTier) ||
		errors.Is(err, domain.ErrInvalidFormat)
}
