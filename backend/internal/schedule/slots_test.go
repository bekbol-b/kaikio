package schedule

import (
	"fmt"
	"testing"
	"time"
)

var bishkek, _ = time.LoadLocation("Asia/Bishkek")

func at(day, hh, mm int) time.Time {
	// October 2026: the 26th is a Monday.
	return time.Date(2026, 10, day, hh, mm, 0, 0, bishkek)
}

func fmtSlots(ts []time.Time) []string {
	out := make([]string, len(ts))
	for i, t := range ts {
		out[i] = t.In(bishkek).Format("15:04")
	}
	return out
}

func equal(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func base() SlotsInput {
	return SlotsInput{
		Date: at(26, 12, 0),
		Loc:  bishkek,
		Hours: []Interval{
			{Weekday: 1, StartMin: 10 * 60, EndMin: 12 * 60},
			{Weekday: 1, StartMin: 13 * 60, EndMin: 14 * 60}, // lunch 12–13
		},
		Duration: time.Hour,
		Step:     30 * time.Minute,
		Earliest: at(25, 0, 0),
	}
}

func TestSlotsRespectBreaks(t *testing.T) {
	got := fmtSlots(Slots(base()))
	want := []string{"10:00", "10:30", "11:00", "13:00"}
	if !equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestSlotsDayOff(t *testing.T) {
	in := base()
	in.Date = at(27, 12, 0) // Tuesday, no intervals
	if got := Slots(in); len(got) != 0 {
		t.Fatalf("expected no slots on a day off, got %v", fmtSlots(got))
	}
}

func TestSlotsSkipBusyAndTimeOff(t *testing.T) {
	in := base()
	in.Busy = []Busy{
		{Start: at(26, 10, 30), End: at(26, 11, 0)}, // a booking
		{Start: at(26, 13, 0), End: at(26, 23, 0)},  // time off
	}
	got := fmtSlots(Slots(in))
	want := []string{"11:00"}
	if !equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestSlotsMinNoticeAndHorizon(t *testing.T) {
	in := base()
	in.Earliest = at(26, 10, 15)
	in.Latest = at(26, 11, 0)
	got := fmtSlots(Slots(in))
	want := []string{"10:30", "11:00"}
	if !equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestFits(t *testing.T) {
	in := base()
	if !Fits(in, at(26, 13, 0)) {
		t.Fatal("13:00 should fit")
	}
	if Fits(in, at(26, 11, 30)) {
		t.Fatal("11:30 runs into lunch and should not fit")
	}
	if Fits(in, at(26, 10, 10)) {
		t.Fatal("10:10 is off the step grid and should not fit")
	}
}

func TestValidateWeek(t *testing.T) {
	ok := []Interval{{1, 600, 720}, {1, 780, 1140}, {2, 600, 1140}}
	if err := ValidateWeek(ok); err != nil {
		t.Fatal(err)
	}
	bad := []Interval{{1, 600, 720}, {1, 700, 800}}
	if ValidateWeek(bad) == nil {
		t.Fatal("overlap not detected")
	}
	if ValidateWeek([]Interval{{8, 600, 700}}) == nil {
		t.Fatal("bad weekday not detected")
	}
}

func TestParseHHMM(t *testing.T) {
	if m, err := ParseHHMM("09:30"); err != nil || m != 570 {
		t.Fatalf("got %d %v", m, err)
	}
	if m, err := ParseHHMM("24:00"); err != nil || m != 1440 {
		t.Fatalf("got %d %v", m, err)
	}
	for _, s := range []string{"9:30", "25:00", "10:60", "ab:cd"} {
		if _, err := ParseHHMM(s); err == nil {
			t.Fatalf("%q should fail", s)
		}
	}
}

func TestDayLoad(t *testing.T) {
	loc := bishkek
	at := func(h, m int) time.Time { return time.Date(2026, 10, 26, h, m, 0, 0, loc) } // Monday
	in := SlotsInput{
		Date: at(12, 0),
		Loc:  loc,
		Hours: []Interval{
			{Weekday: 1, StartMin: 14 * 60, EndMin: 19 * 60},
			{Weekday: 1, StartMin: 10 * 60, EndMin: 13 * 60},
			{Weekday: 2, StartMin: 10 * 60, EndMin: 19 * 60},
		},
		Busy: []Busy{
			{at(11, 0), at(12, 0)},
			{at(11, 30), at(12, 30)},                                // overlaps the one above
			{at(12, 45), at(14, 30)},                                // crosses the lunch break
			{at(8, 0), at(9, 0)},                                    // before opening
			{time.Date(2026, 10, 25, 22, 0, 0, 0, loc), at(10, 15)}, // time off from the day before
		},
	}
	open, busy := DayLoad(in)
	wantOpen := []Span{{600, 780}, {840, 1140}}
	wantBusy := []Span{{600, 615}, {660, 750}, {765, 780}, {840, 870}}
	if fmt.Sprint(open) != fmt.Sprint(wantOpen) {
		t.Errorf("open = %v, want %v", open, wantOpen)
	}
	if fmt.Sprint(busy) != fmt.Sprint(wantBusy) {
		t.Errorf("busy = %v, want %v", busy, wantBusy)
	}

	in.Date = time.Date(2026, 10, 25, 12, 0, 0, 0, loc) // Sunday: day off
	open, busy = DayLoad(in)
	if len(open) != 0 || len(busy) != 0 {
		t.Errorf("day off: open = %v, busy = %v", open, busy)
	}
}
