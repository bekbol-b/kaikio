import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { api, type DaySlots, type PublicMaster, type Service, type Span } from "../../api";
import { BottomBar, Button, ErrorText, IconButton, Spinner, cx } from "../../components/ui";
import { Bird } from "../../components/Logo";
import { dayOfMonth, fmtDuration, fmtMoney, fmtTime, fmtWeekdayDate, fmtWeekdayShort, hhmm, minuteOfDay, ymd } from "../../time";

const DAYS = 14;

export function StepHeader({ step, onBack }: { step?: number; onBack: () => void }) {
  const { t } = useTranslation();
  return (
    <div className="flex items-center justify-between px-5 pt-4">
      <IconButton icon="back" label={t("back")} onClick={onBack} />
      {step && <span className="text-[13px] text-muted">{t("step_of", { n: step })}</span>}
    </div>
  );
}

const PARTS = [
  { key: "morning", test: (h: number) => h < 12 },
  { key: "afternoon", test: (h: number) => h >= 12 && h < 17 },
  { key: "evening", test: (h: number) => h >= 17 },
] as const;

const total = (spans: Span[]) => spans.reduce((sum, x) => sum + x.end - x.start, 0);

/** Part of a [from, to) scale as CSS percentages. */
const place = (x: Span, from: number, to: number) => ({
  offset: `${((x.start - from) / (to - from)) * 100}%`,
  size: `${((x.end - x.start) / (to - from)) * 100}%`,
});

export default function TimeStep({
  master: m,
  service: s,
  selected,
  notice,
  onSelect,
  onBack,
  onNext,
  nextLabel,
  busy,
}: {
  master: PublicMaster;
  service: Service;
  selected: string | null;
  notice: string | null;
  onSelect: (iso: string | null) => void;
  onBack: () => void;
  onNext: () => void;
  nextLabel?: string;
  busy?: boolean;
}) {
  const { t } = useTranslation();
  const tz = m.timezone;
  const today = ymd(new Date(), tz);
  const slots = useQuery({
    queryKey: ["slots", m.slug, s.id, today, DAYS],
    queryFn: () => api.slots(m.slug, s.id, today, DAYS),
  });

  const days = slots.data?.days ?? [];
  const selectedDay = selected ? ymd(new Date(selected), tz) : null;
  const firstFree = days.find((d) => d.slots.length > 0)?.date ?? null;
  const [day, setDay] = useState<string | null>(null);
  const current = days.find((d) => d.date === (day ?? selectedDay ?? firstFree));

  // One scale for every day's bar, so busy mornings line up across days.
  const opens = days.flatMap((d) => d.open);
  const from = opens.length ? Math.min(...opens.map((x) => x.start)) : 0;
  const to = opens.length ? Math.max(...opens.map((x) => x.end)) : 1440;

  const pick: Span | null = selected
    ? { start: minuteOfDay(selected, tz), end: minuteOfDay(selected, tz) + s.duration_min }
    : null;

  return (
    <div className="mx-auto min-h-dvh max-w-md pb-40">
      {/* Moving a booking is one step, not the first of two. */}
      <StepHeader step={nextLabel ? undefined : 1} onBack={onBack} />
      <div className="px-5 pt-6">
        <h1 className="display text-[34px]">{t("when_title")}</h1>
        <p className="mt-2 text-[15px] text-muted">
          {s.name} · {fmtDuration(s.duration_min)} · {fmtMoney(s.price)}
        </p>
      </div>

      {notice && <p className="mx-5 mt-5 rounded-xl bg-accent-soft px-4 py-3 text-[15px]">{notice}</p>}
      {slots.isPending && <Spinner />}
      <div className="px-5">
        <ErrorText error={slots.error} />
      </div>
      {slots.isSuccess && !firstFree && (
        <div className="flex items-center gap-4 px-5 pt-8">
          <Bird size={56} mood="sleep" />
          <p className="text-[15px] text-muted">{t("no_slots")}</p>
        </div>
      )}

      {firstFree && current && (
        <>
          <div className="scroll-x no-scrollbar flex gap-1.5 overflow-x-auto px-5 pt-6">
            {days.map((d) => (
              <DayChip
                key={d.date}
                day={d}
                today={today}
                on={d.date === current.date}
                from={from}
                to={to}
                onClick={() => {
                  setDay(d.date);
                  if (d.date !== selectedDay) onSelect(null);
                }}
              />
            ))}
          </div>

          <DayRibbon day={current} pick={current.date === selectedDay ? pick : null} duration={s.duration_min} />

          <div className="flex flex-col gap-5 px-5 pt-6">
            {PARTS.map((p) => {
              const list = current.slots.filter((x) => p.test(Number(x.time.slice(0, 2))));
              if (list.length === 0) return null;
              return (
                <div key={p.key} className="flex flex-col gap-2">
                  <span className="text-[13px] text-muted">{t(p.key)}</span>
                  <div className="grid grid-cols-4 gap-1.5">
                    {list.map((x) => (
                      <button
                        key={x.starts_at}
                        type="button"
                        onClick={() => onSelect(x.starts_at)}
                        aria-pressed={x.starts_at === selected}
                        className={cx(
                          "h-[46px] cursor-pointer rounded-xl text-[15px] transition",
                          x.starts_at === selected ? "bg-accent" : "bg-chip hover:bg-line",
                        )}
                      >
                        {x.time}
                      </button>
                    ))}
                  </div>
                </div>
              );
            })}
            {current.slots.length === 0 && (
              <div className="flex items-center gap-3">
                <Bird size={40} mood="sleep" />
                <p className="text-[15px] text-muted">{t("day_full")}</p>
              </div>
            )}
          </div>
        </>
      )}

      <BottomBar>
        {selected && pick && (
          <span className="text-center text-[13px] text-muted first-letter:uppercase">
            {t("you_chose", { when: `${fmtWeekdayDate(selected, tz)}, ${fmtTime(selected, tz)}–${hhmm(pick.end)}` })}
          </span>
        )}
        <Button size="lg" disabled={!selected || busy} onClick={onNext}>
          {nextLabel ?? t("next")}
        </Button>
      </BottomBar>
    </div>
  );
}

