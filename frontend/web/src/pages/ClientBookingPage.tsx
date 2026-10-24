import { Link, useParams } from "react-router";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { api, ApiError } from "../api";
import { Button, Card, ErrorText, LangSwitch, Spinner } from "../components/ui";
import { fmtTime, fmtWeekdayDate } from "../time";

// The client's own booking, opened by the secret link they got after booking.
export default function ClientBookingPage() {
  const { token = "" } = useParams();
  const { t } = useTranslation();
  const qc = useQueryClient();
  const booking = useQuery({ queryKey: ["client-booking", token], queryFn: () => api.clientBooking(token) });
  const cancel = useMutation({
    mutationFn: () => api.cancelClientBooking(token),
    onSuccess: (b) => qc.setQueryData(["client-booking", token], b),
  });

  const b = booking.data;
  const upcoming = b && b.status === "confirmed" && new Date(b.starts_at).getTime() > Date.now();
  const cancelled = b && (b.status === "cancelled_client" || b.status === "cancelled_master");

  return (
    <div className="mx-auto flex min-h-screen max-w-xl flex-col gap-4 px-4 pb-12">
      <header className="flex items-center justify-between py-4">
        <span className="text-sm font-semibold text-slate-500">Kaikio</span>
        <LangSwitch />
      </header>
      {booking.isPending && <Spinner />}
      {booking.error && (
        <Card>
          <p className="text-center">
            {booking.error instanceof ApiError && booking.error.status === 404 ? t("booking_not_found") : booking.error.message}
          </p>
        </Card>
      )}
      {b && (
        <Card className="flex flex-col gap-3">
          <h1 className={`text-2xl font-bold ${cancelled ? "text-slate-500" : "text-green-600"}`}>
            {cancelled ? t("booking_cancelled") : b.status === "confirmed" ? t("booked_title") : t(`status.${b.status}`)}
          </h1>
          <div className="text-lg font-semibold first-letter:uppercase">
            {fmtWeekdayDate(b.starts_at, b.timezone)}, {fmtTime(b.starts_at, b.timezone)}
          </div>
          <div>
            {b.service_name} · {b.price} {t("currency")} · {b.duration_min} {t("minutes")}
          </div>
          <div>
            <span className="font-medium">{b.master_name}</span>
            {b.address && <span className="text-slate-500"> · {b.address}</span>}
          </div>
          {upcoming && (
            <>
              <p className="text-sm text-slate-500">{t("save_link_hint")}</p>
              <Button
                variant="danger"
                disabled={cancel.isPending}
                onClick={() => confirm(t("confirm_cancel_client")) && cancel.mutate()}
              >
                {t("cancel_my_booking")}
              </Button>
            </>
          )}
          <ErrorText error={cancel.error} />
          <Link to={`/${b.master_slug}`} className="text-center text-indigo-600 dark:text-indigo-400">
            {t("book_again")}
          </Link>
        </Card>
      )}
    </div>
  );
}
