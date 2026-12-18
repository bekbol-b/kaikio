import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { api, type Booking, type Schedule } from "../../api";
import { Badge, ErrorText, Icon, PageTitle, Spinner, buttonCls, cx, EmptyState } from "../../components/ui";
import {
  cycleWorks,
  fmtDuration,
  fmtMoney,
  fmtTime,
  fmtWeekdayDate,
  hhmm,
  isoWeekday,
  minuteOfDay,
  waNumber,
  ymd,
} from "../../time";
import BookingSheet, { isCancelled, statusTone } from "./BookingSheet";
import { CabinetTools, useMaster, useNewBooking } from "./CabinetLayout";
import SetupCard from "./SetupCard";

const MIN_GAP = 30; // shorter free time isn't worth showing

type Row = { kind: "booking"; start: number; booking: Booking } | { kind: "free"; start: number; end: number };

/** Free stretches of today's working hours from `from` on, minus bookings and time off. */
function freeGaps(schedule: Schedule, bookings: Booking[], today: string, tz: string, from: number) {
  // A span that starts before today or ends after it (23:30–00:30) is clipped to the day.
  const busy: [number, number][] = [];
  const add = (from: string, to: string) => {
    const s = ymd(new Date(from), tz);
    const e = ymd(new Date(to), tz);
    if (s > today || e < today) return;
    busy.push([s < today ? 0 : minuteOfDay(from, tz), e > today ? 1440 : minuteOfDay(to, tz)]);
  };
  for (const b of bookings) add(b.starts_at, b.ends_at);
  for (const off of schedule.time_off) add(off.starts_at, off.ends_at);
  busy.sort((a, b) => a[0] - b[0]);

  const gaps: { start: number; end: number }[] = [];
  if (!cycleWorks(schedule.cycle, today)) return gaps;
  const weekday = isoWeekday(today);
  for (const wh of schedule.working_hours.filter((h) => h.weekday === weekday)) {
    const end = wh.end === "24:00" ? 1440 : Number(wh.end.slice(0, 2)) * 60 + Number(wh.end.slice(3));
    let cursor = Math.max(Number(wh.start.slice(0, 2)) * 60 + Number(wh.start.slice(3)), from);
    for (const [bs, be] of busy) {
      if (be <= cursor || bs >= end) continue;
      if (bs - cursor >= MIN_GAP) gaps.push({ start: cursor, end: bs });
      cursor = Math.max(cursor, be);
    }
    if (end - cursor >= MIN_GAP) gaps.push({ start: cursor, end });
  }
  return gaps;
}

export default function TodayPage() {
  const { t } = useTranslation();
  const master = useMaster();
  const newBooking = useNewBooking();
  const tz = master.timezone;
  const now = new Date();
  const today = ymd(now, tz);
  const [open, setOpen] = useState<Booking | null>(null);

  const bookings = useQuery({
    queryKey: ["bookings", today, today],
    queryFn: () => api.bookings(today, today),
    refetchInterval: 60_000,
  });
  const schedule = useQuery({ queryKey: ["schedule"], queryFn: api.schedule });

  const active = (bookings.data ?? []).filter((b) => !isCancelled(b));
  // Round "now" up to 5 minutes so a gap doesn't start at 13:07.
  const nowMin = Math.ceil(minuteOfDay(now, tz) / 5) * 5;
  const gaps = schedule.data ? freeGaps(schedule.data, active, today, tz, nowMin) : [];
  const rows: Row[] = [
    ...active.map((b) => ({ kind: "booking" as const, start: minuteOfDay(b.starts_at, tz), booking: b })),
    ...gaps.map((g) => ({ kind: "free" as const, ...g })),
  ].sort((a, b) => a.start - b.start);

  // Money already made (the client came, or the time has passed unmarked) and
  // money still ahead today, kept apart so the plan doesn't look like income.
  const done = (b: Booking) => b.status === "completed" || (b.status === "confirmed" && new Date(b.ends_at) <= now);
  const earned = active.filter(done).reduce((sum, b) => sum + b.price, 0);
  const ahead = active.filter((b) => b.status === "confirmed" && new Date(b.ends_at) > now).reduce((sum, b) => sum + b.price, 0);
  const freeMin = gaps.reduce((sum, g) => sum + g.end - g.start, 0);
  const next = active.find((b) => b.status === "confirmed" && new Date(b.ends_at) > now);

  return (
    <>
      <PageTitle over={fmtWeekdayDate(now, tz)} right={<CabinetTools date={today} link />}>
        {t("tab_today")}
      </PageTitle>

      <SetupCard />

      {bookings.isPending ? (
        <Spinner />
      ) : (
        // On a computer: the day's list on the left, the next client and the money on the right.
        <div className="lg:grid lg:grid-cols-[minmax(0,1fr)_360px] lg:items-start lg:gap-x-10 lg:px-5 lg:pt-6">
          <aside className="lg:sticky lg:top-6 lg:col-start-2 lg:row-start-1 lg:flex lg:flex-col-reverse">
            <div className="flex gap-6 px-5 pt-4 lg:mt-4 lg:grid lg:grid-cols-2 lg:gap-4 lg:rounded-2xl lg:bg-surface lg:p-5">
              <Stat value={String(active.length)} label={t("stat_bookings", { count: active.length })} />
              <Stat value={fmtMoney(earned)} label={t("stat_earned")} />
              <Stat value={fmtMoney(ahead)} label={t("stat_ahead")} muted />
            </div>
            {next && <NextCard booking={next} tz={tz} now={now} onOpen={() => setOpen(next)} />}
          </aside>

          <div className="flex flex-col px-5 pt-4 lg:col-start-1 lg:row-start-1 lg:px-0 lg:pt-0">
            <ErrorText error={bookings.error} />
            {freeMin > 0 && <p className="pb-1 text-[13px] text-muted">{t("free_left", { time: fmtDuration(freeMin) })}</p>}
            {rows.length === 0 && <EmptyState>{t("today_empty")}</EmptyState>}
            {rows.map((r) =>
              r.kind === "free" ? (
                <div key={`free-${r.start}`} className="flex min-h-[60px] items-center gap-3.5 border-b border-line">
                  <span className="w-11 shrink-0 text-sm text-muted">{hhmm(r.start)}</span>
                  <span className="flex-1 text-sm text-muted">{t("free_until", { time: hhmm(r.end) })}</span>
                  <button
                    type="button"
                    className={buttonCls("ghost", "sm")}
                    onClick={() => newBooking({ date: today, time: hhmm(r.start) })}
                  >
                    {t("take_slot")}
                  </button>
                </div>
              ) : (
                <BookingRow key={r.booking.id} booking={r.booking} tz={tz} onOpen={() => setOpen(r.booking)} />
              ),
            )}
          </div>
        </div>
      )}

      {open && <BookingSheet booking={open} tz={tz} onClose={() => setOpen(null)} />}
    </>
  );
}

