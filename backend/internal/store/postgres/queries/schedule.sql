-- name: ScheduleSettings :one
-- The master's settings that decide when clients can book.
SELECT timezone, schedule_template, cycle_on, cycle_off, cycle_start,
       slot_step_min, min_notice_min, booking_horizon_days
  FROM masters
 WHERE id = @master_id;

-- name: WorkingHours :many
-- Minutes from midnight; an end of 00:00 is the end of the day.
SELECT weekday::int AS weekday,
       (EXTRACT(HOUR FROM start_time) * 60 + EXTRACT(MINUTE FROM start_time))::int AS start_min,
       (CASE WHEN end_time = '00:00' THEN 1440
             ELSE EXTRACT(HOUR FROM end_time) * 60 + EXTRACT(MINUTE FROM end_time) END)::int AS end_min
  FROM working_hours
 WHERE master_id = @master_id
 ORDER BY weekday, start_time;

-- name: BusyPeriods :many
-- Confirmed bookings and time off overlapping [from, to), without the
-- booking being moved (0 for none).
SELECT b.starts_at, b.ends_at FROM bookings b
 WHERE b.master_id = @master_id AND b.status = 'confirmed'
   AND b.starts_at < @to_at AND b.ends_at > @from_at AND b.id <> @except_booking
UNION ALL
SELECT t.starts_at, t.ends_at FROM time_off t
 WHERE t.master_id = @master_id AND t.starts_at < @to_at AND t.ends_at > @from_at;

-- name: SetScheduleTemplate :exec
UPDATE masters
   SET schedule_template = @template, cycle_on = @cycle_on, cycle_off = @cycle_off, cycle_start = @cycle_start
 WHERE id = @master_id;

-- name: DeleteWorkingHours :exec
DELETE FROM working_hours WHERE master_id = @master_id;

-- name: AddWorkingHours :exec
INSERT INTO working_hours (master_id, weekday, start_time, end_time)
VALUES (@master_id, @weekday, CAST(@start_hhmm::text AS time), CAST(@end_hhmm::text AS time));

-- name: UpcomingTimeOff :many
SELECT id, starts_at, ends_at, reason FROM time_off
 WHERE master_id = @master_id AND ends_at > @after
 ORDER BY starts_at;

-- name: AddTimeOff :one
INSERT INTO time_off (master_id, starts_at, ends_at, reason)
VALUES (@master_id, @starts_at, @ends_at, @reason)
RETURNING id, starts_at, ends_at, reason;

-- name: DeleteTimeOff :execrows
DELETE FROM time_off WHERE id = @id AND master_id = @master_id;
