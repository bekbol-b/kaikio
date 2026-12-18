import type { Schedule, TimeOff, WorkingHours } from "../../api";
import { cycleWorks, fmtTime, isoWeekday, minuteOfDay, ymd } from "../../time";

/** work: open by schedule; off: a day off by schedule; closed: the master took the whole day off; part: some hours off. */
export type DayKind = "work" | "off" | "closed" | "part";

export interface DayInfo {
  date: string;
  kind: DayKind;
  hours: WorkingHours[];
  /** The time off that closes the day, or the first of the hours off. */
  timeOff?: TimeOff;
  /** Every time off that touches the day. */
  timeOffs: TimeOff[];
}

/** What a calendar date looks like for the master, in their timezone. */
export function dayInfo(schedule: Schedule, date: string, tz: string): DayInfo {
  const hours = cycleWorks(schedule.cycle, date) ? schedule.working_hours.filter((h) => h.weekday === isoWeekday(date)) : [];
  const timeOffs = schedule.time_off.filter((off) => {
    const first = ymd(new Date(off.starts_at), tz);
    const last = ymd(new Date(new Date(off.ends_at).getTime() - 1), tz);
    return first <= date && date <= last;
  });
  const whole = timeOffs.find(
    (off) =>
      (ymd(new Date(off.starts_at), tz) < date || minuteOfDay(off.starts_at, tz) === 0) && ymd(new Date(off.ends_at), tz) > date,
  );
  if (whole) return { date, kind: "closed", hours, timeOff: whole, timeOffs };
  if (timeOffs.length) return { date, kind: "part", hours, timeOff: timeOffs[0], timeOffs };
  return { date, kind: hours.length ? "work" : "off", hours, timeOffs };
}

export const fmtHours = (hours: WorkingHours[]) => hours.map((h) => `${h.start}–${h.end}`).join(", ");

/** "14:00–16:00": the part of the time off that falls on date. */
export function fmtSpan(off: TimeOff, date: string, tz: string): string {
  const start = ymd(new Date(off.starts_at), tz) < date ? "00:00" : fmtTime(off.starts_at, tz);
  const end = ymd(new Date(off.ends_at), tz) > date ? "24:00" : fmtTime(off.ends_at, tz);
  return `${start}–${end}`;
}
