import { useEffect, useState, type FormEvent } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { api, type Schedule, type TimeOff, type WorkingHours } from "../api";
import { Button, Card, ErrorText, Field, Input, Spinner } from "../components/ui";
import { addDays, fmtDayMonth } from "../time";
import { useMaster } from "./CabinetLayout";

type Week = Record<number, { start: string; end: string }[]>;

function toWeek(hours: WorkingHours[]): Week {
  const week: Week = { 1: [], 2: [], 3: [], 4: [], 5: [], 6: [], 7: [] };
  hours.forEach((h) => week[h.weekday].push({ start: h.start, end: h.end === "24:00" ? "23:59" : h.end }));
  return week;
}

const toMin = (hhmm: string) => Number(hhmm.slice(0, 2)) * 60 + Number(hhmm.slice(3, 5));
const toHHMM = (m: number) => `${String(Math.floor(m / 60)).padStart(2, "0")}:${String(m % 60).padStart(2, "0")}`;

// Adds a break: splits the last interval around a one-hour lunch (13:00 when
// it fits), or appends an hour after the last interval when it's too short.
function withBreak(ivs: { start: string; end: string }[]) {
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
  const schedule = useQuery({ queryKey: ["schedule"], queryFn: api.schedule });
  if (schedule.isPending) return <Spinner />;
  if (schedule.error) return <ErrorText error={schedule.error} />;
  return (
    <div className="flex flex-col gap-4">
      <HoursForm schedule={schedule.data} />
      <TimeOffCard items={schedule.data.time_off} />
    </div>
  );
}

function HoursForm({ schedule }: { schedule: Schedule }) {
  const { t } = useTranslation();
  const qc = useQueryClient();
  const [week, setWeek] = useState<Week>(() => toWeek(schedule.working_hours));
  const [saved, setSaved] = useState(false);
  useEffect(() => setWeek(toWeek(schedule.working_hours)), [schedule.working_hours]);

  const save = useMutation({
    mutationFn: () =>
      api.saveHours(
        Object.entries(week).flatMap(([d, ivs]) =>
          ivs.map((iv) => ({ weekday: Number(d), start: iv.start, end: iv.end === "23:59" ? "24:00" : iv.end })),
        ),
      ),
    onSuccess: (s) => {
      qc.setQueryData(["schedule"], s);
      setSaved(true);
      setTimeout(() => setSaved(false), 2000);
    },
  });

  const update = (d: number, ivs: { start: string; end: string }[]) => setWeek((w) => ({ ...w, [d]: ivs }));
  const weekdays = t("weekdays", { returnObjects: true }) as string[];

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    save.mutate();
  }

  return (
    <Card>
      <form onSubmit={onSubmit} className="flex flex-col gap-4">
        <div>
          <h2 className="text-lg font-semibold">{t("working_hours")}</h2>
          <p className="text-sm text-slate-500">{t("hours_hint")}</p>
        </div>
        {[1, 2, 3, 4, 5, 6, 7].map((d) => {
          const ivs = week[d];
          return (
            <div key={d} className="flex flex-col gap-2 border-t border-slate-100 pt-3 sm:flex-row sm:items-start dark:border-slate-800">
              <label className="flex w-40 shrink-0 items-center gap-2 pt-2">
                <input
                  type="checkbox"
                  className="h-4 w-4 accent-indigo-600"
                  checked={ivs.length > 0}
                  onChange={(e) => update(d, e.target.checked ? [{ start: "10:00", end: "19:00" }] : [])}
                />
                {weekdays[d - 1]}
              </label>
              <div className="flex flex-col gap-2">
                {ivs.length === 0 && <span className="pt-2 text-slate-500">{t("day_off")}</span>}
                {ivs.map((iv, i) => (
                  <div key={i} className="flex items-center gap-2">
                    <Input
                      type="time"
                      step={300}
                      required
                      className="w-32"
                      value={iv.start}
                      onChange={(e) => update(d, ivs.map((x, j) => (j === i ? { ...x, start: e.target.value } : x)))}
                    />
                    –
                    <Input
                      type="time"
                      step={300}
                      required
                      className="w-32"
                      value={iv.end}
                      onChange={(e) => update(d, ivs.map((x, j) => (j === i ? { ...x, end: e.target.value } : x)))}
                    />
                    {i > 0 && (
                      <Button size="sm" variant="secondary" aria-label={t("delete")} onClick={() => update(d, ivs.filter((_, j) => j !== i))}>
                        ×
                      </Button>
                    )}
                  </div>
                ))}
                {ivs.length > 0 && (
                  <Button
                    size="sm"
                    variant="ghost"
                    className="self-start px-0"
                    onClick={() => update(d, withBreak(ivs))}
                  >
                    {t("add_interval")}
                  </Button>
                )}
              </div>
            </div>
          );
        })}
        <Button type="submit" disabled={save.isPending}>
          {saved ? t("saved") : t("save")}
        </Button>
        <ErrorText error={save.error} />
      </form>
    </Card>
  );
}

function TimeOffCard({ items }: { items: TimeOff[] }) {
  const { t } = useTranslation();
  const { timezone: tz } = useMaster();
  const qc = useQueryClient();
  const [from, setFrom] = useState("");
  const [to, setTo] = useState("");
  const [reason, setReason] = useState("");
  const refresh = () => qc.invalidateQueries({ queryKey: ["schedule"] });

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
    <Card className="flex flex-col gap-4">
      <h2 className="text-lg font-semibold">{t("time_off")}</h2>
      {items.length === 0 && <p className="text-sm text-slate-500">{t("no_time_off")}</p>}
      {items.map((x) => {
        const a = fmtDayMonth(x.starts_at, tz);
        const b = fmtDayMonth(new Date(new Date(x.ends_at).getTime() - 1), tz);
        return (
          <div key={x.id} className="flex items-center justify-between gap-2">
            <span>
              {a === b ? a : `${a} – ${b}`}
              {x.reason && <span className="text-slate-500"> · {x.reason}</span>}
            </span>
            <Button size="sm" variant="danger" onClick={() => remove.mutate(x.id)}>
              {t("delete")}
            </Button>
          </div>
        );
      })}
      <form
        className="flex flex-col gap-3"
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
        <Button type="submit" variant="secondary" disabled={add.isPending}>
          {t("add_time_off")}
        </Button>
        <ErrorText error={add.error ?? remove.error} />
      </form>
    </Card>
  );
}
