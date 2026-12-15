import { useState, type FormEvent } from "react";
import { Link } from "react-router";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import i18n from "../../i18n";
import { api, type Booking, type BookingStatus } from "../../api";
import { Badge, Button, ErrorText, Field, Icon, Input, Sheet, Textarea, buttonCls } from "../../components/ui";
import { Stars } from "../../components/Stars";
import { publicOrigin } from "../../hosts";
import { fmtDayMonth, fmtMoney, fmtPhone, fmtTime, fmtWeekdayDate, waNumber, ymd } from "../../time";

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
  // Moving or cancelling asks for a note to the client, then offers to send them the link.
  const [change, setChange] = useState<"move" | "cancel" | null>(null);
  const [changed, setChanged] = useState<{ kind: "move" | "cancel"; booking: Booking } | null>(null);
  const refresh = () => {
    qc.invalidateQueries({ queryKey: ["bookings"] });
    qc.invalidateQueries({ queryKey: ["clients"] });
    qc.invalidateQueries({ queryKey: ["client"] });
  };
  const update = useMutation({
    mutationFn: (status: BookingStatus) => api.setBookingStatus(b.id, status),
    onSuccess: () => {
      refresh();
      onClose();
    },
  });
  const started = new Date(b.starts_at).getTime() <= Date.now();

  if (changed) {
    return (
      <Sheet open onClose={onClose} title={t(changed.kind === "move" ? "moved_title" : "cancelled_title")}>
        <TellClient kind={changed.kind} before={b} after={changed.booking} tz={tz} />
      </Sheet>
    );
  }
  if (change) {
    return (
      <Sheet open onClose={onClose} title={t(change === "move" ? "move_booking" : "cancel_booking")}>
        <ChangeForm
          kind={change}
          booking={b}
          tz={tz}
          onBack={() => setChange(null)}
          onDone={(after) => {
            refresh();
            setChanged({ kind: change, booking: after });
          }}
        />
      </Sheet>
    );
  }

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
            {b.moved_from && b.status === "confirmed" && <Badge>{t("waiting_client")}</Badge>}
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
            <Link
              to={`/messages/${b.id}`}
              state={{ client_name: b.client_name, service_name: b.service_name, starts_at: b.starts_at }}
              onClick={onClose}
              className={buttonCls("secondary", "md", "flex-1 bg-paper hover:bg-paper/70")}
            >
              {t("chat_open")}
            </Link>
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
            {!started && (
              // One per line: "Жазылууну жокко чыгаруу" doesn't fit half of a 360px screen.
              <div className="flex flex-col gap-2">
                <Button variant="secondary" onClick={() => setChange("move")}>
                  {t("move_booking")}
                </Button>
                <Button variant="danger" onClick={() => setChange("cancel")}>
                  {t("cancel_booking")}
                </Button>
              </div>
            )}
            {started && (
              <Button
                variant="danger"
                disabled={update.isPending}
                onClick={() => confirm(t("confirm_cancel")) && update.mutate("cancelled_master")}
              >
                {t("cancel_booking")}
              </Button>
            )}
          </div>
        )}
        <ReviewRow booking={b} onOpen={onClose} />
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

const REVIEW_DAYS = 30;

/**
 * After a visit: the client's stars, or a WhatsApp message asking for a
 * review, in the client's language, with the link to their booking page.
 */
function ReviewRow({ booking: b, onOpen }: { booking: Booking; onOpen: () => void }) {
  const { t } = useTranslation();
  if (b.review_rating !== null) {
    return (
      <Link to="/reviews" onClick={onOpen} className="flex items-center justify-between gap-3 rounded-2xl bg-surface px-4 py-3.5">
        <span className="text-[15px]">{t("client_review")}</span>
        <span className="flex items-center gap-2">
          <Stars rating={b.review_rating} />
          <Icon name="next" size={16} className="text-faint" strokeWidth={2} />
        </span>
      </Link>
    );
  }
  const now = Date.now();
  const visit = b.status === "completed" || (b.status === "confirmed" && new Date(b.ends_at).getTime() < now);
  const recent = now - new Date(b.starts_at).getTime() < REVIEW_DAYS * 86_400_000;
  if (!visit || !recent || !b.client_token) return null;
  const ct = i18n.getFixedT(b.client_locale || i18n.language);
  const text = ct("wa_review", { name: b.client_name, link: `${publicOrigin()}/b/${b.client_token}` });
  return (
    <a
      className={buttonCls("secondary", "lg")}
      href={`https://wa.me/${waNumber(b.client_phone)}?text=${encodeURIComponent(text)}`}
      target="_blank"
      rel="noopener"
    >
      {t("ask_review")}
    </a>
  );
}