/** A day button with a thin vertical bar: the working day from top (morning) to bottom, taken parts dark. */
function DayChip({
  day: d,
  today,
  on,
  from,
  to,
  onClick,
}: {
  day: DaySlots;
  today: string;
  on: boolean;
  from: number;
  to: number;
  onClick: () => void;
}) {
  const { t } = useTranslation();
  const off = d.open.length === 0;
  const full = !off && d.slots.length === 0;
  const load = off ? 0 : Math.round((total(d.busy) / total(d.open)) * 100);
  return (
    <button
      type="button"
      disabled={off}
      onClick={onClick}
      aria-label={`${d.date}: ${off ? t("day_off") : t("day_load", { n: load })}`}
      className={cx(
        "flex h-[72px] w-[60px] shrink-0 cursor-pointer items-center justify-center gap-2 rounded-[14px] transition disabled:cursor-default",
        on ? "bg-ink text-paper" : off ? "text-ghost" : "bg-chip hover:bg-line",
      )}
    >
      <span className={cx("flex flex-col items-center gap-0.5", (off || full) && !on && "opacity-50")}>
        <span className="text-xs">{d.date === today ? t("today_short") : fmtWeekdayShort(d.date)}</span>
        <span className={cx("text-lg font-light", off && "line-through")}>{dayOfMonth(d.date)}</span>
      </span>
      {!off && (
        <span aria-hidden="true" className="relative h-10 w-[5px] overflow-hidden rounded-full">
          {d.open.map((x) => {
            const p = place(x, from, to);
            return (
              <span
                key={`o${x.start}`}
                className={cx("absolute inset-x-0", on ? "bg-paper/25" : "bg-paper")}
                style={{ top: p.offset, height: p.size }}
              />
            );
          })}
          {d.busy.map((x) => {
            const p = place(x, from, to);
            return (
              <span
                key={`b${x.start}`}
                className={cx("absolute inset-x-0", on ? "bg-accent" : "bg-ink/70")}
                style={{ top: p.offset, height: p.size }}
              />
            );
          })}
        </span>
      )}
    </button>
  );
}

/** The chosen day as one line from opening to closing: taken parts grey, the client's pick yellow. */
function DayRibbon({ day: d, pick, duration }: { day: DaySlots; pick: Span | null; duration: number }) {
  const { t } = useTranslation();
  if (d.open.length === 0) return null;
  const from = d.open[0].start;
  const to = d.open[d.open.length - 1].end;
  const free = total(d.open) - total(d.busy);
  // Hour marks, at most about five so they don't crowd.
  const stepH = Math.max(1, Math.ceil((to - from) / 60 / 5));
  const marks: number[] = [];
  for (let h = Math.ceil(from / 60); h * 60 <= to; h += stepH) marks.push(h * 60);

  return (
    <div className="px-5 pt-5">
      <div className="flex items-baseline justify-between pb-2 text-[13px]">
        <span className="text-muted">{t("day_plan")}</span>
        <span className="text-muted">{t("free_of", { free: fmtDuration(free), all: fmtDuration(total(d.open)) })}</span>
      </div>
      <div className="relative h-7 overflow-hidden rounded-lg bg-surface">
        {d.open.map((x) => {
          const p = place(x, from, to);
          return <span key={`o${x.start}`} className="absolute inset-y-0 bg-chip" style={{ left: p.offset, width: p.size }} />;
        })}
        {d.busy.map((x) => {
          const p = place(x, from, to);
          return (
            <span
              key={`b${x.start}`}
              className="absolute inset-y-0 bg-[repeating-linear-gradient(135deg,var(--color-hatch-a)_0_4px,var(--color-hatch-b)_4px_8px)]"
              style={{ left: p.offset, width: p.size }}
            />
          );
        })}
        {pick && (
          <span
            className="absolute inset-y-0 rounded-md bg-accent ring-2 ring-paper"
            style={{ left: place(pick, from, to).offset, width: place(pick, from, to).size }}
          />
        )}
      </div>
      <div className="relative h-5 text-[11px] text-faint">
        {marks.map((x) => (
          <span key={x} className="absolute top-1 -translate-x-1/2" style={{ left: `${((x - from) / (to - from)) * 100}%` }}>
            {Math.floor(x / 60)}
          </span>
        ))}
      </div>
      <div className="flex gap-4 pt-1 text-xs text-muted">
        <span className="flex items-center gap-1.5">
          <span className="h-2.5 w-2.5 rounded-sm bg-[repeating-linear-gradient(135deg,var(--color-hatch-a)_0_2px,var(--color-hatch-b)_2px_4px)]" />
          {t("legend_busy")}
        </span>
        <span className="flex items-center gap-1.5">
          <span className="h-2.5 w-2.5 rounded-sm bg-chip ring-1 ring-line" />
          {t("legend_free")}
        </span>
        <span className="flex items-center gap-1.5">
          <span className="h-2.5 w-2.5 rounded-sm bg-accent" />
          {t("legend_yours", { d: fmtDuration(duration) })}
        </span>
      </div>
    </div>
  );
}
