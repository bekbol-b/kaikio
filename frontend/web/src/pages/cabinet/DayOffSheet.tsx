import { useState, type FormEvent } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { api, type Booking } from "../../api";
import { Button, Chip, ErrorText, Field, Input, Sheet, Toggle } from "../../components/ui";
import { addDays, minuteOfDay, ymd } from "../../time";

const REASONS = ["reason_vacation", "reason_sick", "reason_personal"] as const;

const isDate = (d: string) => /^\d{4}-\d{2}-\d{2}$/.test(d);
const toMin = (hhmm: string) => Number(hhmm.slice(0, 2)) * 60 + Number(hhmm.slice(3, 5));

/**
 * "Can't make it": closes whole days (from `from` to an inclusive end date)
 * or some hours of one day, with a reason. `bookings` are the active ones
 * around, to warn about those the master still has to move or cancel.
 */
export default function DayOffSheet({
  from: initial,
  bookings,
  tz,
  onClose,
}: {
  from: string;
  bookings: Booking[];
  tz: string;
  onClose: () => void;
}) {
  const { t } = useTranslation();
  const qc = useQueryClient();
  const [from, setFrom] = useState(initial);
  const [to, setTo] = useState(initial);
  const [wholeDay, setWholeDay] = useState(true);
  const [start, setStart] = useState("10:00");
  const [end, setEnd] = useState("14:00");
  const [chip, setChip] = useState("");
  const [custom, setCustom] = useState("");
  const reason = chip ? t(chip) : custom;

  const last = wholeDay && to > from ? to : from;
  // Bookings that fall into the closed days or hours; the date inputs are empty while being edited.
  const affected = !isDate(from)
    ? 0
    : bookings.filter((b) => {
        const d = ymd(new Date(b.starts_at), tz);
        if (wholeDay) return d >= from && d <= last;
        return d === from && minuteOfDay(b.starts_at, tz) < toMin(end) && minuteOfDay(b.ends_at, tz) > toMin(start);
      }).length;

  const add = useMutation({
    // In the master's timezone: whole days are [from 00:00, day after "to" 00:00).
    mutationFn: () =>
      wholeDay
        ? api.addTimeOff(`${from}T00:00`, `${addDays(last, 1)}T00:00`, reason)
        : api.addTimeOff(`${from}T${start}`, `${from}T${end}`, reason),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["schedule"] });
      qc.invalidateQueries({ queryKey: ["slots"] });
      onClose();
    },
  });

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    add.mutate();
  }

  return (
    <Sheet open onClose={onClose} title={t("day_off_title")}>
      <form onSubmit={onSubmit} className="flex flex-col gap-4 pb-5">
        <Toggle label={t("whole_day")} checked={wholeDay} onChange={setWholeDay} />
        {wholeDay ? (
          <div className="grid grid-cols-2 gap-3">
            <Field label={t("from")}>
              <Input type="date" required value={from} onChange={(e) => setFrom(e.target.value)} />
            </Field>
            <Field label={t("to")}>
              <Input type="date" required min={from} value={to} onChange={(e) => setTo(e.target.value)} />
            </Field>
          </div>
        ) : (
          <>
            <Field label={t("date")}>
              <Input type="date" required value={from} onChange={(e) => setFrom(e.target.value)} />
            </Field>
            <div className="grid grid-cols-2 gap-3">
              <Field label={t("from")}>
                <Input type="time" step={300} required value={start} onChange={(e) => setStart(e.target.value)} />
              </Field>
              <Field label={t("to_time")}>
                <Input type="time" step={300} required min={start} value={end} onChange={(e) => setEnd(e.target.value)} />
              </Field>
            </div>
          </>
        )}
        {/* Not a Field: a <label> around the chips would make a tap anywhere press the first one. */}
        <div role="group" aria-labelledby="day-off-reason" className="flex flex-col gap-1.5">
          <span id="day-off-reason" className="text-[13px] text-muted">
            {t("reason")}
          </span>
          <div className="flex flex-col gap-2.5">
            <div className="flex flex-wrap gap-2">
              {REASONS.map((r) => (
                <Chip
                  key={r}
                  active={chip === r}
                  onClick={() => {
                    setChip(chip === r ? "" : r);
                    setCustom("");
                  }}
                >
                  {t(r)}
                </Chip>
              ))}
            </div>
            <Input
              maxLength={100}
              value={custom}
              placeholder={t("reason_other")}
              onChange={(e) => {
                setCustom(e.target.value);
                setChip("");
              }}
              aria-label={t("reason")}
            />
          </div>
        </div>
        {affected > 0 && (
          <p className="rounded-[14px] bg-accent-soft px-4 py-3 text-[15px]">
            {t("day_off_has_bookings", {
              bookings: t("stat_bookings_n", { count: affected }),
            })}
          </p>
        )}
        <ErrorText error={add.error} />
        <Button type="submit" size="lg" disabled={add.isPending}>
          {t("day_off_save")}
        </Button>
      </form>
    </Sheet>
  );
}
