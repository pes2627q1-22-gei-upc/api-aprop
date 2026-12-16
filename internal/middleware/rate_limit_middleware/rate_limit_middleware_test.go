package rate_limit_middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"api-aprop/internal/clients/firebase_client"
	"api-aprop/internal/handlers/response"
	"api-aprop/internal/middleware/auth_middleware"
)

// userLimits wires the policies of the router like cmd/app/main.go does.
func userLimits(c *clock) func(http.Handler) http.Handler {
	return UserLimits(ClientIP(false), c.Now)
}

// countingHandler answers 200 to GET and 201 to POST and counts the requests that reach it.
func countingHandler(calls *atomic.Int32) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Method == http.MethodPost {
			w.WriteHeader(http.StatusCreated)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
}

func requestAs(uid, method, path string) *http.Request {
	r := httptest.NewRequest(method, path, nil)
	r.RemoteAddr = "203.0.113.7:51000"
	if uid != "" {
		r = r.WithContext(auth_middleware.ContextWithUser(r.Context(), firebase_client.User{UID: uid}))
	}
	return r
}

// sendConcurrently sends n copies of the request at once and counts the status codes.
func sendConcurrently(h http.Handler, n int, newRequest func() *http.Request) (map[int]int, []*httptest.ResponseRecorder) {
	var wg sync.WaitGroup
	var mu sync.Mutex
	codes := map[int]int{}
	var limited []*httptest.ResponseRecorder
	for range n {
		wg.Go(func() {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, newRequest())
			mu.Lock()
			defer mu.Unlock()
			codes[rec.Code]++
			if rec.Code == http.StatusTooManyRequests {
				limited = append(limited, rec)
			}
		})
	}
	wg.Wait()
	return codes, limited
}

func checkTooManyRequests(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	if rec.Header().Get("Retry-After") == "" {
		t.Error("429 without Retry-After")
	}
	var body response.ApiError
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body.Error != TooManyRequestsMessage {
		t.Errorf("body = %q, want the JSON error %q", rec.Body.String(), TooManyRequestsMessage)
	}
}

// Reproduction of issue #290: 30 concurrent GET /events of a signed in user all answered 200.
func TestIssue290_ConcurrentEventsAreLimitedPerUser(t *testing.T) {
	var calls atomic.Int32
	h := userLimits(newClock())(countingHandler(&calls))

	codes, limited := sendConcurrently(h, 30, func() *http.Request { return requestAs("uid-1", http.MethodGet, "/events") })

	if codes[http.StatusOK] != UserPolicy.Burst || codes[http.StatusTooManyRequests] != 30-UserPolicy.Burst {
		t.Fatalf("codes = %v, want %d x 200 and %d x 429", codes, UserPolicy.Burst, 30-UserPolicy.Burst)
	}
	if int(calls.Load()) != UserPolicy.Burst {
		t.Errorf("handler calls = %d, want %d: a 429 must not reach the handler", calls.Load(), UserPolicy.Burst)
	}
	checkTooManyRequests(t, limited[0])
	if got := limited[0].Header().Get("Retry-After"); got != "1" {
		t.Errorf("Retry-After = %q, want 1 (one request every 500 ms)", got)
	}
}

// Reproduction of issue #290: 10 concurrent POST /assistant/messages (each one calls Groq) answered 9 x 201.
func TestIssue290_ConcurrentAssistantMessagesAreLimitedPerUser(t *testing.T) {
	var calls atomic.Int32
	h := userLimits(newClock())(countingHandler(&calls))

	codes, limited := sendConcurrently(h, 10, func() *http.Request {
		return requestAs("uid-1", http.MethodPost, "/assistant/messages")
	})

	if codes[http.StatusCreated] != AssistantPolicy.Burst || codes[http.StatusTooManyRequests] != 10-AssistantPolicy.Burst {
		t.Fatalf("codes = %v, want %d x 201 and %d x 429", codes, AssistantPolicy.Burst, 10-AssistantPolicy.Burst)
	}
	if int(calls.Load()) != AssistantPolicy.Burst {
		t.Errorf("handler calls = %d, want %d: Groq must not be called for a 429", calls.Load(), AssistantPolicy.Burst)
	}
	checkTooManyRequests(t, limited[0])
	if got := limited[0].Header().Get("Retry-After"); got != "10" {
		t.Errorf("Retry-After = %q, want 10", got)
	}
}

