package notification_handler

import (
	"fmt"
	"net/http"
	"strconv"

	"api-aprop/internal/handlers/language"
	"api-aprop/internal/handlers/requester"
	"api-aprop/internal/handlers/response"
	"api-aprop/internal/models/notification_model"
	"api-aprop/internal/models/user_model"
	"api-aprop/internal/services/notification_service"
	"api-aprop/internal/services/translation_service"
)

type NotificationHandler struct {
	notificationService notification_service.Service
	resolver            requester.Resolver
	translator          translation_service.Service // optional: without it the notifications keep their stored Catalan text
}

func NewNotificationHandler(notificationService notification_service.Service) *NotificationHandler {
	return &NotificationHandler{notificationService: notificationService}
}

// WithResolver sets the requester resolver used when resolving the user's preferred language.
func (h *NotificationHandler) WithResolver(r requester.Resolver) *NotificationHandler {
	h.resolver = r
	return h
}

// WithTranslator sets the service that writes the notifications in the language of ?lang= or of the user: it translates
// event-title, event-schedule and the Administracio texts and writes the fixed texts in that language (Taiga #395).
func (h *NotificationHandler) WithTranslator(t translation_service.Service) *NotificationHandler {
	h.translator = t
	return h
}

func (h *NotificationHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /notifications/{id}", h.GetNotification)
	mux.HandleFunc("GET /notifications/user/{id}", h.GetUserNotifications)
	mux.HandleFunc("POST /notifications/{id}/read", h.ReadNotification)
	mux.HandleFunc("POST /notifications/user/{id}/read", h.ReadUserNotifications)
	mux.HandleFunc("GET /notificationtypes", h.GetNotificationTypes)
}

func (h *NotificationHandler) GetNotification(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		response.WriteError(w, http.StatusBadRequest, "invalid notification id")
		return
	}
	lang, ok := language.Resolve(w, r, h.translator, h.resolver)
	if !ok {
		return
	}

	notif, err := h.notificationService.GetNotification(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	if h.translator != nil {
		translated := h.translator.TranslateNotifications(r.Context(), lang, []notification_model.Notification{notif})
		if len(translated) > 0 {
			notif = translated[0]
		}
	}
	response.WriteJSON(w, http.StatusOK, notif)
}

func (h *NotificationHandler) GetNotificationTypes(w http.ResponseWriter, r *http.Request) {
	types, err := h.notificationService.GetNotificationTypes()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	response.WriteJSON(w, http.StatusOK, types)
}

// TODO(DP-011): {id} is not checked against the requester, so any signed in user can read (and mark as
// read) the notifications of another user. It should use requester.ID like the other handlers.
func (h *NotificationHandler) GetUserNotifications(w http.ResponseWriter, r *http.Request) {
	tmp := r.PathValue("id")
	id, err := user_model.ParseID(tmp)
	if err != nil {
		response.WriteError(w, http.StatusBadRequest, "invalid user id")
		return
	}
	lang, ok := language.Resolve(w, r, h.translator, h.resolver)
	if !ok {
		return
	}
	params := map[string]any{}
	params["filterType"] = r.URL.Query().Get("filterType")

	notifs, err := h.notificationService.GetUserNotifications(id, params)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	if h.translator != nil {
		notifs = h.translator.TranslateNotifications(r.Context(), lang, notifs)
	}
	response.WriteJSON(w, http.StatusOK, notifs)
}

func (h *NotificationHandler) ReadNotification(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		response.WriteError(w, http.StatusBadRequest, "invalid notification id")
		return
	}

	err = h.notificationService.ReadNotification(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	response.WriteJSON(w, http.StatusOK, struct {
		Message string `json:"message"`
	}{Message: fmt.Sprintf("notification %d read", id)})
}

func (h *NotificationHandler) ReadUserNotifications(w http.ResponseWriter, r *http.Request) {
	tmp := r.PathValue("id")
	id, err := user_model.ParseID(tmp)
	if err != nil {
		response.WriteError(w, http.StatusBadRequest, "invalid user id")
		return
	}

	err = h.notificationService.ReadUserNotifications(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	response.WriteJSON(w, http.StatusOK, struct {
		Message string `json:"message"`
	}{Message: fmt.Sprintf("notifications of user %s read", id)})
}
