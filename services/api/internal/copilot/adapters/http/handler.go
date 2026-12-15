package httpadapter

import (
	"errors"
	"net/http"

	"github.com/accountings-pro/api/internal/copilot/application"
	"github.com/accountings-pro/api/internal/copilot/domain"
	"github.com/accountings-pro/api/internal/platform/httpx"
)

type Handler struct {
	service *application.Service
}

func NewHandler(service *application.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/copilot/assist", h.assist)
}

func (h *Handler) assist(w http.ResponseWriter, r *http.Request) {
	req, err := httpx.DecodeJSON[domain.AssistRequest](r)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid copilot request payload")
		return
	}
	resp, err := h.service.Assist(r.Context(), req)
	if err != nil {
		if errors.Is(err, domain.ErrEmptyPrompt) {
			httpx.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		httpx.WriteError(w, http.StatusInternalServerError, "copilot engine failed")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, resp)
}
