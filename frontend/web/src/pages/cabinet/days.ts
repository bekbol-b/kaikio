import type { Schedule, TimeOff, WorkingHours } from "../../api";
import { cycleWorks, fmtTime, isoWeekday, minuteOfDay, ymd } from "../../time";

/** work: open by schedule; off: a day off by schedule; closed: the master took the whole day off; part: some hours off. */
export type DayKind = "work" | "off" | "closed" | "part";

export interface DayInfo {
  kind: DayKind;
  hours: WorkingHours[];
  timeOff?: TimeOff;
}

/** What a calendar date looks like for the master, in their timezone. */
export function dayInfo(schedule: Schedule, date: string, tz: string): DayInfo {
  const hours = cycleWorks(schedule.cycle, date)
    ? schedule.working_hours.filter((h) => h.weekday === isoWeekday(date))
    : [];
  for (const off of schedule.time_off) {
    const first = ymd(new Date(off.starts_at), tz);
    const last = ymd(new Date(new Date(off.ends_at).getTime() - 1), tz);
    if (date < first || date > last) continue;
    const whole =
      (first < date || minuteOfDay(off.starts_at, tz) === 0) &&
      ymd(new Date(off.ends_at), tz) > date;
    return { kind: whole ? "closed" : "part", hours, timeOff: off };
  }
  return { kind: hours.length ? "work" : "off", hours };
}

export const fmtHours = (hours: WorkingHours[]) =>
  hours.map((h) => `${h.start}–${h.end}`).join(", ");

/** "14:00–16:00" for time off within one day. */
export const fmtSpan = (off: TimeOff, tz: string) =>
  `${fmtTime(off.starts_at, tz)}–${fmtTime(off.ends_at, tz)}`;
