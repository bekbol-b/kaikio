import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { api, type PublicMaster, type Service } from "../../api";
import { BottomBar, Button, ErrorText, IconButton, Spinner, cx } from "../../components/ui";
import { dayOfMonth, fmtDuration, fmtMoney, fmtTime, fmtWeekdayDate, fmtWeekdayShort, ymd } from "../../time";

const DAYS = 14;

export function StepHeader({ step, onBack }: { step: number; onBack: () => void }) {
  const { t } = useTranslation();
  return (
    <div className="flex items-center justify-between px-5 pt-4">
      <IconButton icon="back" label={t("back")} onClick={onBack} />
      <span className="text-[13px] text-muted">{t("step_of", { n: step })}</span>
    </div>
  );
}

const PARTS = [
  { key: "morning", test: (h: number) => h < 12 },
  { key: "afternoon", test: (h: number) => h >= 12 && h < 17 },
  { key: "evening", test: (h: number) => h >= 17 },
] as const;

export default function TimeStep({
  master: m,
  service: s,
  selected,
  onSelect,
  onBack,
  onNext,
}: {
  master: PublicMaster;
  service: Service;
  selected: string | null;
  onSelect: (iso: string | null) => void;
  onBack: () => void;
  onNext: () => void;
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

  return (
    <div className="mx-auto min-h-dvh max-w-md pb-40">
      <StepHeader step={1} onBack={onBack} />
      <div className="px-5 pt-6">
        <h1 className="display text-[34px]">{t("when_title")}</h1>
        <p className="mt-2 text-[15px] text-muted">
          {s.name} · {fmtDuration(s.duration_min)} · {fmtMoney(s.price)}
        </p>
      </div>

      {slots.isPending && <Spinner />}
      <div className="px-5">
        <ErrorText error={slots.error} />
      </div>
      {slots.isSuccess && !firstFree && <p className="px-5 pt-8 text-[15px] text-muted">{t("no_slots")}</p>}

      {firstFree && current && (
        <>
          <div className="no-scrollbar flex gap-1.5 overflow-x-auto px-5 pt-6">
            {days.map((d) => {
              const off = d.slots.length === 0;
              const on = d.date === current.date;
              return (
                <button
                  key={d.date}
                  type="button"
                  disabled={off}
                  onClick={() => {
                    setDay(d.date);
                    if (d.date !== selectedDay) onSelect(null);
                  }}
                  className={cx(
                    "flex h-16 w-[52px] shrink-0 cursor-pointer flex-col items-center justify-center gap-0.5 rounded-[14px] transition disabled:cursor-default",
                    on ? "bg-ink text-white" : off ? "text-ghost line-through" : "bg-chip hover:bg-line",
                  )}
                >
                  <span className="text-xs">{d.date === today ? t("today_short") : fmtWeekdayShort(d.date)}</span>
                  <span className="text-lg font-light">{dayOfMonth(d.date)}</span>
                </button>
              );
            })}
          </div>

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
          </div>
        </>
      )}

      <BottomBar>
        {selected && (
          <span className="text-center text-[13px] text-muted first-letter:uppercase">
            {t("you_chose", { when: `${fmtWeekdayDate(selected, tz)}, ${fmtTime(selected, tz)}` })}
          </span>
        )}
        <Button size="lg" disabled={!selected} onClick={onNext}>
          {t("next")}
        </Button>
      </BottomBar>
    </div>
  );
}
