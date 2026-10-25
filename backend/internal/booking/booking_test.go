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
