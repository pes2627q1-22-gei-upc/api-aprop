// Package cors_middleware builds the CORS policy of the API: the origins that can call it from a browser (the admin
// webapp among them, US #332). Only the configured origins are allowed: there is no wildcard.
package cors_middleware

import (
	"net/http"
	"slices"
	"strings"

	"github.com/rs/cors"

	"api-aprop/internal/handlers/requester"
)

// AnyOrigin is the wildcard origin. It is not accepted: ParseOrigins drops it so that the API never answers with
// Access-Control-Allow-Origin: *.
const AnyOrigin = "*"

// ParseOrigins joins comma separated lists of origins (e.g. CORS_ALLOWED_ORIGINS and CORS_ADMIN_ORIGINS), trimming
// spaces and trailing slashes, lowercasing them and dropping empty or repeated entries. Entries containing the
// wildcard are dropped too; wildcardIgnored reports it so the caller can warn.
func ParseOrigins(lists ...string) (origins []string, wildcardIgnored bool) {
	for _, list := range lists {
		for _, origin := range strings.Split(list, ",") {
			origin = strings.ToLower(strings.TrimRight(strings.TrimSpace(origin), "/"))
			switch {
			case origin == "":
			case strings.Contains(origin, AnyOrigin):
				wildcardIgnored = true
			case !slices.Contains(origins, origin):
				origins = append(origins, origin)
			}
		}
	}
	return origins, wildcardIgnored
}

// New returns the CORS middleware for the allowed origins. It must wrap the auth middleware because browsers send the
// preflight request without the token. Requests without an Origin header (mobile app, curl) are not affected. The admin
// webapp sends the Firebase token in the Authorization header, not in cookies, so credentials are not allowed.
// With no origins no browser origin is allowed (rs/cors would read an empty list as "allow any origin").
func New(allowedOrigins []string) func(http.Handler) http.Handler {
	allowed := slices.Clone(allowedOrigins)
	return cors.New(cors.Options{
		// AllowOriginFunc instead of AllowedOrigins: exact match only, and an empty list allows nothing
		AllowOriginFunc: func(origin string) bool { return slices.Contains(allowed, strings.ToLower(origin)) },
		AllowedMethods:  []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete},
		AllowedHeaders:  []string{"Authorization", "Content-Type", requester.UserIDHeader},
		// The webapp can read how long to wait after a 429 (issue #290)
		ExposedHeaders: []string{"Retry-After"},
		MaxAge:         600, // seconds the browser caches the preflight response
	}).Handler
}
