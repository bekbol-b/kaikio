import { useState, type MouseEvent } from "react";
import { useQuery } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { api, type Booking } from "../../api";
import { ErrorText, Icon, PageTitle, cx } from "../../components/ui";
import { addDays, dayOfMonth, fmtDayMonth, fmtTime, fmtWeekdayShort, hhmm, isoWeekday, minuteOfDay, ymd } from "../../time";
import BookingSheet, { isCancelled } from "./BookingSheet";
import { CabinetTools, useMaster, useNewBooking } from "./CabinetLayout";
import DayOffSheet from "./DayOffSheet";
import { dayInfo } from "./days";

const HOUR = 64; // px for one hour
const STEP = 30; // a click on an empty spot starts a booking on this grid, in minutes

const monday = (date: string) => addDays(date, 1 - isoWeekday(date));
const toMin = (hhmm: string) => (hhmm === "24:00" ? 1440 : Number(hhmm.slice(0, 2)) * 60 + Number(hhmm.slice(3, 5)));
const noon = (date: string) => new Date(date + "T12:00:00Z");

/** The part of [from, to) that falls on date, in minutes of that day. */
function span(from: string, to: string, date: string, tz: string): [number, number] | null {
  const s = ymd(new Date(from), tz);
  const e = ymd(new Date(to), tz);
  if (s > date || e < date) return null;
  const start = s < date ? 0 : minuteOfDay(from, tz);
  const end = e > date ? 1440 : minuteOfDay(to, tz);
  // A booking that ends at midnight doesn't touch the next day.
  return end > start ? [start, end] : null;
}

