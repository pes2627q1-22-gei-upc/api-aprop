// Package cors_middleware builds the CORS policy of the API: the origins that can call it from a browser (the admin
// webapp among them, US #332).
package cors_middleware

import (
	"net/http"
	"slices"
	"strings"

	"github.com/rs/cors"

	"api-aprop/internal/handlers/requester"
)

// AnyOrigin allows every origin.
const AnyOrigin = "*"

// ParseOrigins joins comma separated lists of origins (e.g. CORS_ALLOWED_ORIGINS and CORS_ADMIN_ORIGINS), trimming
// spaces and trailing slashes and dropping empty or repeated entries.
func ParseOrigins(lists ...string) []string {
	var origins []string
	for _, list := range lists {
		for _, origin := range strings.Split(list, ",") {
			origin = strings.TrimRight(strings.TrimSpace(origin), "/")
			if origin != "" && !slices.Contains(origins, origin) {
				origins = append(origins, origin)
			}
		}
	}
	return origins
}

// New returns the CORS middleware for the allowed origins. It must wrap the auth middleware because browsers send the
// preflight request without the token. Requests without an Origin header (mobile app, curl) are not affected. The admin
// webapp sends the Firebase token in the Authorization header, not in cookies, so credentials are not allowed.
func New(allowedOrigins []string) func(http.Handler) http.Handler {
	return cors.New(cors.Options{
		AllowedOrigins: allowedOrigins,
		AllowedMethods: []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete},
		AllowedHeaders: []string{"Authorization", "Content-Type", requester.UserIDHeader},
		MaxAge:         600, // seconds the browser caches the preflight response
	}).Handler
}
