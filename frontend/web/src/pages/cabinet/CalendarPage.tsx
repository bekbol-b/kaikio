import { useEffect, useRef, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { api, type Booking } from "../../api";
import { ErrorText, PageTitle, Spinner, cx, EmptyState } from "../../components/ui";
import { addDays, dayOfMonth, fmtMoney, fmtWeekdayDate, fmtWeekdayShort, ymd } from "../../time";
import BookingSheet, { isCancelled } from "./BookingSheet";
import { CabinetTools, useMaster } from "./CabinetLayout";
import { BookingRow } from "./TodayPage";

const BACK = 30;
const AHEAD = 60;

export default function CalendarPage() {
  const { t } = useTranslation();
  const master = useMaster();
  const tz = master.timezone;
  const today = ymd(new Date(), tz);
  const [day, setDay] = useState(today);
  const [open, setOpen] = useState<Booking | null>(null);
  const from = addDays(today, -BACK);
  const to = addDays(today, AHEAD);

  const query = useQuery({
    queryKey: ["bookings", from, to],
    queryFn: () => api.bookings(from, to),
    refetchInterval: 60_000,
  });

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
          return (
            <button
              key={d}
              data-day={d}
              type="button"
              onClick={() => setDay(d)}
              className={cx(
                "relative flex h-16 w-[52px] shrink-0 cursor-pointer flex-col items-center justify-center gap-0.5 rounded-[14px] transition",
                on ? "bg-ink text-paper" : d < today ? "text-muted hover:bg-chip" : "bg-chip hover:bg-line",
              )}
            >
              <span className="text-xs">{d === today ? t("today_short") : fmtWeekdayShort(d)}</span>
              <span className="text-lg font-light">{dayOfMonth(d)}</span>
              {n > 0 && <span className={cx("absolute bottom-1.5 h-1 w-1 rounded-full", on ? "bg-accent" : "bg-ink")} />}
            </button>
          );
        })}
      </div>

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
    </>
  );
}
