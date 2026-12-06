package admin_handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"api-aprop/internal/handlers/response"
	"api-aprop/internal/models/moderation_model"
	"api-aprop/internal/services/moderation_service"
)

// ListUnofficialEvents handles GET /admin/events/unofficial?status=&q=&flagged=&image-scanned=&pageNum=&pageSize=: the
// backlog of unofficial events (US #335). status is Pending (default), Approved, Withdrawn or all. flagged=true keeps the
// events with a text or image alert, highest risk first (priority list, US #306 and #307); image-scanned=false keeps the
// events whose image the webapp still has to analyse.
func (h *AdminHandler) ListUnofficialEvents(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	filter := moderation_model.EventFilter{ReviewStatus: moderation_model.ReviewPending, Query: query.Get("q")}
	if status := query.Get("status"); status != "" {
		switch parsed, ok := moderation_service.ParseReviewStatus(status); {
		case status == "all":
			filter.ReviewStatus = ""
		case ok:
			filter.ReviewStatus = parsed
		default:
			response.WriteError(w, http.StatusBadRequest, "invalid status: use Pending, Approved, Withdrawn or all")
			return
		}
	}
	var ok bool
	if filter.OnlyFlagged, ok = boolQueryParam(w, query.Get("flagged"), "flagged"); !ok {
		return
	}
	if value := query.Get("image-scanned"); value != "" {
		scanned, ok := boolQueryParam(w, value, "image-scanned")
		if !ok {
			return
		}
		filter.ImageScanned = &scanned
	}
	if filter.PageNum, ok = intQueryParam(w, query.Get("pageNum"), "pageNum"); !ok {
		return
	}
	if filter.PageSize, ok = intQueryParam(w, query.Get("pageSize"), "pageSize"); !ok {
		return
	}

	page, err := h.moderation.ListUnofficialEvents(r.Context(), filter)
	if err != nil {
		writeModerationError(w, err)
		return
	}
	response.WriteJSON(w, http.StatusOK, page)
}

// GetUnofficialEvent handles GET /admin/events/{id}: the moderation card of an unofficial event, with its reports.
func (h *AdminHandler) GetUnofficialEvent(w http.ResponseWriter, r *http.Request) {
	id, ok := eventID(w, r)
	if !ok {
		return
	}
	detail, err := h.moderation.GetUnofficialEvent(r.Context(), id)
	if err != nil {
		writeModerationError(w, err)
		return
	}
	response.WriteJSON(w, http.StatusOK, detail)
}

// ApproveEvent handles POST /admin/events/{id}/approve: the event is reviewed and leaves the backlog (R14).
func (h *AdminHandler) ApproveEvent(w http.ResponseWriter, r *http.Request) {
	admin, ok := currentAdmin(w, r)
	if !ok {
		return
	}
	id, ok := eventID(w, r)
	if !ok {
		return
	}
	event, err := h.moderation.ApproveEvent(r.Context(), admin, id)
	if err != nil {
		writeModerationError(w, err)
		return
	}
	response.WriteJSON(w, http.StatusOK, event)
}