func TestLimitsAreSeparatePerUserAndPerEndpoint(t *testing.T) {
	c := newClock()
	var calls atomic.Int32
	h := userLimits(c)(countingHandler(&calls))
	serve := func(r *http.Request) int {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, r)
		return rec.Code
	}

	for range AssistantPolicy.Burst {
		serve(requestAs("uid-1", http.MethodPost, "/assistant/messages"))
	}
	if code := serve(requestAs("uid-1", http.MethodPost, "/assistant/messages")); code != http.StatusTooManyRequests {
		t.Fatalf("assistant after the burst = %d, want 429", code)
	}
	// The assistant has its own bucket: the user can still use the rest of the API.
	if code := serve(requestAs("uid-1", http.MethodGet, "/assistant/conversation")); code != http.StatusOK {
		t.Errorf("GET /assistant/conversation = %d, want 200", code)
	}
	// Another user from the same IP is not affected.
	if code := serve(requestAs("uid-2", http.MethodPost, "/assistant/messages")); code != http.StatusCreated {
		t.Errorf("assistant of another user = %d, want 201", code)
	}
	// The login has its own limit.
	for range LoginPolicy.Burst {
		serve(requestAs("uid-1", http.MethodPost, "/auth/sync"))
	}
	if code := serve(requestAs("uid-1", http.MethodPost, "/auth/sync")); code != http.StatusTooManyRequests {
		t.Errorf("POST /auth/sync after the burst = %d, want 429", code)
	}

	c.Advance(AssistantPolicy.Interval)
	if code := serve(requestAs("uid-1", http.MethodPost, "/assistant/messages")); code != http.StatusCreated {
		t.Errorf("assistant after waiting Retry-After = %d, want 201", code)
	}
}

// Creating and editing an unofficial event check its text with Groq (US #306): both share one bucket per user.
func TestEventWritesShareALimitPerUser(t *testing.T) {
	c := newClock()
	var calls atomic.Int32
	h := userLimits(c)(countingHandler(&calls))
	serve := func(r *http.Request) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, r)
		return rec
	}

	for i := range EventWritePolicy.Burst {
		method, path := http.MethodPost, "/events"
		if i%2 == 1 {
			method, path = http.MethodPut, "/events/42"
		}
		if rec := serve(requestAs("uid-1", method, path)); rec.Code == http.StatusTooManyRequests {
			t.Fatalf("%s %s within the burst = 429", method, path)
		}
	}
	rec := serve(requestAs("uid-1", http.MethodPut, "/events/7"))
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("PUT /events/7 after the burst = %d, want 429", rec.Code)
	}
	checkTooManyRequests(t, rec)
	if got := rec.Header().Get("Retry-After"); got != "10" {
		t.Errorf("Retry-After = %q, want 10", got)
	}
	if rec := serve(requestAs("uid-1", http.MethodPost, "/events")); rec.Code != http.StatusTooManyRequests {
		t.Errorf("POST /events after the burst = %d, want 429", rec.Code)
	}
	// Reading events and the other endpoints under /events use the general limit.
	for _, r := range []*http.Request{
		requestAs("uid-1", http.MethodGet, "/events"),
		requestAs("uid-1", http.MethodGet, "/events/7"),
		requestAs("uid-1", http.MethodPost, "/events/7/cancel"),
	} {
		if rec := serve(r); rec.Code == http.StatusTooManyRequests {
			t.Errorf("%s %s = 429, want the general limit", r.Method, r.URL.Path)
		}
	}
	// Another user is not affected.
	if rec := serve(requestAs("uid-2", http.MethodPost, "/events")); rec.Code != http.StatusCreated {
		t.Errorf("POST /events of another user = %d, want 201", rec.Code)
	}
}

func TestRuleMatches(t *testing.T) {
	cases := []struct {
		rule   Rule
		method string
		path   string
		want   bool
	}{
		{Rule{Method: http.MethodPost, Path: "/events"}, http.MethodPost, "/events", true},
		{Rule{Method: http.MethodPost, Path: "/events"}, http.MethodGet, "/events", false},
		{Rule{Method: http.MethodPost, Path: "/events"}, http.MethodPost, "/events/", false},
		{Rule{Method: http.MethodPost, Path: "/events"}, http.MethodPost, "/events/1", false},
		{Rule{Method: http.MethodPut, Path: "/events/{id}"}, http.MethodPut, "/events/42", true},
		{Rule{Method: http.MethodPut, Path: "/events/{id}"}, http.MethodPut, "/events/", false},
		{Rule{Method: http.MethodPut, Path: "/events/{id}"}, http.MethodPut, "/events", false},
		{Rule{Method: http.MethodPut, Path: "/events/{id}"}, http.MethodPut, "/events/42/cancel", false},
		{Rule{Method: http.MethodPut, Path: "/events/{id}"}, http.MethodPut, "/users/42", false},
	}
	for _, tc := range cases {
		r := httptest.NewRequest(tc.method, tc.path, nil)
		if got := tc.rule.matches(r); got != tc.want {
			t.Errorf("%s %s against %s %s = %v, want %v", tc.method, tc.path, tc.rule.Method, tc.rule.Path, got, tc.want)
		}
	}
}

