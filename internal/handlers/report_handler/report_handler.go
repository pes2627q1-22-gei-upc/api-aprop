// Package report_handler has the endpoints of the reports (Denúncia): the app makes them (US #41) and the moderators of
// the admin webapp list them (US #44).
package report_handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"api-aprop/internal/handlers/requester"
	"api-aprop/internal/handlers/response"
	"api-aprop/internal/models/report_model"
	"api-aprop/internal/models/user_model"
	"api-aprop/internal/services/report_service"
)

type ReportHandler struct {
	service  report_service.Service
	resolver requester.Resolver
}

func NewReportHandler(service report_service.Service, resolver requester.Resolver) *ReportHandler {
	return &ReportHandler{service: service, resolver: resolver}
}

// RegisterRoutes registers the endpoints of the app (any signed in user).
func (h *ReportHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /reports/users", h.ReportUser)
	mux.HandleFunc("POST /reports/events", h.ReportEvent)
}

// AdminRoutes returns the endpoints of the moderators, to register with router.NewAdminGroup.
func (h *ReportHandler) AdminRoutes() AdminRoutes {
	return AdminRoutes{h: h}
}

// AdminRoutes registers the endpoints of the reports in the admin webapp (/admin/reports).
type AdminRoutes struct {
	h *ReportHandler
}

func (a AdminRoutes) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /admin/reports", a.h.ListReports)
	mux.HandleFunc("GET /admin/reports/{id}", a.h.GetReport)
}

// ReportUser handles POST /reports/users with body {"user-id": "<uuid>", "reason": "..."}. Responds 201 with the report.
func (h *ReportHandler) ReportUser(w http.ResponseWriter, r *http.Request) {
	reporterID, ok := requester.ID(w, r, h.resolver)
	if !ok {
		return
	}
	var body struct {
		UserID *string `json:"user-id"`
		Reason *string `json:"reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.UserID == nil || body.Reason == nil {
		response.WriteError(w, http.StatusBadRequest, `invalid body, expected {"user-id": "<uuid>", "reason": "..."}`)
		return
	}
	report, err := h.service.ReportUser(r.Context(), reporterID, *body.UserID, *body.Reason)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	response.WriteJSON(w, http.StatusCreated, report)
}

// ReportEvent handles POST /reports/events with body {"event-id": 12, "reason": "..."}. Responds 201 with the report.
func (h *ReportHandler) ReportEvent(w http.ResponseWriter, r *http.Request) {
	reporterID, ok := requester.ID(w, r, h.resolver)
	if !ok {
		return
	}
	var body struct {
		EventID *int    `json:"event-id"`
		Reason  *string `json:"reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.EventID == nil || body.Reason == nil {
		response.WriteError(w, http.StatusBadRequest, `invalid body, expected {"event-id": 12, "reason": "..."}`)
		return
	}
	report, err := h.service.ReportEvent(r.Context(), reporterID, *body.EventID, *body.Reason)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	response.WriteJSON(w, http.StatusCreated, report)
}

// ListReports handles GET /admin/reports?state=&type=&event-id=&user-id=&pageNum=&pageSize=. Every filter is optional.
func (h *ReportHandler) ListReports(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	var filter report_model.Filter
	var ok bool
	if value := query.Get("state"); value != "" {
		if filter.State, ok = report_service.ParseState(value); !ok {
			response.WriteError(w, http.StatusBadRequest, "invalid state: use Pending, Accepted or Rejected")
			return
		}
	}
	if value := query.Get("type"); value != "" {
		if filter.Type, ok = report_service.ParseType(value); !ok {
			response.WriteError(w, http.StatusBadRequest, "invalid type: use User or Event")
			return
		}
	}
	if value := query.Get("user-id"); value != "" {
		id, err := user_model.ParseID(value)
		if err != nil {
			response.WriteError(w, http.StatusBadRequest, "invalid user-id")
			return
		}
		filter.InvolvedUser = id
	}
	for _, param := range []struct {
		name   string
		target *int
	}{{"event-id", &filter.EventID}, {"pageNum", &filter.PageNum}, {"pageSize", &filter.PageSize}} {
		if *param.target, ok = intQueryParam(w, query.Get(param.name), param.name); !ok {
			return
		}
	}

	page, err := h.service.ListReports(r.Context(), filter)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	response.WriteJSON(w, http.StatusOK, page)
}

// GetReport handles GET /admin/reports/{id}.
func (h *ReportHandler) GetReport(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		response.WriteError(w, http.StatusBadRequest, "invalid report id")
		return
	}
	report, err := h.service.GetReport(r.Context(), id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	response.WriteJSON(w, http.StatusOK, report)
}

// intQueryParam reads an optional integer query parameter (0 when missing). It writes a 400 when it is not a number.
func intQueryParam(w http.ResponseWriter, value, name string) (int, bool) {
	if value == "" {
		return 0, true
	}
	n, err := strconv.Atoi(value)
	if err != nil {
		response.WriteError(w, http.StatusBadRequest, "invalid "+name)
		return 0, false
	}
	return n, true
}

// writeServiceError maps report service errors to HTTP responses.
func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, report_service.ErrInvalidUserID):
		response.WriteError(w, http.StatusBadRequest, "invalid user id")
	case errors.Is(err, report_service.ErrInvalidEventID):
		response.WriteError(w, http.StatusBadRequest, "invalid event id")
	case errors.Is(err, report_service.ErrInvalidReason), errors.Is(err, report_service.ErrInvalidFilter):
		response.WriteError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, report_service.ErrSelfReport):
		response.WriteError(w, http.StatusBadRequest, report_service.ErrSelfReport.Error())
	case errors.Is(err, report_service.ErrOwnEvent):
		response.WriteError(w, http.StatusBadRequest, report_service.ErrOwnEvent.Error())
	case errors.Is(err, report_service.ErrUserNotFound):
		response.WriteError(w, http.StatusNotFound, "user not found")
	case errors.Is(err, report_service.ErrEventNotFound):
		response.WriteError(w, http.StatusNotFound, "event not found")
	case errors.Is(err, report_service.ErrReportNotFound):
		response.WriteError(w, http.StatusNotFound, "report not found")
	case errors.Is(err, report_service.ErrNotReportable):
		response.WriteError(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, report_service.ErrAlreadyReported):
		response.WriteError(w, http.StatusConflict, report_service.ErrAlreadyReported.Error())
	default:
		log.Printf("internal error: %v", err)
		response.WriteError(w, http.StatusInternalServerError, "internal server error")
	}
}
