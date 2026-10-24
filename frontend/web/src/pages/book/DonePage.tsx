import { useState, type ReactNode } from "react";
import { Link, useParams } from "react-router";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { api, ApiError, type ClientBooking } from "../../api";
import { Button, ErrorText, Icon, Spinner, Textarea, buttonCls, HeaderTools } from "../../components/ui";
import { ReviewCard, StarInput } from "../../components/Stars";
import { ChatThread } from "../../components/Chat";
import { Bird, Logo } from "../../components/Logo";
import { publicOrigin } from "../../hosts";
import { fmtMoney, fmtRelativeDay, fmtTime, fmtWeekdayDate, waNumber, ymd } from "../../time";

// The client's own booking, opened by the secret link they got after booking.
export default function DonePage() {
  const { token = "" } = useParams();
  const { t } = useTranslation();
  const qc = useQueryClient();
  const booking = useQuery({ queryKey: ["client-booking", token], queryFn: () => api.clientBooking(token) });
  const cancel = useMutation({
    mutationFn: () => api.cancelClientBooking(token),
    onSuccess: (b) => qc.setQueryData(["client-booking", token], b),
  });
  const accept = useMutation({
    mutationFn: () => api.acceptClientBooking(token),
    onSuccess: (b) => qc.setQueryData(["client-booking", token], b),
  });

  const b = booking.data;
  return (
    <div className="mx-auto flex min-h-dvh max-w-md flex-col pb-10">
      <header className="flex items-center justify-between px-5 py-4">
        <Logo href={publicOrigin()} />
        <HeaderTools />
      </header>
      {booking.isPending && <Spinner />}
      {booking.error && (
        <p className="display px-5 pt-16 text-[32px]">
          {booking.error instanceof ApiError && booking.error.status === 404 ? t("booking_not_found") : booking.error.message}
        </p>
      )}
      {b && (
        <Booking
          b={b}
          onCancel={() => confirm(t("confirm_cancel_client")) && cancel.mutate()}
          cancelling={cancel.isPending}
          onAccept={() => accept.mutate()}
          accepting={accept.isPending}
        />
      )}
      <div className="px-5">
        <ErrorText error={cancel.error ?? accept.error} />
      </div>
    </div>
  );
}

