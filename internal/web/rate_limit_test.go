package web

import (
	"context"
	"testing"
	"time"
)

// Verify that even if a caller requests a tiny delay, the effective gap is at
// least minRequestInterval plus jitter. This guards against accidental fast
// crawling that can trigger JavDB anti-bot protection.
func TestWaitOrDoneEnforcesMinimumInterval(t *testing.T) {
	start := time.Now()
	waitOrDone(context.Background(), 30*time.Millisecond)
	elapsed := time.Since(start)
	if elapsed < minRequestInterval {
		t.Fatalf("waitOrDone waited %v, want at least %v", elapsed, minRequestInterval)
	}
}

func TestWaitOrDoneCancelable(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	start := time.Now()
	waitOrDone(ctx, 0)
	if elapsed := time.Since(start); elapsed > 200*time.Millisecond {
		t.Fatalf("waitOrDone ignored cancellation, waited %v", elapsed)
	}
}
