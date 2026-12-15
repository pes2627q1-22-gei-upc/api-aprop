package response

import (
	"encoding/json"
	"log"
	"net/http"
)

type ApiError struct {
	Error string `json:"error"`
}

// WriteJSON writes v as JSON. The encoder keeps its default HTML escaping, so <, > and & in any
// user text go out as JSON unicode escapes (u003c, u003e, u0026) and cannot become markup if a client puts the raw
// response into a page (#299). Clients that render the decoded text in HTML (the moderation webapp,
// e-mails) must still escape it themselves.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("encode response: %v", err)
	}
}

func WriteError(w http.ResponseWriter, status int, msg string) {
	WriteJSON(w, status, ApiError{Error: msg})
}