func TestWithoutAUserTheIPIsLimited(t *testing.T) {
	var calls atomic.Int32
	h := New(NewLimiter(Policy{Name: "test", Burst: 1, Interval: time.Minute}, newClock().Now), UserOrIP(ClientIP(false)))(countingHandler(&calls))

	first, second, other := httptest.NewRecorder(), httptest.NewRecorder(), httptest.NewRecorder()
	h.ServeHTTP(first, requestAs("", http.MethodGet, "/events"))
	h.ServeHTTP(second, requestAs("", http.MethodGet, "/events"))
	r := requestAs("", http.MethodGet, "/events")
	r.RemoteAddr = "198.51.100.1:4000"
	h.ServeHTTP(other, r)

	if first.Code != http.StatusOK || second.Code != http.StatusTooManyRequests || other.Code != http.StatusOK {
		t.Fatalf("codes = %d, %d, %d; want 200, 429, 200", first.Code, second.Code, other.Code)
	}
	if got := second.Header().Get("Retry-After"); got != "60" {
		t.Errorf("Retry-After = %q, want 60", got)
	}
}

func TestClientIP(t *testing.T) {
	cases := []struct {
		name       string
		trustProxy bool
		remoteAddr string
		forwarded  []string
		want       string
	}{
		{"connection address", false, "203.0.113.7:51000", nil, "ip:203.0.113.7"},
		{"forwarded header ignored without a trusted proxy", false, "203.0.113.7:51000", []string{"198.51.100.9"}, "ip:203.0.113.7"},
		{"last forwarded address behind the proxy", true, "10.0.0.2:3000", []string{"1.2.3.4, 198.51.100.9"}, "ip:198.51.100.9"},
		{"last header line", true, "10.0.0.2:3000", []string{"1.2.3.4", "198.51.100.9"}, "ip:198.51.100.9"},
		{"invalid forwarded address", true, "10.0.0.2:3000", []string{"not-an-ip"}, "ip:10.0.0.2"},
		{"no forwarded header", true, "10.0.0.2:3000", nil, "ip:10.0.0.2"},
		{"IPv6 grouped by /64", false, "[2001:db8:1:2:aaaa::1]:443", nil, "ip:2001:db8:1:2::/64"},
		{"IPv4 mapped in IPv6", false, "[::ffff:203.0.113.7]:443", nil, "ip:203.0.113.7"},
		{"address without port", false, "203.0.113.7", nil, "ip:203.0.113.7"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			r.RemoteAddr = tc.remoteAddr
			for _, value := range tc.forwarded {
				r.Header.Add("X-Forwarded-For", value)
			}
			if got := ClientIP(tc.trustProxy)(r); got != tc.want {
				t.Errorf("ClientIP = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestUserOrIP(t *testing.T) {
	key := UserOrIP(ClientIP(false))
	if got := key(requestAs("uid-1", http.MethodGet, "/")); got != "user:uid-1" {
		t.Errorf("signed in user = %q, want user:uid-1", got)
	}
	if got := key(requestAs("", http.MethodGet, "/")); got != "ip:203.0.113.7" {
		t.Errorf("anonymous = %q, want ip:203.0.113.7", got)
	}
}

func TestWriteTooManyRequestsRoundsUp(t *testing.T) {
	for retryAfter, want := range map[time.Duration]string{0: "1", 200 * time.Millisecond: "1", 1500 * time.Millisecond: "2", time.Minute: "60"} {
		rec := httptest.NewRecorder()
		WriteTooManyRequests(rec, retryAfter)
		if rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") != want {
			t.Errorf("WriteTooManyRequests(%s) = %d, Retry-After %q; want 429, %q", retryAfter, rec.Code, rec.Header().Get("Retry-After"), want)
		}
	}
}
