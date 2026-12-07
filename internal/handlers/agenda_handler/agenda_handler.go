package agenda_handler

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"api-aprop/internal/clients/google_calendar_client"
	"api-aprop/internal/handlers/requester"
	"api-aprop/internal/handlers/response"
	"api-aprop/internal/models/user_model"
	"api-aprop/internal/services/calendar_export_service"
)

type exportRequest struct {
	AccessToken string `json:"access-token"`
}

const maxRequestBodyBytes = 4 << 10

// AgendaHandler exports the authenticated user's agenda.
type AgendaHandler struct {
	service  calendar_export_service.Service
	resolver requester.Resolver
}

func NewAgendaHandler(service calendar_export_service.Service, resolver requester.Resolver) *AgendaHandler {
	return &AgendaHandler{service: service, resolver: resolver}
}

// RegisterRoutes registers the agenda endpoints.
func (h *AgendaHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /users/me/agenda/export-google", h.ExportGoogle)
}

// ExportGoogle handles POST /users/me/agenda/export-google.
func (h *AgendaHandler) ExportGoogle(w http.ResponseWriter, r *http.Request) {
	userID, ok := requester.ID(w, r, h.resolver)
	if !ok {
		return
	}
	token, ok := accessToken(w, r)
	if !ok {
		return
	}
	result, err := h.service.ExportToGoogle(r.Context(), userID, token)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	response.WriteJSON(w, http.StatusOK, result)
}

func accessToken(w http.ResponseWriter, r *http.Request) (string, bool) {
	var body exportRequest
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&body); err != nil && !errors.Is(err, io.EOF) {
		response.WriteError(w, http.StatusBadRequest, "invalid request body")
		return "", false
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		response.WriteError(w, http.StatusBadRequest, "invalid request body")
		return "", false
	}
	token := strings.TrimSpace(body.AccessToken)
	if token == "" {
		response.WriteError(w, http.StatusBadRequest, "missing access-token")
		return "", false
	}
	return token, true
}

func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, user_model.ErrInvalidID):
		response.WriteError(w, http.StatusBadRequest, "invalid user id")
	case errors.Is(err, google_calendar_client.ErrMissingToken):
		response.WriteError(w, http.StatusBadRequest, "missing access-token")
	case errors.Is(err, google_calendar_client.ErrUnauthorized):
		slog.Error("google calendar rejected access token", "error", err)
		response.WriteError(w, http.StatusUnauthorized, "google token rejected")
	case errors.Is(err, calendar_export_service.ErrGoogleCalendar):
		slog.Error("google calendar export failed", "error", err)
		response.WriteError(w, http.StatusBadGateway, "google calendar export failed")
	default:
		slog.Error("internal error", "error", err)
		response.WriteError(w, http.StatusInternalServerError, "internal server error")
	}
}
