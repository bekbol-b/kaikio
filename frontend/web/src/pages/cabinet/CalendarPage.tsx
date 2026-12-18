import { useEffect, useRef, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { api, type Booking } from "../../api";
import { Button, ErrorText, PageTitle, Spinner, cx, EmptyState, useDesktop } from "../../components/ui";
import { addDays, dayOfMonth, fmtDayMonth, fmtMoney, fmtWeekdayDate, fmtWeekdayShort, ymd } from "../../time";
import BookingSheet, { isCancelled } from "./BookingSheet";
import { CabinetTools, useMaster } from "./CabinetLayout";
import DayOffSheet from "./DayOffSheet";
import { dayInfo, fmtHours, fmtSpan, type DayInfo } from "./days";
import { BookingRow } from "./TodayPage";
import WeekView from "./WeekView";

const BACK = 30;
const AHEAD = 60;

/** A week by the hour on a computer, a strip of days and one day's list on a phone. */
export default function CalendarPage() {
  return useDesktop() ? <WeekView /> : <DayCalendar />;
}

function DayCalendar() {
  const { t } = useTranslation();
  const master = useMaster();
  const tz = master.timezone;
  const today = ymd(new Date(), tz);
  const [day, setDay] = useState(today);
  const [open, setOpen] = useState<Booking | null>(null);
  const [dayOff, setDayOff] = useState(false);
  const from = addDays(today, -BACK);
  const to = addDays(today, AHEAD);

  const query = useQuery({
    queryKey: ["bookings", from, to],
    queryFn: () => api.bookings(from, to),
    refetchInterval: 60_000,
  });
  const schedule = useQuery({ queryKey: ["schedule"], queryFn: api.schedule });
  const info = (d: string) => (schedule.data ? dayInfo(schedule.data, d, tz) : null);

  const byDay = new Map<string, Booking[]>();
  for (const b of query.data ?? []) {
    const d = ymd(new Date(b.starts_at), tz);
    byDay.set(d, [...(byDay.get(d) ?? []), b]);
  }
  const list = byDay.get(day) ?? [];
  const active = list.filter((b) => !isCancelled(b));
  const days = Array.from({ length: BACK + AHEAD + 1 }, (_, i) => addDays(from, i));

  // Start the strip at today.
  const strip = useRef<HTMLDivElement>(null);
  useEffect(() => {
    strip.current?.querySelector<HTMLElement>(`[data-day="${today}"]`)?.scrollIntoView({ inline: "start", block: "nearest" });
  }, [today]);

  return (
    <>
      <PageTitle
        over={fmtWeekdayDate(new Date(day + "T12:00:00Z"), "UTC")}
        right={<CabinetTools date={day >= today ? day : today} />}
      >
        {t("tab_calendar")}
      </PageTitle>

      <div ref={strip} className="scroll-x no-scrollbar flex scroll-pl-5 gap-1.5 overflow-x-auto px-5 pt-5">
        {days.map((d) => {
          const n = (byDay.get(d) ?? []).filter((b) => !isCancelled(b)).length;
          const on = d === day;
          const kind = info(d)?.kind;
          const closed = kind === "closed" || kind === "off";
          return (
            <button
              key={d}
              data-day={d}
              type="button"
              onClick={() => setDay(d)}
              className={cx(
                "relative flex h-16 w-[52px] shrink-0 cursor-pointer flex-col items-center justify-center gap-0.5 rounded-[14px] transition",
                on
                  ? "bg-ink text-paper"
                  : d < today
                    ? "text-muted hover:bg-chip"
                    : kind === "closed"
                      ? "bg-[repeating-linear-gradient(135deg,var(--color-hatch-a)_0_4px,var(--color-hatch-b)_4px_8px)] text-muted"
                      : closed
                        ? "text-faint ring-1 ring-line ring-inset hover:bg-chip"
                        : "bg-chip hover:bg-line",
              )}
            >
              <span className="text-xs">{d === today ? t("today_short") : fmtWeekdayShort(d)}</span>
              <span className="text-lg font-light">{dayOfMonth(d)}</span>
              {n > 0 && <span className={cx("absolute bottom-1.5 h-1 w-1 rounded-full", on ? "bg-accent" : "bg-ink")} />}
            </button>
          );
        })}
      </div>

      {schedule.data && (
        <DayStatus
          info={info(day)!}
          tz={tz}
          past={day < today}
          pending={active.some((b) => {
            const off = info(day)?.timeOff;
            const t = (iso: string) => new Date(iso).getTime();
            return (
              !!off &&
              b.status === "confirmed" &&
              t(b.starts_at) > Date.now() &&
              t(b.starts_at) < t(off.ends_at) &&
              t(b.ends_at) > t(off.starts_at)
            );
          })}
          onMarkOff={() => setDayOff(true)}
        />
      )}

      <div className="flex items-baseline justify-between px-5 pt-5">
        <span className="text-[13px] text-muted">{t("stat_bookings_n", { count: active.length })}</span>
        {active.length > 0 && (
          <span className="text-[13px] text-muted">
            {t(day < today ? "day_sum_past" : "day_sum", {
              sum: fmtMoney(active.filter((b) => b.status !== "no_show").reduce((s, b) => s + b.price, 0)),
            })}
          </span>
        )}
      </div>

      <div className="flex flex-col px-5 pt-1">
        {query.isPending && <Spinner />}
        <ErrorText error={query.error} />
        {query.isSuccess && list.length === 0 && <EmptyState>{t("day_empty")}</EmptyState>}
        {list.map((b) => (
          <BookingRow key={b.id} booking={b} tz={tz} onOpen={() => setOpen(b)} />
        ))}
      </div>

      {open && <BookingSheet booking={open} tz={tz} onClose={() => setOpen(null)} />}
      {dayOff && (
        <DayOffSheet
          from={day}
          bookings={(query.data ?? []).filter((b) => !isCancelled(b))}
          tz={tz}
          onClose={() => setDayOff(false)}
        />
      )}
    </>
  );
}

/** The selected day's hours or time off, with the action that changes it. */
function DayStatus({
  info,
  tz,
  past,
  pending,
  onMarkOff,
}: {
  info: DayInfo;
  tz: string;
  past: boolean;
  pending: boolean;
  onMarkOff: () => void;
}) {
  const { t } = useTranslation();
  const qc = useQueryClient();
  const remove = useMutation({
    mutationFn: async (ids: number[]) => {
      for (const id of ids) await api.deleteTimeOff(id);
    },
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["schedule"] });
      qc.invalidateQueries({ queryKey: ["slots"] });
    },
  });

  const off = info.timeOff;
  // A time off longer than this day goes away as a whole, so ask first.
  let confirmText = "";
  let text: string;
  if (off && info.kind === "closed") {
    const first = ymd(new Date(off.starts_at), tz);
    const last = ymd(new Date(new Date(off.ends_at).getTime() - 1), tz);
    const b = fmtDayMonth(new Date(new Date(off.ends_at).getTime() - 1), tz);
    // "28–30 октября" within a month, "30 октября – 2 ноября" across months.
    const range =
      first.slice(0, 7) === last.slice(0, 7) ? `${dayOfMonth(first)}–${b}` : `${fmtDayMonth(off.starts_at, tz)} – ${b}`;
    text = first === last ? t("day_closed") : t("day_closed_range", { range });
    if (first !== last) confirmText = t("day_off_remove_confirm", { range });
  } else if (off) {
    text = t("day_part", {
      hours: fmtHours(info.hours),
      off: info.timeOffs.map((o) => fmtSpan(o, info.date, tz)).join(", "),
    });
  } else if (info.kind === "off") {
    text = t("day_off_schedule");
  } else {
    text = t("day_works", { hours: fmtHours(info.hours) });
  }

  return (
    <div className="flex flex-col gap-2 px-5 pt-4">
      <div className="flex min-h-14 items-center justify-between gap-3 rounded-[14px] bg-surface py-2 pr-2 pl-4">
        <span className="text-[15px]">
          {text}
          {off?.reason && <span className="text-muted"> · {off.reason}</span>}
        </span>
        {!past && off && (
          <Button
            size="sm"
            variant="ghost"
            disabled={remove.isPending}
            onClick={() => {
              if (confirmText && !window.confirm(confirmText)) return;
              remove.mutate(info.kind === "closed" ? [off.id] : info.timeOffs.map((o) => o.id));
            }}
          >
            {t("day_off_remove")}
          </Button>
        )}
        {!past && !off && info.kind === "work" && (
          <Button size="sm" variant="ghost" onClick={onMarkOff}>
            {t("day_off_mark")}
          </Button>
        )}
      </div>
      {off && pending && !past && <p className="text-[13px] text-muted">{t("day_off_pending")}</p>}
      <ErrorText error={remove.error} />
    </div>
  );
}
