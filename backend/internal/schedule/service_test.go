package schedule

import (
	"context"
	"errors"
	"testing"
	"time"

	"kaikio/internal/models"
)

// fakeRepo keeps one master's schedule in memory.
type fakeRepo struct {
	settings Settings
	week     *Week
	busy     []Busy
}

func (f *fakeRepo) Settings(context.Context, int64) (Settings, error) { return f.settings, nil }
func (f *fakeRepo) Hours(context.Context, int64) ([]Interval, error) {
	if f.week == nil {
		return nil, nil
	}
	return f.week.Hours, nil
}
func (f *fakeRepo) Busy(_ context.Context, _ int64, from, to time.Time, _ int64) ([]Busy, error) {
	var out []Busy
	for _, b := range f.busy {
		if b.Start.Before(to) && b.End.After(from) {
			out = append(out, b)
		}
	}
	return out, nil
}
func (f *fakeRepo) SaveWeek(_ context.Context, _ int64, w Week) error { f.week = &w; return nil }
func (f *fakeRepo) UpcomingTimeOff(context.Context, int64, time.Time) ([]models.TimeOff, error) {
	return nil, nil
}
func (f *fakeRepo) AddTimeOff(_ context.Context, _ int64, t models.TimeOff) (models.TimeOff, error) {
	return t, nil
}
func (f *fakeRepo) DeleteTimeOff(context.Context, int64, int64) error { return nil }

func TestSetWeek(t *testing.T) {
	day := []Interval{{Weekday: 1, StartMin: 600, EndMin: 1140}}
	start := time.Date(2026, 10, 26, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name string
		week Week
		want error
	}{
		{"custom by default", Week{Hours: day}, nil},
		{"2/2 with a cycle", Week{Template: "2/2", Cycle: Cycle{On: 2, Off: 2, Start: start}, Hours: day}, nil},
		{"unknown template", Week{Template: "4/3", Hours: day}, ErrTemplateInvalid},
		{"2/2 without a cycle", Week{Template: "2/2", Hours: day}, ErrCycleInvalid},
		{"cycle too long", Week{Cycle: Cycle{On: MaxCycleDays + 1, Off: 1, Start: start}}, ErrCycleInvalid},
		{"cycle without days off", Week{Cycle: Cycle{On: 2, Start: start}}, ErrCycleInvalid},
		{"cycle without a start", Week{Cycle: Cycle{On: 2, Off: 2}}, ErrCycleInvalid},
		{"overlapping hours", Week{Hours: []Interval{{1, 600, 900}, {1, 840, 1000}}}, ErrHoursInvalid},
	} {
		repo := &fakeRepo{}
		err := (&Service{Repo: repo}).SetWeek(context.Background(), 1, tc.week)
		if !errors.Is(err, tc.want) {
			t.Errorf("%s: %v, want %v", tc.name, err, tc.want)
		}
		if err == nil && (repo.week == nil || repo.week.Template == "") {
			t.Errorf("%s: saved %+v", tc.name, repo.week)
		}
	}
}

func TestAddTimeOff(t *testing.T) {
	s := &Service{Repo: &fakeRepo{}}
	at := time.Date(2026, 10, 26, 10, 0, 0, 0, time.UTC)
	if _, err := s.AddTimeOff(context.Background(), 1, models.TimeOff{StartsAt: at, EndsAt: at}); !errors.Is(err, ErrTimeOffInvalid) {
		t.Errorf("empty time off: %v", err)
	}
	got, err := s.AddTimeOff(context.Background(), 1, models.TimeOff{StartsAt: at, EndsAt: at.Add(time.Hour), Reason: " болею "})
	if err != nil || got.Reason != "болею" {
		t.Errorf("got %+v, %v", got, err)
	}
}

// Fits and Days read the same schedule: a slot Days offers fits, a taken one
// doesn't.
func TestFitsAndDays(t *testing.T) {
	loc := Location("Asia/Bishkek")
	now := time.Date(2026, 10, 26, 8, 0, 0, 0, loc) // a Monday
	taken := Busy{Start: time.Date(2026, 10, 27, 12, 0, 0, 0, loc), End: time.Date(2026, 10, 27, 13, 0, 0, 0, loc)}
	repo := &fakeRepo{
		settings: Settings{Loc: loc, StepMin: 60, MinNotice: time.Hour, HorizonDays: 30},
		week:     &Week{Hours: []Interval{{Weekday: 2, StartMin: 600, EndMin: 840}}}, // Tuesday 10–14
		busy:     []Busy{taken},
	}
	s := &Service{Repo: repo, Now: func() time.Time { return now }}
	ctx := context.Background()

	days, err := s.Days(ctx, 1, 60, now, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(days) != 2 || len(days[0].Slots) != 0 || len(days[1].Slots) != 3 {
		t.Fatalf("days = %+v", days)
	}
	for _, slot := range days[1].Slots {
		if ok, err := s.Fits(ctx, 1, 60, slot, 0); err != nil || !ok {
			t.Errorf("slot %v doesn't fit: %v", slot, err)
		}
	}
	if ok, _ := s.Fits(ctx, 1, 60, taken.Start, 0); ok {
		t.Error("taken slot fits")
	}
	if loc := Location("Mars/Olympus"); loc.String() != "Asia/Bishkek" {
		t.Errorf("unknown zone = %v", loc)
	}
}
