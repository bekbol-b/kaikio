import { Link } from "react-router";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { api, type Booking, type BookingStatus } from "../../api";
import { Badge, Button, ErrorText, Sheet, buttonCls } from "../../components/ui";
import { fmtMoney, fmtPhone, fmtTime, fmtWeekdayDate, waNumber } from "../../time";

export const statusTone: Record<BookingStatus, "plain" | "accent" | "ok" | "danger"> = {
  confirmed: "accent",
  completed: "ok",
  no_show: "danger",
  cancelled_client: "plain",
  cancelled_master: "plain",
};

export const isCancelled = (b: Booking) => b.status === "cancelled_client" || b.status === "cancelled_master";

/** One booking with what the master can do about it. */
export default function BookingSheet({ booking: b, tz, onClose }: { booking: Booking; tz: string; onClose: () => void }) {
  const { t } = useTranslation();
  const qc = useQueryClient();
  const update = useMutation({
    mutationFn: (status: BookingStatus) => api.setBookingStatus(b.id, status),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["bookings"] });
      qc.invalidateQueries({ queryKey: ["clients"] });
      qc.invalidateQueries({ queryKey: ["client"] });
      onClose();
    },
  });
  const started = new Date(b.starts_at).getTime() <= Date.now();

  return (
    <Sheet open onClose={onClose} title={`${fmtTime(b.starts_at, tz)}–${fmtTime(b.ends_at, tz)}`}>
      <div className="flex flex-col gap-5 pb-4">
        <div className="flex flex-col gap-1">
          <span className="text-[13px] text-muted first-letter:uppercase">{fmtWeekdayDate(b.starts_at, tz)}</span>
          <span className="text-lg">{b.service_name}</span>
          <span className="text-[15px] text-muted">{fmtMoney(b.price)}</span>
          <div className="flex flex-wrap gap-1.5 pt-1">
            <Badge tone={statusTone[b.status]}>{t(`status.${b.status}`)}</Badge>
            {b.source === "manual" && <Badge>{t("added_manually")}</Badge>}
          </div>
        </div>

        <div className="flex flex-col gap-3 rounded-2xl bg-surface p-4">
          <Link to={`/clients/${encodeURIComponent(b.client_phone)}`} onClick={onClose} className="flex flex-col gap-0.5">
            <span className="text-lg">{b.client_name}</span>
            <span className="text-sm text-muted">{fmtPhone(b.client_phone)}</span>
          </Link>
          {b.client_note && <p className="text-[15px] leading-relaxed text-body">«{b.client_note}»</p>}
          <div className="flex gap-1.5">
            <a className={buttonCls("secondary", "md", "flex-1 bg-paper hover:bg-paper/70")} href={`tel:${b.client_phone}`}>
              {t("call")}
            </a>
            <a
              className={buttonCls("secondary", "md", "flex-1 bg-paper hover:bg-paper/70")}
              href={`https://wa.me/${waNumber(b.client_phone)}`}
              target="_blank"
              rel="noopener"
            >
              WhatsApp
            </a>
          </div>
        </div>

        {b.status === "confirmed" && (
          <div className="flex flex-col gap-2">
            {started && (
              <div className="grid grid-cols-2 gap-2">
                <Button disabled={update.isPending} onClick={() => update.mutate("completed")}>
                  {t("mark_completed")}
                </Button>
                <Button variant="secondary" disabled={update.isPending} onClick={() => update.mutate("no_show")}>
                  {t("mark_no_show")}
                </Button>
              </div>
            )}
            <Button
              variant="danger"
              disabled={update.isPending}
              onClick={() => confirm(t("confirm_cancel")) && update.mutate("cancelled_master")}
            >
              {t("cancel_booking")}
            </Button>
          </div>
        )}
        {(b.status === "completed" || b.status === "no_show") && (
          <Button variant="ghost" className="self-center" disabled={update.isPending} onClick={() => update.mutate("confirmed")}>
            {t("undo_mark")}
          </Button>
        )}
        <ErrorText error={update.error} />
      </div>
    </Sheet>
  );
}