/** A new time (for a move) and a note to the client. */
function ChangeForm({
  kind,
  booking: b,
  tz,
  onBack,
  onDone,
}: {
  kind: "move" | "cancel";
  booking: Booking;
  tz: string;
  onBack: () => void;
  onDone: (b: Booking) => void;
}) {
  const { t } = useTranslation();
  const [date, setDate] = useState(ymd(new Date(b.starts_at), tz));
  const [time, setTime] = useState(fmtTime(b.starts_at, tz));
  const [message, setMessage] = useState("");
  const save = useMutation({
    mutationFn: () =>
      kind === "move"
        ? api.moveBooking(b.id, `${date}T${time}`, message)
        : api.setBookingStatus(b.id, "cancelled_master", message),
    onSuccess: onDone,
  });
  function onSubmit(e: FormEvent) {
    e.preventDefault();
    save.mutate();
  }
  const unchanged = kind === "move" && date === ymd(new Date(b.starts_at), tz) && time === fmtTime(b.starts_at, tz);

  return (
    <form onSubmit={onSubmit} className="flex flex-col gap-4 pb-5">
      <p className="text-[15px] text-muted">
        {b.client_name} · {b.service_name} · <span className="first-letter:uppercase">{fmtWeekdayDate(b.starts_at, tz)}</span>,{" "}
        {fmtTime(b.starts_at, tz)}
      </p>
      {kind === "move" && (
        <div className="grid grid-cols-2 gap-3">
          <Field label={t("new_date")}>
            <Input type="date" required value={date} onChange={(e) => setDate(e.target.value)} />
          </Field>
          <Field label={t("new_time")}>
            <Input type="time" step={300} required value={time} onChange={(e) => setTime(e.target.value)} />
          </Field>
        </div>
      )}
      <Field label={t("message_to_client")} hint={t("message_to_client_hint")}>
        <Textarea
          rows={3}
          maxLength={500}
          value={message}
          placeholder={t("message_to_client_placeholder")}
          onChange={(e) => setMessage(e.target.value)}
        />
      </Field>
      <ErrorText error={save.error} />
      <Button type="submit" size="lg" variant={kind === "move" ? "primary" : "danger"} disabled={save.isPending || unchanged}>
        {t(kind === "move" ? "move_booking" : "cancel_booking")}
      </Button>
      <Button variant="ghost" className="self-center" onClick={onBack}>
        {t("back")}
      </Button>
    </form>
  );
}

/**
 * Kaikio doesn't message clients yet, so after a change the master sends the
 * client their booking link in WhatsApp, written in the client's language.
 */
function TellClient({ kind, before, after, tz }: { kind: "move" | "cancel"; before: Booking; after: Booking; tz: string }) {
  const { t } = useTranslation();
  const [copied, setCopied] = useState(false);
  const lang = after.client_locale || i18n.language;
  const ct = i18n.getFixedT(lang);
  const when = (iso: string) => `${fmtDayMonth(iso, tz, lang)}, ${fmtTime(iso, tz)}`;
  const link = `${publicOrigin()}/b/${after.client_token}`;
  const text = ct(kind === "move" ? "wa_moved" : "wa_cancelled", {
    name: after.client_name,
    old: when(before.starts_at),
    new: when(after.starts_at),
    message: after.master_message ? ` ${after.master_message}` : "",
    link,
  });

  async function copy() {
    try {
      await navigator.clipboard.writeText(link);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    } catch {
      // The link is shown on screen to copy by hand.
    }
  }

  return (
    <div className="flex flex-col gap-4 pb-5">
      <p className="text-[15px] text-body">
        {kind === "move" ? t("moved_text", { when: when(after.starts_at) }) : t("cancelled_text")} {t("tell_client")}
      </p>
      <p className="rounded-2xl bg-surface p-4 text-[15px] leading-relaxed whitespace-pre-line text-body [overflow-wrap:anywhere]">
        {text}
      </p>
      <a
        className={buttonCls("primary", "lg")}
        href={`https://wa.me/${waNumber(after.client_phone)}?text=${encodeURIComponent(text)}`}
        target="_blank"
        rel="noopener"
      >
        {t("send_whatsapp")}
      </a>
      <Button variant="secondary" onClick={copy}>
        {copied ? t("copied") : t("copy_client_link")}
      </Button>
    </div>
  );
}
