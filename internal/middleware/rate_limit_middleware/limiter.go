// Package rate_limit_middleware limits how many requests a client can make (Taiga issue #290): a token bucket per user
// or per client IP, kept in memory. When the bucket is empty the request is answered 429 with Retry-After and never
// reaches the handler (nor Groq, the database or Firebase).
package rate_limit_middleware

import (
	"sync"
	"time"

	"golang.org/x/time/rate"
)

// sweepInterval is how often the limiter forgets the buckets of the clients that stopped calling.
const sweepInterval = time.Minute

// Policy is a token bucket: up to Burst requests at once and then one every Interval.
type Policy struct {
	Name     string // shown in the logs
	Burst    int
	Interval time.Duration
}

// TODO(DP-071): provisional values, not measured against the real traffic of the app and the webapp.
var (
	// IPPolicy counts every request by client IP before the auth middleware (also the ones with an invalid token,
	// the CORS preflight, Mobilicat and the 404s). It is generous because the users behind the same NAT (eduroam,
	// mobile carriers) share it: 300 per minute.
	IPPolicy = Policy{Name: "ip", Burst: 100, Interval: 200 * time.Millisecond}
	// UserPolicy counts the requests of each signed in user to any endpoint without a policy of its own:
	// 20 at once (30 concurrent GET /events answer 20 times 200 and 10 times 429), then 120 per minute.
	UserPolicy = Policy{Name: "user", Burst: 20, Interval: 500 * time.Millisecond}
	// AssistantPolicy counts POST /assistant/messages per user: every message calls Groq (real cost). 3 at once and
	// then 6 per minute. The assistant service keeps its own limit of 20 per minute.
	AssistantPolicy = Policy{Name: "assistant", Burst: 3, Interval: 10 * time.Second}
	// LoginPolicy counts POST /auth/sync per user, the call the app makes after signing in with Firebase: 5 at once
	// and then 5 per minute.
	LoginPolicy = Policy{Name: "login", Burst: 5, Interval: 12 * time.Second}
	// EventWritePolicy counts POST /events and PUT /events/{id} together per user: the text of every unofficial event
	// created or edited is checked with the language model of the assistant (Groq, US #306, up to 5 s per request).
	// 5 at once and then 6 per minute.
	EventWritePolicy = Policy{Name: "event-write", Burst: 5, Interval: 10 * time.Second}
	// PasswordResetPolicy counts POST /auth/password-reset per client IP. The endpoint is public and sends emails;
	// the service already allows one email per account every minute, this stops trying many accounts: 5 at once and
	// then one per minute.
	PasswordResetPolicy = Policy{Name: "password-reset", Burst: 5, Interval: time.Minute}
)

// Limiter keeps a token bucket of a Policy for each key (a user or a client IP). It is safe for concurrent use.
// It lives in memory: it resets when the server restarts and each instance has its own (TODO(DP-071)).
type Limiter struct {
	policy Policy
	now    func() time.Time

	mu        sync.Mutex
	buckets   map[string]*bucket
	nextSweep time.Time
}

type bucket struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

// NewLimiter returns a limiter of the policy. now is the clock (time.Now; tests pass a fixed one).
// It panics if the policy has no burst or no interval, which is a programming error.
func NewLimiter(policy Policy, now func() time.Time) *Limiter {
	if policy.Burst <= 0 || policy.Interval <= 0 {
		panic("rate_limit_middleware: the policy " + policy.Name + " needs a positive burst and interval")
	}
	if now == nil {
		now = time.Now
	}
	return &Limiter{policy: policy, now: now, buckets: map[string]*bucket{}}
}

// Policy returns the policy of the limiter.
func (l *Limiter) Policy() Policy { return l.policy }

// Allow takes a token from the bucket of key. When the bucket is empty it takes nothing and returns false and how
// long to wait until the next token.
func (l *Limiter) Allow(key string) (bool, time.Duration) {
	now := l.now()
	l.mu.Lock()
	defer l.mu.Unlock()

	l.sweep(now)
	b, ok := l.buckets[key]
	if !ok {
		b = &bucket{limiter: rate.NewLimiter(rate.Every(l.policy.Interval), l.policy.Burst)}
		l.buckets[key] = b
	}
	b.lastSeen = now

	reservation := b.limiter.ReserveN(now, 1)
	if !reservation.OK() {
		return false, l.policy.Interval
	}
	if delay := reservation.DelayFrom(now); delay > 0 {
		reservation.CancelAt(now)
		return false, delay
	}
	return true, 0
}

// sweep forgets the buckets that have been idle long enough to be full again, so forgetting them changes nothing and
// the map does not grow with every client that ever called. It runs at most once every sweepInterval.
func (l *Limiter) sweep(now time.Time) {
	if now.Before(l.nextSweep) {
		return
	}
	l.nextSweep = now.Add(sweepInterval)
	refill := time.Duration(l.policy.Burst) * l.policy.Interval
	for key, b := range l.buckets {
		if now.Sub(b.lastSeen) >= refill {
			delete(l.buckets, key)
		}
	}
}

// size returns how many buckets the limiter keeps (tests).
func (l *Limiter) size() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.buckets)
}
