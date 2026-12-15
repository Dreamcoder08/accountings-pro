package httpadapter

import (
	"net/http"

	"github.com/accountings-pro/api/internal/briefing/application"
	"github.com/accountings-pro/api/internal/platform/httpx"
)

type Handler struct {
	service *application.Service
}

func NewHandler(service *application.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/briefing", h.getBriefing)
}

func (h *Handler) getBriefing(w http.ResponseWriter, r *http.Request) {
	briefing, err := h.service.GetExecutiveBriefing(r.Context())
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "failed to compute executive briefing")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, briefing)
}
