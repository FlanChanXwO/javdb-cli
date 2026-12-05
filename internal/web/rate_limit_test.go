package web

import (
	"context"
	"testing"
	"time"
)

// The floor must hold even when a caller asks for something tiny. randomDelay is
// tested directly so the assertion does not depend on real sleeping.
func TestRandomDelayEnforcesFloor(t *testing.T) {
	for i := 0; i < 2000; i++ {
		if d := randomDelay(30*time.Millisecond, 100*time.Millisecond); d < minRequestInterval {
			t.Fatalf("randomDelay returned %v, want at least %v", d, minRequestInterval)
		}
	}
}

// A window wider than the floor must actually be used: a fixed delay would pass
// a "not faster than the floor" check while silently dropping the randomness.
func TestRandomDelayStaysInWindow(t *testing.T) {
	minD, maxD := 4*time.Second, 8*time.Second
	low, high := false, false
	for i := 0; i < 2000; i++ {
		d := randomDelay(minD, maxD)
		if d < minD || d > maxD {
			t.Fatalf("randomDelay returned %v, want within [%v,%v]", d, minD, maxD)
		}
		if d < minD+(maxD-minD)/2 {
			low = true
		} else {
			high = true
		}
	}
	if !low || !high {
		t.Fatalf("delay was not randomized across the window (low=%v high=%v)", low, high)
	}
}

func TestRandomDelayCollapsesWhenMaxBelowMin(t *testing.T) {
	if d := randomDelay(6*time.Second, time.Second); d != 6*time.Second {
		t.Fatalf("randomDelay = %v, want 6s when max < min", d)
	}
}

// delay_ms (single value) stays supported for older clients and is clamped too.
func TestResolveDelayRangeLegacyAndClamp(t *testing.T) {
	minD, maxD := resolveDelayRange(map[string]string{"delay_ms": "500"})
	if minD != minRequestInterval || maxD != minRequestInterval {
		t.Fatalf("legacy delay_ms not clamped: %v..%v", minD, maxD)
	}
	minD, maxD = resolveDelayRange(map[string]string{"delay_min_ms": "4000", "delay_max_ms": "9000"})
	if minD != 4*time.Second || maxD != 9*time.Second {
		t.Fatalf("window not honored: %v..%v", minD, maxD)
	}
	// A pathological value must not overflow duration arithmetic.
	minD, maxD = resolveDelayRange(map[string]string{"delay_min_ms": "300000000000"})
	if minD > maxRequestInterval || maxD > maxRequestInterval {
		t.Fatalf("delay not capped: %v..%v", minD, maxD)
	}
}

func TestWaitOrDoneEnforcesMinimumInterval(t *testing.T) {
	start := time.Now()
	if err := waitOrDone(context.Background(), 30*time.Millisecond, 60*time.Millisecond); err != nil {
		t.Fatalf("waitOrDone returned %v", err)
	}
	if elapsed := time.Since(start); elapsed < minRequestInterval {
		t.Fatalf("waitOrDone waited %v, want at least %v", elapsed, minRequestInterval)
	}
}

func TestWaitOrDoneCancelable(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	start := time.Now()
	err := waitOrDone(ctx, 0, 0)
	if err == nil {
		t.Fatal("waitOrDone should report cancellation")
	}
	if elapsed := time.Since(start); elapsed > 200*time.Millisecond {
		t.Fatalf("waitOrDone ignored cancellation, waited %v", elapsed)
	}
}