// WithdrawEvent handles POST /admin/events/{id}/withdraw with body {"reason": "..."}: the event is withdrawn (Retirat)
// with an ex officio report and its users are notified (R7, R14, R15).
func (h *AdminHandler) WithdrawEvent(w http.ResponseWriter, r *http.Request) {
	admin, ok := currentAdmin(w, r)
	if !ok {
		return
	}
	id, ok := eventID(w, r)
	if !ok {
		return
	}
	var body struct {
		Reason *string `json:"reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Reason == nil {
		response.WriteError(w, http.StatusBadRequest, `invalid body, expected {"reason": "..."}`)
		return
	}
	withdrawal, err := h.moderation.WithdrawEvent(r.Context(), admin, id, *body.Reason)
	if err != nil {
		writeModerationError(w, err)
		return
	}
	response.WriteJSON(w, http.StatusOK, withdrawal)
}

// ScanImage handles POST /admin/events/{id}/image-scan with the nsfwjs analysis that the webapp made of the image of the
// event: {"image": "<analysed URL>", "predictions": [{"class-name": "Porn", "probability": 0.93}, ...]} (US #307, R14).
func (h *AdminHandler) ScanImage(w http.ResponseWriter, r *http.Request) {
	admin, ok := currentAdmin(w, r)
	if !ok {
		return
	}
	id, ok := eventID(w, r)
	if !ok {
		return
	}
	var scan moderation_model.ImageScan
	if err := json.NewDecoder(r.Body).Decode(&scan); err != nil {
		response.WriteError(w, http.StatusBadRequest, `invalid body, expected {"image": "...", "predictions": [{"class-name": "...", "probability": 0.0}]}`)
		return
	}
	event, err := h.moderation.ScanImage(r.Context(), admin, id, scan)
	if err != nil {
		writeModerationError(w, err)
		return
	}
	response.WriteJSON(w, http.StatusOK, event)
}

func eventID(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		response.WriteError(w, http.StatusBadRequest, "invalid event id")
		return 0, false
	}
	return id, true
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

// rootError returns the message of the moderation rule that err breaks, without the wrapping context.
func rootError(err error) string {
	for _, rule := range []error{
		moderation_service.ErrOwnEvent, moderation_service.ErrSelfModeration, moderation_service.ErrTargetIsAdmin,
		moderation_service.ErrOwnReport, moderation_service.ErrUserDeactivated, moderation_service.ErrUserNotDeactivated,
		moderation_service.ErrReportResolved,
	} {
		if errors.Is(err, rule) {
			return rule.Error()
		}
	}
	return err.Error()
}

// boolQueryParam reads an optional boolean query parameter (false when missing). It writes a 400 when it is not a
// boolean.
func boolQueryParam(w http.ResponseWriter, value, name string) (bool, bool) {
	if value == "" {
		return false, true
	}
	b, err := strconv.ParseBool(value)
	if err != nil {
		response.WriteError(w, http.StatusBadRequest, "invalid "+name+": use true or false")
		return false, false
	}
	return b, true
}

// writeModerationError maps moderation service errors to HTTP responses.
func writeModerationError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, moderation_service.ErrInvalidEventID):
		response.WriteError(w, http.StatusBadRequest, "invalid event id")
	case errors.Is(err, moderation_service.ErrInvalidUserID):
		response.WriteError(w, http.StatusBadRequest, "invalid user id")
	case errors.Is(err, moderation_service.ErrInvalidFilter), errors.Is(err, moderation_service.ErrInvalidReason),
		errors.Is(err, moderation_service.ErrInvalidScan), errors.Is(err, moderation_service.ErrInvalidDecision):
		response.WriteError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, moderation_service.ErrOwnEvent), errors.Is(err, moderation_service.ErrSelfModeration),
		errors.Is(err, moderation_service.ErrTargetIsAdmin), errors.Is(err, moderation_service.ErrOwnReport):
		response.WriteError(w, http.StatusForbidden, rootError(err))
	case errors.Is(err, moderation_service.ErrEventNotFound):
		response.WriteError(w, http.StatusNotFound, "event not found")
	case errors.Is(err, moderation_service.ErrUserNotFound):
		response.WriteError(w, http.StatusNotFound, "user not found")
	case errors.Is(err, moderation_service.ErrReportNotFound):
		response.WriteError(w, http.StatusNotFound, "report not found")
	case errors.Is(err, moderation_service.ErrUserDeactivated), errors.Is(err, moderation_service.ErrUserNotDeactivated),
		errors.Is(err, moderation_service.ErrReportResolved):
		response.WriteError(w, http.StatusConflict, rootError(err))
	case errors.Is(err, moderation_service.ErrEventWithdrawn):
		response.WriteError(w, http.StatusConflict, moderation_service.ErrEventWithdrawn.Error())
	case errors.Is(err, moderation_service.ErrImageChanged):
		response.WriteError(w, http.StatusConflict, moderation_service.ErrImageChanged.Error())
	case errors.Is(err, moderation_service.ErrNotUnofficial):
		response.WriteError(w, http.StatusUnprocessableEntity, moderation_service.ErrNotUnofficial.Error())
	default:
		log.Printf("internal error: %v", err)
		response.WriteError(w, http.StatusInternalServerError, "internal server error")
	}
}
