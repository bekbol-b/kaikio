// Package schedule is the master's working time: weekly hours, shift cycles,
// time off, and from them the start times a client can book. The slot
// calculation in this file is pure; Service (service.go) loads what it needs
// through Repo. No HTTP or SQL here (ADR 0011).
package schedule

import (
	"fmt"
	"sort"
	"time"
)

// Interval is a working interval on an ISO weekday (1 = Monday), in minutes
// from midnight in the master's timezone.
type Interval struct {
	Weekday  int
	StartMin int
	EndMin   int
}

// Busy is a period that can't be booked: an active booking or time off.
type Busy struct {
	Start, End time.Time
}

// Cycle is a shift pattern like 2/2: On working days, then Off days off,
// counted from Start. Weekly hours still give the times of a working day;
// the cycle only says which days work. The zero Cycle means every day
// follows the weekly hours.
type Cycle struct {
	On, Off int
	Start   time.Time // a working day, the first of a run of On; only Y/M/D matter
}

// Works reports whether day is a working day of the cycle.
func (c Cycle) Works(day time.Time) bool {
	if c.On <= 0 || c.Off <= 0 {
		return true
	}
	y, m, d := c.Start.Date()
	start := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	y, m, d = day.Date()
	n := int(time.Date(y, m, d, 0, 0, 0, 0, time.UTC).Sub(start).Hours() / 24)
	period := c.On + c.Off
	return ((n%period)+period)%period < c.On
}

type SlotsInput struct {
	Date     time.Time // any time on the wanted day; only its Y/M/D in Loc matter
	Loc      *time.Location
	Hours    []Interval
	Cycle    Cycle
	Busy     []Busy
	Duration time.Duration
	Step     time.Duration
	Earliest time.Time // now + minimum notice
	Latest   time.Time // end of the booking horizon
}

func ISOWeekday(t time.Time) int {
	wd := int(t.Weekday())
	if wd == 0 {
		return 7
	}
	return wd
}

// Slots returns the free start times on the day, in ascending order.
func Slots(in SlotsInput) []time.Time {
	if in.Duration <= 0 || in.Step <= 0 {
		return nil
	}
	y, m, d := in.Date.In(in.Loc).Date()
	day := time.Date(y, m, d, 0, 0, 0, 0, in.Loc)
	wd := ISOWeekday(day)

	var out []time.Time
	for _, iv := range in.Hours {
		if iv.Weekday != wd || !in.Cycle.Works(day) {
			continue
		}
		ivStart := time.Date(y, m, d, iv.StartMin/60, iv.StartMin%60, 0, 0, in.Loc)
		ivEnd := time.Date(y, m, d, iv.EndMin/60, iv.EndMin%60, 0, 0, in.Loc)
		for s := ivStart; !s.Add(in.Duration).After(ivEnd); s = s.Add(in.Step) {
			e := s.Add(in.Duration)
			if s.Before(in.Earliest) || (!in.Latest.IsZero() && s.After(in.Latest)) {
				continue
			}
			if overlapsAny(s, e, in.Busy) {
				continue
			}
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Before(out[j]) })
	return out
}

// Fits reports whether a booking from start for duration is one of the free
// slots of its day.
func Fits(in SlotsInput, start time.Time) bool {
	in.Date = start
	for _, s := range Slots(in) {
		if s.Equal(start) {
			return true
		}
	}
	return false
}

func overlapsAny(s, e time.Time, busy []Busy) bool {
	for _, b := range busy {
		if s.Before(b.End) && b.Start.Before(e) {
			return true
		}
	}
	return false
}

// ValidateWeek checks that intervals are well-formed and that intervals of
// one weekday don't overlap.
func ValidateWeek(hours []Interval) error {
	byDay := map[int][]Interval{}
	for _, iv := range hours {
		if iv.Weekday < 1 || iv.Weekday > 7 {
			return fmt.Errorf("weekday %d out of range", iv.Weekday)
		}
		if iv.StartMin < 0 || iv.EndMin > 24*60 || iv.StartMin >= iv.EndMin {
			return fmt.Errorf("bad interval %d-%d", iv.StartMin, iv.EndMin)
		}
		byDay[iv.Weekday] = append(byDay[iv.Weekday], iv)
	}
	for _, ivs := range byDay {
		sort.Slice(ivs, func(i, j int) bool { return ivs[i].StartMin < ivs[j].StartMin })
		for i := 1; i < len(ivs); i++ {
			if ivs[i].StartMin < ivs[i-1].EndMin {
				return fmt.Errorf("overlapping intervals")
			}
		}
	}
	return nil
}

// ParseHHMM parses "09:30" into minutes from midnight; "24:00" is allowed.
func ParseHHMM(s string) (int, error) {
	var h, m int
	if _, err := fmt.Sscanf(s, "%d:%d", &h, &m); err != nil || len(s) != 5 {
		return 0, fmt.Errorf("bad time %q", s)
	}
	if h < 0 || h > 24 || m < 0 || m > 59 || (h == 24 && m != 0) {
		return 0, fmt.Errorf("bad time %q", s)
	}
	return h*60 + m, nil
}

func FormatHHMM(min int) string {
	return fmt.Sprintf("%02d:%02d", min/60, min%60)
}

// Span is a stretch of a day in minutes from midnight, [Start, End).
type Span struct {
	Start int `json:"start"`
	End   int `json:"end"`
}

// DayLoad returns the day's working spans and the busy parts inside them
// (bookings and time off, merged), so a client can see how full a day is.
func DayLoad(in SlotsInput) (open, busy []Span) {
	y, m, d := in.Date.In(in.Loc).Date()
	day := time.Date(y, m, d, 0, 0, 0, 0, in.Loc)
	next := day.AddDate(0, 0, 1)
	wd := ISOWeekday(day)
	minute := func(t time.Time) int {
		if !t.After(day) {
			return 0
		}
		if !t.Before(next) {
			return 24 * 60
		}
		lt := t.In(in.Loc)
		return lt.Hour()*60 + lt.Minute()
	}

	open = []Span{}
	for _, iv := range in.Hours {
		if iv.Weekday == wd && in.Cycle.Works(day) {
			open = append(open, Span{iv.StartMin, iv.EndMin})
		}
	}
	sort.Slice(open, func(i, j int) bool { return open[i].Start < open[j].Start })

	var raw []Span
	for _, b := range in.Busy {
		if !b.End.After(day) || !b.Start.Before(next) {
			continue
		}
		s, e := minute(b.Start), minute(b.End)
		for _, o := range open {
			cs, ce := max(s, o.Start), min(e, o.End)
			if cs < ce {
				raw = append(raw, Span{cs, ce})
			}
		}
	}
	sort.Slice(raw, func(i, j int) bool { return raw[i].Start < raw[j].Start })
	busy = []Span{}
	for _, sp := range raw {
		if n := len(busy); n > 0 && sp.Start <= busy[n-1].End {
			busy[n-1].End = max(busy[n-1].End, sp.End)
			continue
		}
		busy = append(busy, sp)
	}
	return open, busy
}
