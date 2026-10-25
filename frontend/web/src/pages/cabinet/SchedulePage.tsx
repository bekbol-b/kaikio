import { useEffect, useState, type FormEvent } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { api, type Cycle, type Schedule, type ScheduleTemplate, type TimeOff, type WorkingHours } from "../../api";
import { Button, Chip, cx, ErrorText, Field, IconButton, Input, Spinner, Toggle } from "../../components/ui";
import { addDays, cycleWorks, dayOfMonth, fmtDayMonth, fmtWeekdayShort, ymd } from "../../time";
import { useMaster } from "./CabinetLayout";

type Interval = { start: string; end: string };
type Week = Record<number, Interval[]>;

function toWeek(hours: WorkingHours[]): Week {
  const week: Week = { 1: [], 2: [], 3: [], 4: [], 5: [], 6: [], 7: [] };
  hours.forEach((h) => week[h.weekday].push({ start: h.start, end: h.end === "24:00" ? "23:59" : h.end }));
  return week;
}

const toMin = (hhmm: string) => Number(hhmm.slice(0, 2)) * 60 + Number(hhmm.slice(3, 5));
const toHHMM = (m: number) => `${String(Math.floor(m / 60)).padStart(2, "0")}:${String(m % 60).padStart(2, "0")}`;

// Adds a break: splits the last interval around a one-hour lunch (13:00 when
// it fits), or appends an hour after the last interval when it's too short.
function withBreak(ivs: Interval[]) {
  const last = ivs[ivs.length - 1];
  const s = toMin(last.start);
  const e = toMin(last.end);
  if (e - s >= 180) {
    let lunch = 13 * 60;
    if (lunch < s + 60 || lunch + 120 > e) lunch = s + Math.floor((e - s - 60) / 120) * 60;
    return [...ivs.slice(0, -1), { start: last.start, end: toHHMM(lunch) }, { start: toHHMM(lunch + 60), end: last.end }];
  }
  const start = Math.min(e + 60, 22 * 60);
  return [...ivs, { start: toHHMM(start), end: toHHMM(Math.min(start + 120, 23 * 60 + 59)) }];
}

export default function SchedulePage() {
  const { t } = useTranslation();
  const schedule = useQuery({ queryKey: ["schedule"], queryFn: api.schedule });
  return (
    <div className="flex flex-col pb-6">
      <div className="px-5 pt-4 lg:hidden">
        <IconButton icon="back" label={t("back")} to="/profile" />
      </div>
      <h1 className="display px-5 pt-5 text-[32px] lg:pt-7 lg:text-[40px]">{t("working_hours")}</h1>
      {schedule.isPending && <Spinner />}
      <div className="px-5">
        <ErrorText error={schedule.error} />
      </div>
      {schedule.data && (
        <>
          <HoursForm schedule={schedule.data} />
          <TimeOffSection items={schedule.data.time_off} />
        </>
      )}
    </div>
  );
}

const DAY: Interval = { start: "10:00", end: "19:00" };
const days = (ds: number[], iv: Interval): Week =>
  Object.fromEntries([1, 2, 3, 4, 5, 6, 7].map((d) => [d, ds.includes(d) ? [iv] : []])) as Week;

// What picking a template does to the week. "custom" keeps whatever is there.
const PRESETS: Record<Exclude<ScheduleTemplate, "custom">, () => Week> = {
  "5/2": () => days([1, 2, 3, 4, 5], DAY),
  "6/1": () => days([1, 2, 3, 4, 5, 6], DAY),
  "2/2": () => days([1, 2, 3, 4, 5, 6, 7], { start: "10:00", end: "20:00" }),
  evening: () => days([1, 2, 3, 4, 5, 6], { start: "18:00", end: "21:00" }),
};
const TEMPLATES: ScheduleTemplate[] = ["5/2", "6/1", "2/2", "evening", "custom"];