function Booking({
  b,
  onCancel,
  cancelling,
  onAccept,
  accepting,
}: {
  b: ClientBooking;
  onCancel: () => void;
  cancelling: boolean;
  onAccept: () => void;
  accepting: boolean;
}) {
  const { t } = useTranslation();
  const tz = b.timezone;
  const upcoming = b.status === "confirmed" && new Date(b.starts_at).getTime() > Date.now();
  const cancelled = b.status === "cancelled_client" || b.status === "cancelled_master";
  const past = b.status === "completed" || (b.status === "confirmed" && new Date(b.ends_at).getTime() < Date.now());
  const when = `${fmtWeekdayDate(b.starts_at, tz)}, ${fmtTime(b.starts_at, tz)}`;
  const day = fmtRelativeDay(ymd(new Date(b.starts_at), tz), ymd(new Date(), tz));
  // The master moved it and waits for an answer, or cancelled it and the client may pick a new time.
  const moved = upcoming && b.moved_from !== null;
  const byMaster = b.status === "cancelled_master";
  const canMove = b.service_id !== null && (upcoming || byMaster);
  const moveLink = `/${b.master_slug}?service=${b.service_id}&step=time&move=${b.cancel_token}`;

  const title = b.review
    ? t("review_thanks")
    : b.can_review
      ? t("review_ask_title")
      : past
        ? t("visit_past")
        : moved
          ? t("moved_by_master")
          : byMaster
            ? t("cancelled_by_master")
            : cancelled
              ? t("booking_cancelled")
              : b.status === "confirmed"
                ? t("booked_title")
                : t(`status.${b.status}`);
  const waText = t("wa_client_text", { service: b.service_name, when });

  return (
    <>
      <section className="flex flex-col gap-3 px-5 pt-6">
        {cancelled ? (
          <span aria-hidden="true" className="flex h-14 w-14 items-center justify-center rounded-full bg-chip text-muted">
            <Icon name="close" size={26} strokeWidth={2} />
          </span>
        ) : (
          <Bird size={72} mood="call" />
        )}
        <h1 className="display pt-2 text-[38px]">{title}</h1>
        {moved && b.moved_from && (
          <p className="text-base text-body">
            {t("moved_from_to", { name: b.master_name, day, time: fmtTime(b.starts_at, tz) })}{" "}
            <s className="text-muted">
              {fmtWeekdayDate(b.moved_from, tz)}, {fmtTime(b.moved_from, tz)}
            </s>
          </p>
        )}
        {upcoming && !moved && (
          <p className="text-base text-body">{t("master_waits", { name: b.master_name, day, time: fmtTime(b.starts_at, tz) })}</p>
        )}
        {b.can_review && <ReviewForm b={b} />}
        {b.review && <ReviewCard review={b.review} tz={tz} master={b.master_name} className="rounded-2xl bg-surface p-4" />}
        {(moved || byMaster) && b.master_message && (
          <blockquote className="rounded-2xl bg-surface p-4 text-[15px] leading-relaxed text-body">
            «{b.master_message}» <span className="text-muted">— {b.master_name}</span>
          </blockquote>
        )}
        {moved && (
          <div className="flex flex-col gap-2 pt-2">
            <Button size="lg" disabled={accepting} onClick={onAccept}>
              {t("time_suits")}
            </Button>
            {canMove && (
              <Link to={moveLink} className={buttonCls("secondary", "lg")}>
                {t("pick_other_time")}
              </Link>
            )}
          </div>
        )}
      </section>

      <dl className="mx-5 mt-6 flex flex-col rounded-2xl bg-surface px-4">
        <Row label={t("when")}>
          <span className="first-letter:uppercase">{when}</span>
        </Row>
        <Row label={t("service")}>
          {b.service_name} · {fmtMoney(b.price)}
        </Row>
        <Row label={t("master")}>{b.master_name}</Row>
        {b.address && (
          <Row label={t("address")}>
            <a
              className="underline decoration-line underline-offset-4"
              href={`https://2gis.kg/bishkek/search/${encodeURIComponent(b.address)}`}
              target="_blank"
              rel="noopener"
            >
              {b.address}
            </a>
          </Row>
        )}
      </dl>

      {upcoming && !moved && (
        <div className="flex flex-col gap-2 px-5 pt-5">
          <Button
            size="lg"
            variant="secondary"
            onClick={() => downloadICS(b, t("ics_title", { service: b.service_name, master: b.master_name }))}
          >
            {t("add_to_calendar")}
          </Button>
          {b.master_phone && (
            <a
              className={buttonCls("secondary", "lg")}
              href={`https://wa.me/${waNumber(b.master_phone)}?text=${encodeURIComponent(waText)}`}
              target="_blank"
              rel="noopener"
            >
              {t("write_whatsapp")}
            </a>
          )}
          {b.telegram ? (
            <p className="pt-1 text-center text-[13px] text-muted">{t("tg_reminding")}</p>
          ) : (
            b.telegram_bot && (
              <a
                className={buttonCls("secondary", "lg")}
                href={`https://t.me/${b.telegram_bot}?start=b_${b.cancel_token}`}
                target="_blank"
                rel="noopener"
              >
                {t("tg_remind")}
              </a>
            )
          )}
          <p className="pt-2 text-center text-[13px] text-muted">{t("save_link_hint")}</p>
        </div>
      )}

      <BookingChat b={b} />

      <div className="mt-auto flex flex-col items-center gap-4 px-5 pt-10">
        {byMaster && canMove && (
          <Link to={moveLink} className={buttonCls("primary", "lg", "self-stretch")}>
            {t("pick_other_time")}
          </Link>
        )}
        {upcoming && !moved && canMove && (
          <Link to={moveLink} className={buttonCls("ghost")}>
            {t("move_my_booking")}
          </Link>
        )}
        {upcoming && (
          <Button variant="ghost" className="text-danger" disabled={cancelling} onClick={onCancel}>
            {t("cancel_my_booking")}
          </Button>
        )}
        <Link
          to={`/${b.master_slug}`}
          className={
            (cancelled && !(byMaster && canMove)) || past ? buttonCls("primary", "lg", "self-stretch") : buttonCls("ghost")
          }
        >
          {cancelled || past ? t("book_again") : t("to_master_page")}
        </Link>
        {b.telegram_bot && (
          <Link to="/my" className={buttonCls("ghost")}>
            {t("my_bookings_link")}
          </Link>
        )}
      </div>
    </>
  );
}

