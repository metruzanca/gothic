package auth_test

import (
	"context"
	"testing"
	"time"

	"github.com/metruzanca/gothic/auth"
)

func TestMemoryThrottle(t *testing.T) {
	throttle := auth.NewMemoryThrottle(
		auth.WithMaxFailures(2),
		auth.WithThrottleWindow(50*time.Millisecond),
		auth.WithLockout(50*time.Millisecond),
	)
	ctx := context.Background()
	if ok, _ := throttle.Allowed(ctx, "key"); !ok {
		t.Fatal("fresh key was blocked")
	}
	throttle.RecordFailure(ctx, "key")
	if ok, _ := throttle.Allowed(ctx, "key"); !ok {
		t.Fatal("one failure was blocked")
	}
	throttle.RecordFailure(ctx, "key")
	if ok, retry := throttle.Allowed(ctx, "key"); ok || retry <= 0 {
		t.Fatalf("blocked = %v, retry = %s", ok, retry)
	}
	time.Sleep(60 * time.Millisecond)
	if ok, _ := throttle.Allowed(ctx, "key"); !ok {
		t.Fatal("key stayed blocked after the lockout")
	}
	throttle.Reset(ctx, "key")
	if ok, _ := throttle.Allowed(ctx, "key"); !ok {
		t.Fatal("reset key was blocked")
	}
}