function Stat({ value, label, muted }: { value: string; label: string; muted?: boolean }) {
  return (
    <div className="flex flex-col">
      <span className={cx("text-[22px] font-light whitespace-nowrap", muted && "text-muted")}>{value}</span>
      <span className="text-xs text-muted">{label}</span>
    </div>
  );
}

function NextCard({ booking: b, tz, now, onOpen }: { booking: Booking; tz: string; now: Date; onOpen: () => void }) {
  const { t } = useTranslation();
  const diff = Math.round((new Date(b.starts_at).getTime() - now.getTime()) / 60_000);
  const when = diff <= 0 ? t("next_now") : t("next_in", { time: fmtDuration(diff) });
  return (
    <div className="mx-5 mt-5 flex flex-col gap-2.5 rounded-2xl bg-accent p-4 lg:mx-0 lg:mt-0 lg:p-5">
      <button type="button" onClick={onOpen} className="flex cursor-pointer flex-col gap-2.5 text-left">
        <span className="flex items-baseline justify-between">
          <span className="text-[13px]">{when}</span>
          <span className="text-[22px] font-light">{fmtTime(b.starts_at, tz)}</span>
        </span>
        <span className="flex flex-col gap-0.5">
          <span className="text-lg font-medium">{b.client_name}</span>
          <span className="text-sm">
            {b.service_name} · {fmtMoney(b.price)}
          </span>
        </span>
      </button>
      <div className="flex gap-1.5">
        <a
          className={buttonCls("secondary", "md", "h-[42px] flex-1 rounded-xl bg-paper hover:bg-paper/80")}
          href={`tel:${b.client_phone}`}
        >
          {t("call")}
        </a>
        <a
          className={buttonCls("secondary", "md", "h-[42px] flex-1 rounded-xl bg-paper hover:bg-paper/80")}
          href={`https://wa.me/${waNumber(b.client_phone)}`}
          target="_blank"
          rel="noopener"
        >
          WhatsApp
        </a>
      </div>
    </div>
  );
}

export function BookingRow({ booking: b, tz, onOpen }: { booking: Booking; tz: string; onOpen: () => void }) {
  const { t } = useTranslation();
  const faded = b.status === "completed" || isCancelled(b);
  return (
    <button
      type="button"
      onClick={onOpen}
      className="flex min-h-[60px] cursor-pointer items-center gap-3.5 border-b border-line py-2 text-left"
    >
      <span className="w-11 shrink-0 text-sm text-muted">{fmtTime(b.starts_at, tz)}</span>
      <span className="flex min-w-0 flex-1 flex-col">
        <span className={cx("truncate text-[15px]", faded && "text-muted", isCancelled(b) && "line-through")}>
          {b.client_name}
        </span>
        <span className="truncate text-[13px] text-muted">
          {b.service_name} · {fmtMoney(b.price)}
        </span>
      </span>
      {b.status !== "confirmed" ? (
        <Badge tone={statusTone[b.status]}>{t(`status.${b.status}`)}</Badge>
      ) : new Date(b.ends_at).getTime() < Date.now() ? (
        <Badge>{t("mark_prompt")}</Badge>
      ) : (
        <Icon name="next" size={14} className="text-ghost" strokeWidth={2} />
      )}
    </button>
  );
}
