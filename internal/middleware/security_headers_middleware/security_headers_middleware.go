// Package security_headers_middleware adds the security headers recommended for a JSON REST API (OWASP REST Security
// Cheat Sheet) to every response.
package security_headers_middleware

import "net/http"

// Headers are the security headers of every response. Cache-Control is a default: a handler that sets its own value
// before writing the response overrides it.
// TODO(DP-062): no-store for every endpoint and no Strict-Transport-Security (TLS ends at the proxy).
var Headers = map[string]string{
	// Browsers must not guess the type of a response from its body (MIME sniffing).
	"X-Content-Type-Options": "nosniff",
	// The responses carry personal data behind a token: neither the browser nor shared caches can keep them.
	"Cache-Control": "no-store",
	// The API returns no HTML: it cannot load anything nor be framed.
	"Content-Security-Policy": "default-src 'none'; frame-ancestors 'none'",
	"X-Frame-Options":         "DENY",
	"Referrer-Policy":         "no-referrer",
}

// New returns the middleware. It must wrap every handler of the server (also the ones outside the router, such as the
// CORS preflight and the public password reset) so that no response skips it.
func New() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := w.Header()
			for name, value := range Headers {
				h.Set(name, value)
			}
			next.ServeHTTP(w, r)
		})
	}
}
