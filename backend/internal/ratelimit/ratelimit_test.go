package ratelimit

import (
	"testing"
	"time"
)

func TestLimiter(t *testing.T) {
	now := time.Date(2026, 10, 24, 12, 0, 0, 0, time.UTC)
	l := New(3, time.Minute)
	l.now = func() time.Time { return now }

	for i := 0; i < 3; i++ {
		if ok, _ := l.Allow("a"); !ok {
			t.Fatalf("attempt %d refused", i+1)
		}
	}
	ok, wait := l.Allow("a")
	if ok || wait != time.Minute {
		t.Fatalf("4th attempt: ok=%v wait=%v, want refused for 1m", ok, wait)
	}
	if ok, _ := l.Allow("b"); !ok {
		t.Fatal("another key shares the limit")
	}

	now = now.Add(40 * time.Second)
	if _, wait := l.Allow("a"); wait != 20*time.Second {
		t.Fatalf("wait = %v, want 20s", wait)
	}

	now = now.Add(20 * time.Second)
	if ok, _ := l.Allow("a"); !ok {
		t.Fatal("still refused after the window")
	}
}

func TestCheckFail(t *testing.T) {
	l := New(2, time.Minute)
	for i := 0; i < 5; i++ {
		if ok, _ := l.Check("a"); !ok {
			t.Fatal("Check counted an attempt")
		}
	}
	l.Fail("a")
	l.Fail("a")
	if ok, wait := l.Check("a"); ok || wait <= 0 {
		t.Fatalf("after 2 failures: ok=%v wait=%v", ok, wait)
	}
}

func TestSweep(t *testing.T) {
	now := time.Date(2026, 10, 24, 12, 0, 0, 0, time.UTC)
	l := New(1, time.Minute)
	l.now = func() time.Time { return now }
	l.Allow("a")
	l.Allow("b")
	now = now.Add(2 * time.Minute)
	l.Allow("c")
	if len(l.windows) != 1 {
		t.Fatalf("%d windows left, want 1", len(l.windows))
	}
}
