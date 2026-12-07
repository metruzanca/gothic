package auth

import (
	"context"
	"sync"
	"time"
)

// Throttle limits repeated login failures. Implementations must be safe for
// concurrent use. A shared implementation is required for multi-process
// deployments; MemoryThrottle is per process.
type Throttle interface {
	// Allowed reports whether the key may try now. When it is false,
	// retryAfter is the remaining lockout.
	Allowed(ctx context.Context, key string) (bool, time.Duration)
	// RecordFailure records one failed attempt for the key.
	RecordFailure(ctx context.Context, key string)
	// Reset clears the key, for example after a successful login.
	Reset(ctx context.Context, key string)
}

// ThrottleOption configures a MemoryThrottle.
type ThrottleOption func(*MemoryThrottle)

// WithMaxFailures sets how many failures are allowed inside the window.
func WithMaxFailures(n int) ThrottleOption {
	return func(t *MemoryThrottle) {
		if n > 0 {
			t.maxFailures = n
		}
	}
}

// WithThrottleWindow sets the window in which failures are counted.
func WithThrottleWindow(window time.Duration) ThrottleOption {
	return func(t *MemoryThrottle) {
		if window > 0 {
			t.window = window
		}
	}
}

// WithLockout sets how long a key stays blocked after too many failures.
func WithLockout(lockout time.Duration) ThrottleOption {
	return func(t *MemoryThrottle) {
		if lockout > 0 {
			t.lockout = lockout
		}
	}
}

// MemoryThrottle keeps failure counts in process memory. It is the default
// throttle and is suitable for single-process apps.
type MemoryThrottle struct {
	mu          sync.Mutex
	entries     map[string]*throttleEntry
	maxFailures int
	window      time.Duration
	lockout     time.Duration
	ops         int
}

type throttleEntry struct {
	failures     int
	windowStart  time.Time
	blockedUntil time.Time
}

// NewMemoryThrottle returns a throttle that blocks after five failures in
// fifteen minutes for fifteen minutes.
func NewMemoryThrottle(opts ...ThrottleOption) *MemoryThrottle {
	t := &MemoryThrottle{
		entries:     map[string]*throttleEntry{},
		maxFailures: 5,
		window:      15 * time.Minute,
		lockout:     15 * time.Minute,
	}
	for _, opt := range opts {
		opt(t)
	}
	return t
}

// Allowed implements Throttle.
func (t *MemoryThrottle) Allowed(_ context.Context, key string) (bool, time.Duration) {
	now := time.Now()
	t.mu.Lock()
	defer t.mu.Unlock()
	entry, ok := t.entries[key]
	if !ok {
		return true, 0
	}
	if now.Before(entry.blockedUntil) {
		return false, entry.blockedUntil.Sub(now)
	}
	if now.Sub(entry.windowStart) >= t.window {
		delete(t.entries, key)
		return true, 0
	}
	if entry.failures >= t.maxFailures {
		entry.blockedUntil = now.Add(t.lockout)
		return false, t.lockout
	}
	return true, 0
}

// RecordFailure implements Throttle.
func (t *MemoryThrottle) RecordFailure(_ context.Context, key string) {
	now := time.Now()
	t.mu.Lock()
	defer t.mu.Unlock()
	entry, ok := t.entries[key]
	if !ok || now.Sub(entry.windowStart) >= t.window {
		entry = &throttleEntry{windowStart: now}
		t.entries[key] = entry
	}
	entry.failures++
	if entry.failures >= t.maxFailures {
		entry.blockedUntil = now.Add(t.lockout)
	}
	t.ops++
	if t.ops%256 == 0 {
		t.cleanup(now)
	}
}

// Reset implements Throttle.
func (t *MemoryThrottle) Reset(_ context.Context, key string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.entries, key)
}

func (t *MemoryThrottle) cleanup(now time.Time) {
	for key, entry := range t.entries {
		if now.Sub(entry.windowStart) >= t.window && now.After(entry.blockedUntil) {
			delete(t.entries, key)
		}
	}
}