function HoursForm({ schedule }: { schedule: Schedule }) {
  const { t } = useTranslation();
  const { timezone: tz } = useMaster();
  const qc = useQueryClient();
  const today = ymd(new Date(), tz);
  const [template, setTemplate] = useState<ScheduleTemplate>(schedule.template);
  const [week, setWeek] = useState<Week>(() => toWeek(schedule.working_hours));
  const [cycleStart, setCycleStart] = useState(schedule.cycle?.start ?? today);
  const [saved, setSaved] = useState(false);
  // Reset to the saved hours only when they change on the server: adding a
  // day off below refetches the schedule and must not wipe unsaved edits.
  const savedKey = JSON.stringify([schedule.template, schedule.working_hours, schedule.cycle]);
  useEffect(() => {
    setTemplate(schedule.template);
    setWeek(toWeek(schedule.working_hours));
    if (schedule.cycle) setCycleStart(schedule.cycle.start);
    // oxlint-disable-next-line react-hooks/exhaustive-deps -- savedKey stands for these fields on purpose
  }, [savedKey]);

  const shift = template === "2/2";
  const cycle = shift ? { on: 2, off: 2, start: cycleStart } : null;

  const save = useMutation({
    mutationFn: () =>
      api.saveHours({
        template,
        cycle,
        // A shift works the same hours whatever the weekday.
        working_hours: (shift ? Object.keys(week).map((d) => [d, week[1]] as const) : Object.entries(week)).flatMap(([d, ivs]) =>
          ivs.map((iv) => ({ weekday: Number(d), start: iv.start, end: iv.end === "23:59" ? "24:00" : iv.end })),
        ),
      }),
    onSuccess: (s) => {
      qc.setQueryData(["schedule"], s);
      qc.invalidateQueries({ queryKey: ["slots"] });
      setSaved(true);
      setTimeout(() => setSaved(false), 2000);
    },
  });

  function pick(tpl: ScheduleTemplate) {
    setTemplate(tpl);
    if (tpl !== "custom") setWeek(PRESETS[tpl]());
  }
  const update = (d: number, ivs: Interval[]) => setWeek((w) => ({ ...w, [d]: ivs }));
  // Turning a day on or off makes it a different week, so it's no longer the template.
  const toggle = (d: number, ivs: Interval[]) => {
    update(d, ivs);
    setTemplate("custom");
  };
  const weekdays = t("weekdays", { returnObjects: true }) as string[];

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    save.mutate();
  }

  return (
    <form onSubmit={onSubmit} className="flex flex-col px-5 pt-5">
      <div className="flex gap-1.5" role="radiogroup" aria-label={t("schedule_template")}>
        {TEMPLATES.map((tpl) => (
          <Chip
            key={tpl}
            className="min-w-0 flex-auto px-2.5"
            role="radio"
            aria-checked={template === tpl}
            active={template === tpl}
            onClick={() => pick(tpl)}
          >
            {t(`tpl_${tpl.replace("/", "")}`)}
          </Chip>
        ))}
      </div>
      <p className="pt-3 text-[15px] text-muted">{t(shift ? "cycle_hint" : "hours_hint")}</p>

      {shift ? (
        <>
          <div className="flex flex-col gap-2.5 border-b border-line py-3.5">
            <span className="text-[15px]">{t("shift_hours")}</span>
            <Intervals ivs={week[1]} onChange={(ivs) => update(1, ivs)} />
          </div>
          <div className="pt-4">
            <Field label={t("cycle_start")}>
              <Input type="date" required value={cycleStart} onChange={(e) => setCycleStart(e.target.value)} />
            </Field>
          </div>
          {cycleStart && <CyclePreview cycle={{ on: 2, off: 2, start: cycleStart }} from={today} />}
        </>
      ) : (
        [1, 2, 3, 4, 5, 6, 7].map((d) => (
          <div key={d} className="flex flex-col gap-2.5 border-b border-line py-3.5">
            <Toggle
              label={weekdays[d - 1]}
              hint={week[d].length === 0 ? t("day_off") : undefined}
              checked={week[d].length > 0}
              onChange={(on) => toggle(d, on ? [DAY] : [])}
            />
            <Intervals ivs={week[d]} onChange={(ivs) => update(d, ivs)} />
          </div>
        ))
      )}
      <ErrorText error={save.error} />
      <Button type="submit" size="lg" className="mt-5" disabled={save.isPending}>
        {saved ? t("saved") : t("save")}
      </Button>
    </form>
  );
}

