package rate_limit_middleware

import (
	"sync"
	"testing"
	"time"
)

// clock is a fake time.Now that tests move forward.
type clock struct {
	mu  sync.Mutex
	now time.Time
}

func newClock() *clock { return &clock{now: time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)} }

func (c *clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *clock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

// about compares durations up to a millisecond: x/time/rate counts tokens with float64.
func about(got, want time.Duration) bool {
	return (got - want).Abs() < time.Millisecond
}

func TestLimiterAllowsTheBurstAndThenOneEveryInterval(t *testing.T) {
	c := newClock()
	l := NewLimiter(Policy{Name: "test", Burst: 3, Interval: 10 * time.Second}, c.Now)

	for i := range 3 {
		if ok, _ := l.Allow("user:a"); !ok {
			t.Fatalf("request %d of the burst rejected", i+1)
		}
	}
	ok, retryAfter := l.Allow("user:a")
	if ok {
		t.Fatal("request after the burst allowed")
	}
	if !about(retryAfter, 10*time.Second) {
		t.Errorf("retryAfter = %s, want 10s", retryAfter)
	}

	// A rejected request takes no token: after 4 s there are still 6 s left.
	c.Advance(4 * time.Second)
	if ok, retryAfter := l.Allow("user:a"); ok || !about(retryAfter, 6*time.Second) {
		t.Fatalf("Allow after 4s = %v, %s; want false, 6s", ok, retryAfter)
	}

	c.Advance(6 * time.Second)
	if ok, _ := l.Allow("user:a"); !ok {
		t.Fatal("request after the interval rejected")
	}
	if ok, _ := l.Allow("user:a"); ok {
		t.Fatal("second request after one interval allowed")
	}
}

func TestLimiterKeysAreIndependent(t *testing.T) {
	l := NewLimiter(Policy{Name: "test", Burst: 1, Interval: time.Minute}, newClock().Now)
	if ok, _ := l.Allow("user:a"); !ok {
		t.Fatal("first request of a rejected")
	}
	if ok, _ := l.Allow("user:a"); ok {
		t.Fatal("second request of a allowed")
	}
	if ok, _ := l.Allow("user:b"); !ok {
		t.Fatal("user b is limited by the requests of user a")
	}
}

func TestLimiterIsSafeForConcurrentUse(t *testing.T) {
	l := NewLimiter(Policy{Name: "test", Burst: 20, Interval: time.Hour}, newClock().Now)
	var wg sync.WaitGroup
	var mu sync.Mutex
	allowed := 0
	for range 100 {
		wg.Go(func() {
			if ok, _ := l.Allow("user:a"); ok {
				mu.Lock()
				allowed++
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	if allowed != 20 {
		t.Fatalf("allowed = %d, want exactly the burst (20)", allowed)
	}
}

func TestLimiterForgetsIdleClients(t *testing.T) {
	c := newClock()
	l := NewLimiter(Policy{Name: "test", Burst: 2, Interval: 10 * time.Second}, c.Now)
	l.Allow("ip:1.1.1.1")
	l.Allow("ip:2.2.2.2")

	// 20 s refill the bucket, but the sweep only runs once a minute.
	c.Advance(30 * time.Second)
	l.Allow("ip:2.2.2.2")
	if got := l.size(); got != 2 {
		t.Fatalf("size before the sweep = %d, want 2", got)
	}

	c.Advance(31 * time.Second)
	l.Allow("ip:3.3.3.3")
	// 1.1.1.1 has been idle 61 s (forgotten); 2.2.2.2 31 s (forgotten); 3.3.3.3 is new.
	if got := l.size(); got != 1 {
		t.Fatalf("size after the sweep = %d, want 1", got)
	}
}

func TestNewLimiterRejectsAnEmptyPolicy(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("NewLimiter with a zero burst did not panic")
		}
	}()
	NewLimiter(Policy{Name: "broken", Interval: time.Second}, nil)
}
