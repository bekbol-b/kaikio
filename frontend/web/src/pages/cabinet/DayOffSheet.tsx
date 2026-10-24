import { useState, type FormEvent } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { api } from "../../api";
import {
  Button,
  Chip,
  ErrorText,
  Field,
  Input,
  Sheet,
} from "../../components/ui";
import { addDays } from "../../time";

const REASONS = ["reason_vacation", "reason_sick", "reason_personal"] as const;

/**
 * Marks whole days off, from `from` to an inclusive end date, with a reason.
 * `bookingsOn` counts active bookings on a date, to warn that they stay.
 */
export default function DayOffSheet({
  from: initial,
  bookingsOn,
  onClose,
}: {
  from: string;
  bookingsOn: (date: string) => number;
  onClose: () => void;
}) {
  const { t } = useTranslation();
  const qc = useQueryClient();
  const [from, setFrom] = useState(initial);
  const [to, setTo] = useState(initial);
  const [chip, setChip] = useState("");
  const [custom, setCustom] = useState("");
  const reason = chip ? t(chip) : custom;

  const last = to < from ? from : to;
  // The date inputs are empty while being edited; count only a real range.
  let affected = 0;
  if (/^\d{4}-\d{2}-\d{2}$/.test(from) && /^\d{4}-\d{2}-\d{2}$/.test(last)) {
    for (let d = from, i = 0; d <= last && i < 366; d = addDays(d, 1), i++)
      affected += bookingsOn(d);
  }

  const add = useMutation({
    // Whole days in the master's timezone: [from 00:00, day after "to" 00:00).
    mutationFn: () =>
      api.addTimeOff(`${from}T00:00`, `${addDays(last, 1)}T00:00`, reason),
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
        <div className="grid grid-cols-2 gap-3">
          <Field label={t("from")}>
            <Input
              type="date"
              required
              value={from}
              onChange={(e) => setFrom(e.target.value)}
            />
          </Field>
          <Field label={t("to")}>
            <Input
              type="date"
              required
              min={from}
              value={to}
              onChange={(e) => setTo(e.target.value)}
            />
          </Field>
        </div>
        {/* Not a Field: a <label> around the chips would make a tap anywhere press the first one. */}
        <div
          role="group"
          aria-labelledby="day-off-reason"
          className="flex flex-col gap-1.5"
        >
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
