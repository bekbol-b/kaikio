package schedule

import (
	"context"
	"errors"
	"strings"
	"time"

	"kaikio/internal/models"
)

var (
	ErrNotFound        = errors.New("not found")
	ErrTemplateInvalid = errors.New("unknown schedule template")
	ErrCycleInvalid    = errors.New("shift cycle invalid")
	ErrHoursInvalid    = errors.New("working hours invalid")
	ErrTimeOffInvalid  = errors.New("time off invalid")
)

// Templates the cabinet offers; "custom" is anything the master set by hand.
var Templates = map[string]bool{"5/2": true, "6/1": true, "2/2": true, "evening": true, "custom": true}

// MaxCycleDays is the longest run of working days or days off in a cycle.
const MaxCycleDays = 14

// Settings are the master's settings that decide when clients can book.
type Settings struct {
	Loc         *time.Location
	Template    string
	Cycle       Cycle
	StepMin     int
	MinNotice   time.Duration
	HorizonDays int
}

// Week is the master's weekly schedule: hours, the template they came from
// and the shift cycle (zero: every week follows the hours).
type Week struct {
	Template string
	Cycle    Cycle
	Hours    []Interval
}

// Day is one day of free slots for a service.
type Day struct {
	Date  time.Time // midnight in the master's timezone
	Slots []time.Time
	Open  []Span // working hours, minutes from midnight
	Busy  []Span // taken parts of them
}

// Repo is the storage the Service needs; internal/store/postgres implements it.
type Repo interface {
	Settings(ctx context.Context, masterID int64) (Settings, error)
	Hours(ctx context.Context, masterID int64) ([]Interval, error)
	// Busy returns confirmed bookings and time off overlapping [from, to),
	// without the booking except (0 for none).
	Busy(ctx context.Context, masterID int64, from, to time.Time, except int64) ([]Busy, error)
	// SaveWeek replaces the hours, the template and the cycle at once.
	SaveWeek(ctx context.Context, masterID int64, w Week) error
	UpcomingTimeOff(ctx context.Context, masterID int64, after time.Time) ([]models.TimeOff, error)
	AddTimeOff(ctx context.Context, masterID int64, t models.TimeOff) (models.TimeOff, error)
	// DeleteTimeOff returns ErrNotFound when it isn't the master's.
	DeleteTimeOff(ctx context.Context, masterID, id int64) error
}

// Service answers when a master works and when a client can book.
type Service struct {
	Repo Repo
	// Now is the clock; time.Now when nil.
	Now func() time.Time
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// Location is the time zone by its name, Asia/Bishkek when it is unknown.
func Location(name string) *time.Location {
	if loc, err := time.LoadLocation(name); err == nil {
		return loc
	}
	loc, _ := time.LoadLocation("Asia/Bishkek")
	return loc
}

func (s *Service) input(st Settings, hours []Interval, busy []Busy, durationMin int) SlotsInput {
	now := s.now()
	return SlotsInput{
		Loc:      st.Loc,
		Hours:    hours,
		Cycle:    st.Cycle,
		Busy:     busy,
		Duration: time.Duration(durationMin) * time.Minute,
		Step:     time.Duration(st.StepMin) * time.Minute,
		Earliest: now.Add(st.MinNotice),
		Latest:   now.AddDate(0, 0, st.HorizonDays),
	}
}

// Days returns the free slots for a service of durationMin minutes on days
// days from the date of from, with how full each day is.
func (s *Service) Days(ctx context.Context, masterID int64, durationMin int, from time.Time, days int) ([]Day, error) {
	st, err := s.Repo.Settings(ctx, masterID)
	if err != nil {
		return nil, err
	}
	y, m, d := from.In(st.Loc).Date()
	start := time.Date(y, m, d, 0, 0, 0, 0, st.Loc)
	end := start.AddDate(0, 0, days)
	hours, err := s.Repo.Hours(ctx, masterID)
	if err != nil {
		return nil, err
	}
	busy, err := s.Repo.Busy(ctx, masterID, start, end, 0)
	if err != nil {
		return nil, err
	}
	in := s.input(st, hours, busy, durationMin)
	out := make([]Day, 0, days)
	for day := start; day.Before(end); day = day.AddDate(0, 0, 1) {
		in.Date = day
		open, taken := DayLoad(in)
		out = append(out, Day{Date: day, Slots: Slots(in), Open: open, Busy: taken})
	}
	return out, nil
}

// Fits reports whether a client may book durationMin minutes at startsAt:
// inside working hours, free, not too soon or too far ahead. except is the
// client's own booking when they move it. It is booking.Slots.
func (s *Service) Fits(ctx context.Context, masterID int64, durationMin int, startsAt time.Time, except int64) (bool, error) {
	st, err := s.Repo.Settings(ctx, masterID)
	if err != nil {
		return false, err
	}
	hours, err := s.Repo.Hours(ctx, masterID)
	if err != nil {
		return false, err
	}
	endsAt := startsAt.Add(time.Duration(durationMin) * time.Minute)
	busy, err := s.Repo.Busy(ctx, masterID, startsAt.Add(-24*time.Hour), endsAt.Add(24*time.Hour), except)
	if err != nil {
		return false, err
	}
	return Fits(s.input(st, hours, busy, durationMin), startsAt), nil
}

// Week returns the master's weekly schedule.
func (s *Service) Week(ctx context.Context, masterID int64) (Week, error) {
	st, err := s.Repo.Settings(ctx, masterID)
	if err != nil {
		return Week{}, err
	}
	hours, err := s.Repo.Hours(ctx, masterID)
	if err != nil {
		return Week{}, err
	}
	return Week{Template: st.Template, Cycle: st.Cycle, Hours: hours}, nil
}

// SetWeek replaces the weekly schedule. An empty template is "custom"; 2/2
// needs a cycle, which gives its days.
func (s *Service) SetWeek(ctx context.Context, masterID int64, w Week) error {
	if w.Template == "" {
		w.Template = "custom"
	}
	if !Templates[w.Template] {
		return ErrTemplateInvalid
	}
	c := w.Cycle
	switch {
	case c == (Cycle{}) && w.Template == "2/2":
		return ErrCycleInvalid
	case c != (Cycle{}) && (c.On < 1 || c.On > MaxCycleDays || c.Off < 1 || c.Off > MaxCycleDays || c.Start.IsZero()):
		return ErrCycleInvalid
	}
	if err := ValidateWeek(w.Hours); err != nil {
		return errors.Join(ErrHoursInvalid, err)
	}
	return s.Repo.SaveWeek(ctx, masterID, w)
}

// UpcomingTimeOff is the master's time off that hasn't ended yet.
func (s *Service) UpcomingTimeOff(ctx context.Context, masterID int64) ([]models.TimeOff, error) {
	return s.Repo.UpcomingTimeOff(ctx, masterID, s.now())
}

// AddTimeOff closes [t.StartsAt, t.EndsAt) for booking. Bookings already in
// that time stay; the master moves or cancels them one by one.
func (s *Service) AddTimeOff(ctx context.Context, masterID int64, t models.TimeOff) (models.TimeOff, error) {
	t.Reason = strings.TrimSpace(t.Reason)
	if !t.StartsAt.Before(t.EndsAt) {
		return models.TimeOff{}, ErrTimeOffInvalid
	}
	return s.Repo.AddTimeOff(ctx, masterID, t)
}

func (s *Service) DeleteTimeOff(ctx context.Context, masterID, id int64) error {
	return s.Repo.DeleteTimeOff(ctx, masterID, id)
}
