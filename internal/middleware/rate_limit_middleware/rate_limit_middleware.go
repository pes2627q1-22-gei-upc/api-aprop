package rate_limit_middleware

import (
	"math"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"api-aprop/internal/handlers/response"
	"api-aprop/internal/middleware/auth_middleware"
)

// TooManyRequestsMessage is the error of the 429 responses.
const TooManyRequestsMessage = "too many requests, try again later"

// KeyFunc returns whom a request is counted for.
type KeyFunc func(*http.Request) string

// Rule gives the requests to one endpoint (exact method and path) a limiter of their own. A path segment between
// braces, like {id} in /events/{id}, matches any non-empty segment.
type Rule struct {
	Method  string
	Path    string
	Limiter *Limiter
}

func (rule Rule) matches(r *http.Request) bool {
	if r.Method != rule.Method {
		return false
	}
	pattern, path := strings.Split(rule.Path, "/"), strings.Split(r.URL.Path, "/")
	if len(pattern) != len(path) {
		return false
	}
	for i, want := range pattern {
		if strings.HasPrefix(want, "{") && strings.HasSuffix(want, "}") {
			if path[i] == "" {
				return false
			}
		} else if want != path[i] {
			return false
		}
	}
	return true
}

// New counts every request with the limiter.
func New(limiter *Limiter, key KeyFunc) func(http.Handler) http.Handler {
	return ByRoute(limiter, key)
}

// UserLimits is the rate limit of the router (after the auth middleware): per user, with limits of their own for the
// endpoints that call Groq (the assistant and the creation and edition of events) and for the login.
// now is the clock (time.Now; tests pass a fixed one).
func UserLimits(clientIP KeyFunc, now func() time.Time) func(http.Handler) http.Handler {
	eventWrite := NewLimiter(EventWritePolicy, now) // creating and editing share the bucket
	return ByRoute(
		NewLimiter(UserPolicy, now),
		UserOrIP(clientIP),
		Rule{Method: http.MethodPost, Path: "/assistant/messages", Limiter: NewLimiter(AssistantPolicy, now)},
		Rule{Method: http.MethodPost, Path: "/auth/sync", Limiter: NewLimiter(LoginPolicy, now)},
		Rule{Method: http.MethodPost, Path: "/events", Limiter: eventWrite},
		Rule{Method: http.MethodPut, Path: "/events/{id}", Limiter: eventWrite},
	)
}

// ByRoute counts each request with the limiter of the first rule that matches its method and path, or with fallback.
// The buckets of the rules and the fallback are apart: a message to the assistant does not use up the general limit.
// The rejected requests are not logged, so a flood of requests cannot flood the logs too.
func ByRoute(fallback *Limiter, key KeyFunc, rules ...Rule) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			limiter := fallback
			for _, rule := range rules {
				if rule.matches(r) {
					limiter = rule.Limiter
					break
				}
			}
			if ok, retryAfter := limiter.Allow(key(r)); !ok {
				WriteTooManyRequests(w, retryAfter)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// WriteTooManyRequests answers 429 with Retry-After in whole seconds (at least 1).
func WriteTooManyRequests(w http.ResponseWriter, retryAfter time.Duration) {
	seconds := max(int(math.Ceil(retryAfter.Seconds())), 1)
	w.Header().Set("Retry-After", strconv.Itoa(seconds))
	response.WriteError(w, http.StatusTooManyRequests, TooManyRequestsMessage)
}

// ClientIP returns the IP of the client. With trustProxy it takes the last address of X-Forwarded-For, the one added
// by the reverse proxy in front of the API (the first ones are sent by the client and can be forged); only use it
// when there is exactly one proxy and the API cannot be reached without it (TODO(DP-071)). Without trustProxy, or
// without a valid header, it uses the address of the TCP connection.
// IPv6 addresses are grouped by their /64 prefix, the block a single client usually gets.
func ClientIP(trustProxy bool) KeyFunc {
	return func(r *http.Request) string {
		if trustProxy {
			if forwarded := r.Header.Values("X-Forwarded-For"); len(forwarded) > 0 {
				last := forwarded[len(forwarded)-1]
				if i := strings.LastIndexByte(last, ','); i >= 0 {
					last = last[i+1:]
				}
				if addr, err := netip.ParseAddr(strings.TrimSpace(last)); err == nil {
					return "ip:" + groupAddr(addr)
				}
			}
		}
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			host = r.RemoteAddr
		}
		if addr, err := netip.ParseAddr(host); err == nil {
			return "ip:" + groupAddr(addr)
		}
		return "ip:" + host
	}
}

// groupAddr returns the IPv4 address, or the /64 prefix of an IPv6 address.
func groupAddr(addr netip.Addr) string {
	addr = addr.Unmap().WithZone("")
	if addr.Is4() {
		return addr.String()
	}
	prefix, err := addr.Prefix(64)
	if err != nil {
		return addr.String()
	}
	return prefix.String()
}

// UserOrIP counts the requests of a user authenticated by the auth middleware by its Firebase UID, so a user is
// limited from any network. Without a user in the context (local development without Firebase) it falls back to ip.
func UserOrIP(ip KeyFunc) KeyFunc {
	return func(r *http.Request) string {
		if user, ok := auth_middleware.UserFromContext(r.Context()); ok && user.UID != "" {
			return "user:" + user.UID
		}
		return ip(r)
	}
}