/** Time inputs for one day's intervals, with a button to add a break. */
function Intervals({ ivs, onChange }: { ivs: Interval[]; onChange: (ivs: Interval[]) => void }) {
  const { t } = useTranslation();
  const set = (i: number, patch: Partial<Interval>) => onChange(ivs.map((x, j) => (j === i ? { ...x, ...patch } : x)));
  return (
    <>
      {ivs.map((iv, i) => (
        <div key={i} className="flex items-center gap-2">
          <Input
            type="time"
            step={300}
            required
            aria-label={t("from")}
            className="flex-1"
            value={iv.start}
            onChange={(e) => set(i, { start: e.target.value })}
          />
          <span className="text-muted">–</span>
          <Input
            type="time"
            step={300}
            required
            aria-label={t("to_time")}
            className="flex-1"
            value={iv.end}
            onChange={(e) => set(i, { end: e.target.value })}
          />
          {i > 0 && <IconButton icon="close" label={t("delete")} onClick={() => onChange(ivs.filter((_, j) => j !== i))} />}
        </div>
      ))}
      {ivs.length > 0 && (
        <Button size="sm" variant="ghost" className="self-start" onClick={() => onChange(withBreak(ivs))}>
          {t("add_interval")}
        </Button>
      )}
    </>
  );
}

/** The next two weeks of a shift cycle, so the master can check it lines up with their real shifts. */
function CyclePreview({ cycle, from }: { cycle: Cycle; from: string }) {
  const { t } = useTranslation();
  const dates = Array.from({ length: 14 }, (_, i) => addDays(from, i));
  return (
    <div className="flex flex-col gap-2 pt-4">
      <span className="text-sm text-muted">{t("cycle_preview")}</span>
      <div className="grid grid-cols-7 gap-1.5">
        {dates.map((d) => {
          const works = cycleWorks(cycle, d);
          return (
            <div
              key={d}
              className={cx(
                "flex flex-col items-center rounded-[10px] py-1.5 text-xs",
                works ? "bg-accent text-ink" : "bg-chip text-faint",
              )}
              title={works ? undefined : t("day_off")}
            >
              <span>{fmtWeekdayShort(d)}</span>
              <span className="text-[15px] font-medium">{dayOfMonth(d)}</span>
            </div>
          );
        })}
      </div>
    </div>
  );
}

function TimeOffSection({ items }: { items: TimeOff[] }) {
  const { t } = useTranslation();
  const { timezone: tz } = useMaster();
  const qc = useQueryClient();
  const [from, setFrom] = useState("");
  const [to, setTo] = useState("");
  const [reason, setReason] = useState("");
  const refresh = () => {
    qc.invalidateQueries({ queryKey: ["schedule"] });
    qc.invalidateQueries({ queryKey: ["slots"] });
  };

  // Whole days in the master's timezone: [from 00:00, day after "to" 00:00).
  const add = useMutation({
    mutationFn: () => api.addTimeOff(`${from}T00:00`, `${addDays(to || from, 1)}T00:00`, reason),
    onSuccess: () => {
      setFrom("");
      setTo("");
      setReason("");
      refresh();
    },
  });
  const remove = useMutation({ mutationFn: api.deleteTimeOff, onSuccess: refresh });

  return (
    <section className="flex flex-col gap-3 px-5 pt-10">
      <h2 className="text-[22px] font-light tracking-tight">{t("time_off")}</h2>
      {items.length === 0 && <p className="text-[15px] text-muted">{t("no_time_off")}</p>}
      {items.map((x) => {
        const a = fmtDayMonth(x.starts_at, tz);
        const b = fmtDayMonth(new Date(new Date(x.ends_at).getTime() - 1), tz);
        return (
          <div key={x.id} className="flex items-center justify-between gap-2 rounded-[14px] bg-surface py-2 pr-2 pl-4">
            <span className="text-[15px]">
              {a === b ? a : `${a} – ${b}`}
              {x.reason && <span className="text-muted"> · {x.reason}</span>}
            </span>
            <IconButton icon="close" label={t("delete")} onClick={() => remove.mutate(x.id)} className="bg-paper" />
          </div>
        );
      })}
      <form
        className="flex flex-col gap-3 pt-2"
        onSubmit={(e) => {
          e.preventDefault();
          add.mutate();
        }}
      >
        <div className="grid grid-cols-2 gap-3">
          <Field label={t("from")}>
            <Input type="date" required value={from} onChange={(e) => setFrom(e.target.value)} />
          </Field>
          <Field label={t("to")}>
            <Input type="date" min={from} value={to} onChange={(e) => setTo(e.target.value)} />
          </Field>
        </div>
        <Field label={t("reason")}>
          <Input maxLength={100} value={reason} onChange={(e) => setReason(e.target.value)} />
        </Field>
        <ErrorText error={add.error ?? remove.error} />
        <Button type="submit" variant="secondary" disabled={add.isPending}>
          {t("add_time_off")}
        </Button>
      </form>
    </section>
  );
}
