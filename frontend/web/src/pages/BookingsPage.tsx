import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { api, type Booking, type BookingStatus } from "../api";
import { Badge, Button, Card, ErrorText, Spinner } from "../components/ui";
import { addDays, fmtTime, fmtWeekdayDate, ymd } from "../time";
import { useMaster } from "./CabinetLayout";

const tone: Record<BookingStatus, "slate" | "green" | "red" | "indigo"> = {
  confirmed: "indigo",
  completed: "green",
  no_show: "red",
  cancelled_client: "slate",
  cancelled_master: "slate",
};

export default function BookingsPage() {
  const { t } = useTranslation();
  const master = useMaster();
  const tz = master.timezone;
  const [range, setRange] = useState<"upcoming" | "past">("upcoming");
  const today = ymd(new Date(), tz);
  const [from, to] = range === "upcoming" ? [today, addDays(today, 60)] : [addDays(today, -90), today];

  const query = useQuery({
    queryKey: ["bookings", from, to],
    queryFn: () => api.bookings(from, to),
    refetchInterval: 60_000,
  });

  const now = Date.now();
  const items = (query.data ?? []).filter((b) =>
    range === "upcoming" ? new Date(b.ends_at).getTime() >= now : new Date(b.ends_at).getTime() < now,
  );
  if (range === "past") items.reverse();

  let lastDay = "";
  return (
    <div className="flex flex-col gap-3">
      <div className="flex gap-2">
        {(["upcoming", "past"] as const).map((r) => (
          <Button key={r} size="sm" variant={range === r ? "primary" : "secondary"} onClick={() => setRange(r)}>
            {t(r)}
          </Button>
        ))}
      </div>
      {query.isPending && <Spinner />}
      <ErrorText error={query.error} />
      {query.isSuccess && items.length === 0 && <p className="py-8 text-center text-slate-500">{t("no_bookings")}</p>}
      {items.map((b) => {
        const day = fmtWeekdayDate(b.starts_at, tz);
        const header = day !== lastDay ? <h3 className="mt-2 font-semibold first-letter:uppercase">{day}</h3> : null;
        lastDay = day;
        return (
          <div key={b.id} className="flex flex-col gap-2">
            {header}
            <BookingCard booking={b} tz={tz} />
          </div>
        );
      })}
    </div>
  );
}

function BookingCard({ booking: b, tz }: { booking: Booking; tz: string }) {
  const { t } = useTranslation();
  const qc = useQueryClient();
  const update = useMutation({
    mutationFn: (status: BookingStatus) => api.setBookingStatus(b.id, status),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["bookings"] }),
  });
  const inactive = b.status === "cancelled_client" || b.status === "cancelled_master";

  return (
    <Card className={`flex flex-col gap-1.5 ${inactive ? "opacity-60" : ""}`}>
      <div className="flex flex-wrap items-baseline justify-between gap-2">
        <strong className="text-lg">
          {fmtTime(b.starts_at, tz)}–{fmtTime(b.ends_at, tz)}
        </strong>
        <Badge tone={tone[b.status]}>{t(`status.${b.status}`)}</Badge>
      </div>
      <div>
        {b.service_name} · {b.price} {t("currency")}
      </div>
      <div>
        {b.client_name} ·{" "}
        <a className="text-indigo-600 dark:text-indigo-400" href={`tel:${b.client_phone}`}>
          {b.client_phone}
        </a>
      </div>
      {b.client_note && <div className="text-sm text-slate-500">{b.client_note}</div>}
      {b.status === "confirmed" && (
        <div className="mt-2 flex flex-wrap gap-2">
          <Button size="sm" variant="secondary" disabled={update.isPending} onClick={() => update.mutate("completed")}>
            {t("mark_completed")}
          </Button>
          <Button size="sm" variant="secondary" disabled={update.isPending} onClick={() => update.mutate("no_show")}>
            {t("mark_no_show")}
          </Button>
          <Button
            size="sm"
            variant="danger"
            disabled={update.isPending}
            onClick={() => confirm(t("confirm_cancel")) && update.mutate("cancelled_master")}
          >
            {t("cancel_booking")}
          </Button>
        </div>
      )}
      <ErrorText error={update.error} />
    </Card>
  );
}
