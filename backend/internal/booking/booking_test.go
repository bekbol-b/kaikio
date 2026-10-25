package booking

import (
	"errors"
	"testing"
	"time"
)

func TestCanChange(t *testing.T) {
	start := time.Date(2026, 10, 26, 12, 0, 0, 0, time.UTC)
	before, after := start.Add(-time.Hour), start.Add(time.Hour)
	all := []Status{Confirmed, CancelledClient, CancelledMaster, Completed, NoShow}

	// Every allowed change, and whether it is allowed before and after the start.
	type key struct {
		by       Actor
		from, to Status
	}
	allowed := map[key][2]bool{
		{ByMaster, Confirmed, CancelledMaster}: {true, true},
		{ByMaster, Confirmed, Completed}:       {false, true},
		{ByMaster, Confirmed, NoShow}:          {false, true},
		{ByMaster, Completed, Confirmed}:       {false, true},
		{ByMaster, NoShow, Confirmed}:          {false, true},
		{ByClient, Confirmed, CancelledClient}: {true, false},
		{ByClient, CancelledMaster, Confirmed}: {true, true},
	}
	for _, by := range []Actor{ByMaster, ByClient} {
		for _, from := range all {
			for _, to := range all {
				want := allowed[key{by, from, to}]
				for i, now := range []time.Time{before, after} {
					err := CanChange(by, from, to, start, now)
					if got := err == nil; got != want[i] {
						t.Errorf("%s %s→%s, before start=%v: allowed=%v, want %v", by, from, to, i == 0, got, want[i])
					}
					if err != nil && !errors.Is(err, ErrTransition) {
						t.Errorf("%s %s→%s: %v", by, from, to, err)
					}
				}
			}
		}
	}
	// Exactly at the start the visit has begun.
	if err := CanChange(ByClient, Confirmed, CancelledClient, start, start); err == nil {
		t.Error("client cancelled at the very start")
	}
	if err := CanChange(ByMaster, Confirmed, Completed, start, start); err != nil {
		t.Errorf("completed at the very start: %v", err)
	}
}

func TestCanMove(t *testing.T) {
	start := time.Date(2026, 10, 26, 12, 0, 0, 0, time.UTC)
	before, after := start.Add(-time.Hour), start.Add(time.Hour)
	for _, tc := range []struct {
		by      Actor
		status  Status
		now     time.Time
		allowed bool
	}{
		{ByMaster, Confirmed, before, true},
		{ByMaster, Confirmed, after, true},
		{ByMaster, CancelledMaster, before, false},
		{ByMaster, CancelledClient, before, false},
		{ByMaster, Completed, after, false},
		{ByClient, Confirmed, before, true},
		{ByClient, Confirmed, after, false},
		{ByClient, CancelledMaster, before, true},
		{ByClient, CancelledMaster, after, true},
		{ByClient, CancelledClient, before, false},
		{ByClient, Completed, after, false},
		{ByClient, NoShow, after, false},
	} {
		err := CanMove(tc.by, tc.status, start, tc.now)
		if got := err == nil; got != tc.allowed {
			t.Errorf("%s moves %s, before start=%v: allowed=%v, want %v", tc.by, tc.status, tc.now.Before(start), got, tc.allowed)
		}
	}
}