/** The chat with the master about this booking (#11). */
function BookingChat({ b }: { b: ClientBooking }) {
  const { t } = useTranslation();
  const qc = useQueryClient();
  const key = ["client-messages", b.cancel_token];
  const messages = useQuery({
    queryKey: key,
    queryFn: () => api.clientMessages(b.cancel_token),
    refetchInterval: 15_000,
  });
  const send = useMutation({
    mutationFn: (body: string) => api.sendClientMessage(b.cancel_token, body),
    onSuccess: () => qc.invalidateQueries({ queryKey: key }),
  });
  return (
    <section className="flex flex-col gap-3 px-5 pt-8" aria-labelledby="chat-title">
      <h2 id="chat-title" className="text-[13px] font-normal text-muted">
        {t("chat_with", { name: b.master_name })}
      </h2>
      <ChatThread
        messages={messages.data ?? []}
        me="client"
        tz={b.timezone}
        empty={t("chat_empty_client")}
        onSend={(body) => send.mutateAsync(body)}
        sending={send.isPending}
        error={send.error ?? messages.error}
      />
    </section>
  );
}

/** Stars and a few words about the visit; the text is optional. */
function ReviewForm({ b }: { b: ClientBooking }) {
  const { t } = useTranslation();
  const qc = useQueryClient();
  const [rating, setRating] = useState(0);
  const [text, setText] = useState("");
  const send = useMutation({
    mutationFn: () => api.reviewClientBooking(b.cancel_token, rating, text),
    onSuccess: (next) => qc.setQueryData(["client-booking", b.cancel_token], next),
  });
  return (
    <form
      className="flex flex-col gap-3"
      onSubmit={(e) => {
        e.preventDefault();
        if (rating) send.mutate();
      }}
    >
      <p className="text-base text-body">{t("review_ask_text", { name: b.master_name })}</p>
      <StarInput value={rating} onChange={setRating} />
      {rating > 0 && (
        <>
          <Textarea
            value={text}
            onChange={(e) => setText(e.target.value)}
            maxLength={1000}
            rows={3}
            placeholder={t("review_placeholder")}
            aria-label={t("review_text")}
          />
          <Button size="lg" type="submit" disabled={send.isPending}>
            {t("review_send")}
          </Button>
        </>
      )}
      <ErrorText error={send.error} />
    </form>
  );
}

function Row({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div className="flex gap-4 border-b border-line py-3.5 last:border-b-0">
      <dt className="w-20 shrink-0 text-[13px] leading-6 text-muted">{label}</dt>
      <dd className="text-[15px] leading-6">{children}</dd>
    </div>
  );
}

const icsDate = (iso: string) =>
  new Date(iso)
    .toISOString()
    .replace(/[-:]/g, "")
    .replace(/\.\d{3}/, "");
const icsText = (s: string) => s.replace(/[\;,]/g, (c) => "\\" + c).replace(/\n/g, "\\n");

/** Saves the booking as an .ics file, which phones open in their calendar. */
function downloadICS(b: ClientBooking, title: string) {
  const lines = [
    "BEGIN:VCALENDAR",
    "VERSION:2.0",
    "PRODID:-//Kaikio//Booking//RU",
    "BEGIN:VEVENT",
    `UID:${b.cancel_token}@kaikio.com`,
    `DTSTAMP:${icsDate(new Date().toISOString())}`,
    `DTSTART:${icsDate(b.starts_at)}`,
    `DTEND:${icsDate(b.ends_at)}`,
    `SUMMARY:${icsText(title)}`,
    b.address && `LOCATION:${icsText(b.address)}`,
    `URL:${location.href}`,
    "BEGIN:VALARM",
    "TRIGGER:-PT2H",
    "ACTION:DISPLAY",
    `DESCRIPTION:${icsText(title)}`,
    "END:VALARM",
    "END:VEVENT",
    "END:VCALENDAR",
  ].filter(Boolean);
  const url = URL.createObjectURL(new Blob([lines.join("\r\n")], { type: "text/calendar;charset=utf-8" }));
  const a = document.createElement("a");
  a.href = url;
  a.download = "kaikio.ics";
  a.click();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}