/** The calendar on a computer: a whole week, Monday to Sunday, by the hour. */
export default function WeekView() {
  const { t } = useTranslation();
  const master = useMaster();
  const newBooking = useNewBooking();
  const tz = master.timezone;
  const today = ymd(new Date(), tz);
  const [start, setStart] = useState(() => monday(today));
  const [open, setOpen] = useState<Booking | null>(null);
  const [dayOff, setDayOff] = useState(false);
  const end = addDays(start, 6);
  const days = Array.from({ length: 7 }, (_, i) => addDays(start, i));

  const query = useQuery({
    queryKey: ["bookings", start, end],
    queryFn: () => api.bookings(start, end),
    refetchInterval: 60_000,
  });
  const schedule = useQuery({ queryKey: ["schedule"], queryFn: api.schedule });
  const active = (query.data ?? []).filter((b) => !isCancelled(b));
  const infos = days.map((d) => (schedule.data ? dayInfo(schedule.data, d, tz) : null));

  // From the earliest opening to the latest closing of the week, widened to
  // fit a booking made outside the hours, in whole hours.
  let first = 1440;
  let last = 0;
  infos.forEach((info) =>
    info?.hours.forEach((h) => {
      first = Math.min(first, toMin(h.start));
      last = Math.max(last, toMin(h.end));
    }),
  );
  for (const b of active) {
    for (const d of days) {
      const s = span(b.starts_at, b.ends_at, d, tz);
      if (s) [first, last] = [Math.min(first, s[0]), Math.max(last, s[1])];
    }
  }
  if (first >= last) [first, last] = [9 * 60, 19 * 60];
  first = Math.floor(first / 60) * 60;
  last = Math.ceil(last / 60) * 60;
  const y = (min: number) => ((min - first) / 60) * HOUR;
  const height = y(last);
  const hours = Array.from({ length: (last - first) / 60 }, (_, i) => first + i * 60);

  const now = new Date();
  const nowMin = minuteOfDay(now, tz);
  const thisWeek = start === monday(today);

  // A click on free time starts a booking there; not in the past.
  const pick = (d: string) => (e: MouseEvent<HTMLDivElement>) => {
    if (e.target !== e.currentTarget) return;
    const min = first + Math.floor((e.nativeEvent.offsetY / HOUR) * (60 / STEP)) * STEP;
    if (d < today || (d === today && min < nowMin)) return;
    newBooking({ date: d, time: hhmm(min) });
  };

  const navBtn =
    "flex h-11 cursor-pointer items-center justify-center rounded-full bg-chip text-ink hover:bg-line disabled:opacity-40";

  return (
    <>
      <PageTitle
        over={`${fmtDayMonth(noon(start), "UTC")} – ${fmtDayMonth(noon(end), "UTC")}`}
        right={
          <div className="flex shrink-0 items-center gap-2 pb-1">
            <button
              type="button"
              className={cx(navBtn, "w-11")}
              aria-label={t("week_prev")}
              onClick={() => setStart(addDays(start, -7))}
            >
              <Icon name="back" size={16} strokeWidth={2} />
            </button>
            <button
              type="button"
              className={cx(navBtn, "px-4 text-sm")}
              disabled={thisWeek}
              onClick={() => setStart(monday(today))}
            >
              {t("week_this")}
            </button>
            <button
              type="button"
              className={cx(navBtn, "w-11")}
              aria-label={t("week_next")}
              onClick={() => setStart(addDays(start, 7))}
            >
              <Icon name="next" size={16} strokeWidth={2} />
            </button>
            <button type="button" className={cx(navBtn, "px-4 text-sm")} disabled={end < today} onClick={() => setDayOff(true)}>
              {t("day_off_mark")}
            </button>
            <CabinetTools date={thisWeek ? today : start > today ? start : today} />
          </div>
        }
      >
        {t("tab_calendar")}
      </PageTitle>

      <div className="px-5 pt-6">
        <ErrorText error={query.error ?? schedule.error} />
        <div className="grid grid-cols-[52px_repeat(7,minmax(0,1fr))]">
          <span />
          {days.map((d) => {
            const n = active.filter((b) => span(b.starts_at, b.ends_at, d, tz)).length;
            const kind = infos[days.indexOf(d)]?.kind;
            return (
              <div key={d} className="flex flex-col items-center gap-1 pb-3">
                <span className="text-xs text-muted">{fmtWeekdayShort(d)}</span>
                <span
                  className={cx(
                    "flex h-8 w-8 items-center justify-center rounded-full text-[15px]",
                    d === today ? "bg-ink text-paper" : d < today && "text-muted",
                  )}
                >
                  {dayOfMonth(d)}
                </span>
                <span className="text-[11px] text-muted">
                  {kind === "closed" || kind === "off" ? t("day_off") : n ? t("stat_bookings_n", { count: n }) : " "}
                </span>
              </div>
            );
          })}
        </div>

        <div className="grid grid-cols-[52px_repeat(7,minmax(0,1fr))] border-t border-line">
          <div className="relative" style={{ height }}>
            {hours.map((h) => (
              <span key={h} className="absolute right-2.5 text-[11px] text-muted" style={{ top: h === first ? 2 : y(h) - 7 }}>
                {hhmm(h)}
              </span>
            ))}
          </div>
          {days.map((d, i) => {
            const info = infos[i];
            const closed = info?.kind === "closed";
            return (
              <div
                key={d}
                onClick={closed ? undefined : pick(d)}
                className={cx(
                  "relative border-l border-line bg-surface",
                  closed && "bg-[repeating-linear-gradient(135deg,var(--color-hatch-a)_0_4px,var(--color-hatch-b)_4px_8px)]",
                  !closed && d >= today && "cursor-copy",
                )}
                style={{ height }}
              >
                {/* Working hours are white; the rest of the day stays grey. */}
                {!closed &&
                  info?.hours.map((h) => (
                    <span
                      key={h.start}
                      className="pointer-events-none absolute inset-x-0 bg-paper/80"
                      style={{ top: y(toMin(h.start)), height: y(toMin(h.end)) - y(toMin(h.start)) }}
                    />
                  ))}
                {hours.map((h) => (
                  <span key={h} className="pointer-events-none absolute inset-x-0 border-t border-line" style={{ top: y(h) }} />
                ))}
                {info?.kind === "part" &&
                  info.timeOffs.map((off) => {
                    const s = span(off.starts_at, off.ends_at, d, tz);
                    if (!s) return null;
                    return (
                      <span
                        key={off.id}
                        title={off.reason}
                        className="pointer-events-none absolute inset-x-0 bg-[repeating-linear-gradient(135deg,var(--color-hatch-a)_0_4px,var(--color-hatch-b)_4px_8px)]"
                        style={{ top: y(Math.max(s[0], first)), height: y(Math.min(s[1], last)) - y(Math.max(s[0], first)) }}
                      />
                    );
                  })}
                {closed && (
                  <span className="absolute inset-x-0 top-3 text-center text-xs text-muted">
                    {info.timeOff?.reason || t("day_off")}
                  </span>
                )}
                {d === today && nowMin >= first && nowMin <= last && (
                  <span className="pointer-events-none absolute inset-x-0 z-10 h-0.5 bg-ink" style={{ top: y(nowMin) }} />
                )}
                {active.map((b) => {
                  const s = span(b.starts_at, b.ends_at, d, tz);
                  if (!s) return null;
                  const top = y(s[0]);
                  const h = Math.max(y(s[1]) - top, 22);
                  const done = b.status !== "confirmed" || new Date(b.ends_at) <= now;
                  return (
                    <button
                      key={b.id}
                      type="button"
                      onClick={() => setOpen(b)}
                      aria-label={`${fmtTime(b.starts_at, tz)}, ${b.client_name}, ${b.service_name}`}
                      className={cx(
                        "absolute inset-x-1 z-[5] flex cursor-pointer overflow-hidden rounded-[10px] px-2 text-left hover:bg-accent",
                        // Half an hour fits one line: time and name side by side.
                        h < 48 ? "items-center gap-1.5" : "flex-col py-1",
                        open?.id === b.id ? "bg-accent" : done ? "bg-line text-muted" : "bg-chip ring-1 ring-line ring-inset",
                      )}
                      style={{ top: top + 2, height: h - 4 }}
                    >
                      <span className="shrink-0 text-[11px] text-muted">{fmtTime(b.starts_at, tz)}</span>
                      <span className="truncate text-[13px]">{b.client_name}</span>
                      {h >= 80 && <span className="truncate text-[11px] text-muted">{b.service_name}</span>}
                    </button>
                  );
                })}
              </div>
            );
          })}
        </div>
      </div>

      {open && <BookingSheet booking={open} tz={tz} onClose={() => setOpen(null)} />}
      {dayOff && <DayOffSheet from={start > today ? start : today} bookings={active} tz={tz} onClose={() => setDayOff(false)} />}
    </>
  );
}
