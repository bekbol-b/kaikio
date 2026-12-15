package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"kaikio/internal/models"
	"kaikio/internal/schedule"
	"kaikio/internal/store/postgres/sqlcdb"
)

// ScheduleRepo is schedule.Repo.
type ScheduleRepo struct {
	pool *pgxpool.Pool
	q    *sqlcdb.Queries
}

func NewScheduleRepo(pool *pgxpool.Pool) *ScheduleRepo {
	return &ScheduleRepo{pool: pool, q: sqlcdb.New(pool)}
}

func (r *ScheduleRepo) Settings(ctx context.Context, masterID int64) (schedule.Settings, error) {
	row, err := r.q.ScheduleSettings(ctx, masterID)
	if errors.Is(err, pgx.ErrNoRows) {
		return schedule.Settings{}, schedule.ErrNotFound
	}
	if err != nil {
		return schedule.Settings{}, err
	}
	st := schedule.Settings{
		Loc: schedule.Location(row.Timezone), Template: row.ScheduleTemplate, StepMin: int(row.SlotStepMin),
		MinNotice: time.Duration(row.MinNoticeMin) * time.Minute, HorizonDays: int(row.BookingHorizonDays),
	}
	if row.CycleOn != nil && row.CycleOff != nil && row.CycleStart != nil {
		st.Cycle = schedule.Cycle{On: int(*row.CycleOn), Off: int(*row.CycleOff), Start: *row.CycleStart}
	}
	return st, nil
}

func (r *ScheduleRepo) Hours(ctx context.Context, masterID int64) ([]schedule.Interval, error) {
	rows, err := r.q.WorkingHours(ctx, masterID)
	if err != nil {
		return nil, err
	}
	out := make([]schedule.Interval, 0, len(rows))
	for _, row := range rows {
		out = append(out, schedule.Interval{Weekday: int(row.Weekday), StartMin: int(row.StartMin), EndMin: int(row.EndMin)})
	}
	return out, nil
}

func (r *ScheduleRepo) Busy(ctx context.Context, masterID int64, from, to time.Time, except int64) ([]schedule.Busy, error) {
	rows, err := r.q.BusyPeriods(ctx, sqlcdb.BusyPeriodsParams{MasterID: masterID, FromAt: from, ToAt: to, ExceptBooking: except})
	if err != nil {
		return nil, err
	}
	out := make([]schedule.Busy, 0, len(rows))
	for _, row := range rows {
		out = append(out, schedule.Busy{Start: row.StartsAt, End: row.EndsAt})
	}
	return out, nil
}

func (r *ScheduleRepo) SaveWeek(ctx context.Context, masterID int64, w schedule.Week) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		p := sqlcdb.SetScheduleTemplateParams{MasterID: masterID, Template: w.Template}
		if c := w.Cycle; c != (schedule.Cycle{}) {
			on, off, start := int16(c.On), int16(c.Off), c.Start
			p.CycleOn, p.CycleOff, p.CycleStart = &on, &off, &start
		}
		if err := q.SetScheduleTemplate(ctx, p); err != nil {
			return err
		}
		if err := q.DeleteWorkingHours(ctx, masterID); err != nil {
			return err
		}
		for _, iv := range w.Hours {
			err := q.AddWorkingHours(ctx, sqlcdb.AddWorkingHoursParams{MasterID: masterID, Weekday: int16(iv.Weekday),
				StartHhmm: schedule.FormatHHMM(iv.StartMin), EndHhmm: schedule.FormatHHMM(iv.EndMin)})
			if err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *ScheduleRepo) UpcomingTimeOff(ctx context.Context, masterID int64, after time.Time) ([]models.TimeOff, error) {
	rows, err := r.q.UpcomingTimeOff(ctx, sqlcdb.UpcomingTimeOffParams{MasterID: masterID, After: after})
	if err != nil {
		return nil, err
	}
	out := make([]models.TimeOff, 0, len(rows))
	for _, row := range rows {
		out = append(out, models.TimeOff(row))
	}
	return out, nil
}

func (r *ScheduleRepo) AddTimeOff(ctx context.Context, masterID int64, t models.TimeOff) (models.TimeOff, error) {
	row, err := r.q.AddTimeOff(ctx, sqlcdb.AddTimeOffParams{MasterID: masterID, StartsAt: t.StartsAt, EndsAt: t.EndsAt, Reason: t.Reason})
	if err != nil {
		return models.TimeOff{}, err
	}
	return models.TimeOff(row), nil
}

func (r *ScheduleRepo) DeleteTimeOff(ctx context.Context, masterID, id int64) error {
	n, err := r.q.DeleteTimeOff(ctx, sqlcdb.DeleteTimeOffParams{ID: id, MasterID: masterID})
	if err != nil {
		return err
	}
	if n == 0 {
		return schedule.ErrNotFound
	}
	return nil
}
