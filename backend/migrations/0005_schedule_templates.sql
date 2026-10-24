-- Schedule templates (#15): the template the master picked, and a shift
-- cycle like 2/2 that decides which days are working days.

ALTER TABLE masters ADD COLUMN schedule_template TEXT NOT NULL DEFAULT 'custom'
    CHECK (schedule_template IN ('5/2', '6/1', '2/2', 'evening', 'custom'));

-- New masters start on Mon–Sat 10:00–19:00, which is the 6/1 template;
-- existing ones are marked 6/1 only if they never changed those hours.
ALTER TABLE masters ALTER COLUMN schedule_template SET DEFAULT '6/1';
UPDATE masters m SET schedule_template = '6/1'
 WHERE (SELECT array_agg(weekday || ' ' || start_time || '-' || end_time ORDER BY weekday, start_time)
          FROM working_hours w WHERE w.master_id = m.id)
     = ARRAY['1 10:00:00-19:00:00', '2 10:00:00-19:00:00', '3 10:00:00-19:00:00',
             '4 10:00:00-19:00:00', '5 10:00:00-19:00:00', '6 10:00:00-19:00:00'];

-- cycle_on working days, then cycle_off days off, counted from cycle_start.
ALTER TABLE masters
    ADD COLUMN cycle_on SMALLINT CHECK (cycle_on BETWEEN 1 AND 14),
    ADD COLUMN cycle_off SMALLINT CHECK (cycle_off BETWEEN 1 AND 14),
    ADD COLUMN cycle_start DATE,
    ADD CONSTRAINT masters_cycle_complete CHECK (
        (cycle_on IS NULL) = (cycle_off IS NULL) AND (cycle_on IS NULL) = (cycle_start IS NULL));
