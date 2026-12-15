import { useEffect, useState } from "react";
import { useNavigate, useParams } from "react-router";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { api, type Booking } from "../../api";
import { Badge, Button, ErrorText, IconButton, Initial, Spinner, Textarea, buttonCls, canGoBack, cx } from "../../components/ui";
import { fmtDayMonth, fmtMoney, fmtPhone, waNumber } from "../../time";
import BookingSheet, { isCancelled, statusTone } from "./BookingSheet";
import { useMaster, useNewBooking } from "./CabinetLayout";
import { segment } from "./ClientsPage";

export default function ClientPage() {
  const { phone = "" } = useParams();
  const { t } = useTranslation();
  const master = useMaster();
  const navigate = useNavigate();
  const newBooking = useNewBooking();
  const tz = master.timezone;
  const query = useQuery({ queryKey: ["client", phone], queryFn: () => api.client(phone) });
  const [open, setOpen] = useState<Booking | null>(null);

  if (query.isPending) return <Spinner />;
  if (query.error) {
    return (
      <div className="flex flex-col gap-4 px-5 pt-4">
        <IconButton icon="back" label={t("back")} to="/clients" />
        <ErrorText error={query.error} />
      </div>
    );
  }
  const { client: c, bookings } = query.data;
  const seg = segment(c);
  const lastService = bookings.find((b) => !isCancelled(b));

  return (
    <div className="pb-6">
      <div className="px-5 pt-4 lg:hidden">
        <IconButton icon="back" label={t("back")} onClick={() => (canGoBack() ? history.back() : navigate("/clients"))} />
      </div>

      <div className="flex items-center gap-4 px-5 pt-5">
        <Initial name={c.name} size={56} />
        <div className="flex min-w-0 flex-col gap-0.5">
          <h1 className="text-[26px] font-light tracking-tight break-words">{c.name}</h1>
          <span className="text-sm text-muted">{fmtPhone(c.phone)}</span>
        </div>
      </div>

      {seg && (
        <div className="flex gap-1.5 px-5 pt-4">
          <Badge tone={seg === "lost" ? "plain" : "accent"}>{t(`segment_${seg}`)}</Badge>
        </div>
      )}

      <div className="mx-5 mt-4 grid grid-cols-3 gap-1.5">
        <Stat value={String(c.visits)} label={t("visits_word", { count: c.visits })} />
        <Stat value={fmtMoney(c.spent, true)} label={t("spent_total")} />
        <Stat value={String(c.no_shows)} label={t("no_shows_word")} />
      </div>

      <div className="flex gap-1.5 px-5 pt-4">
        <a
          className={buttonCls("secondary", "md", "flex-1")}
          href={`https://wa.me/${waNumber(c.phone)}`}
          target="_blank"
          rel="noopener"
        >
          WhatsApp
        </a>
        <a className={buttonCls("secondary", "md", "flex-1")} href={`tel:${c.phone}`}>
          {t("call")}
        </a>
      </div>

      <NoteEditor phone={c.phone} note={c.note} />

      <section className="flex flex-col px-5 pt-6">
        <span className="pb-1 text-[13px] text-muted">{t("history")}</span>
        {bookings.map((b) => (
          <button
            key={b.id}
            type="button"
            onClick={() => setOpen(b)}
            className="flex min-h-[52px] cursor-pointer items-center gap-3 border-b border-line py-2 text-left"
          >
            <span className="w-24 shrink-0 text-[13px] whitespace-nowrap text-muted">{fmtDayMonth(b.starts_at, tz)}</span>
            <span className={cx("min-w-0 flex-1 truncate text-[15px]", isCancelled(b) && "text-muted line-through")}>
              {b.service_name}
            </span>
            {b.status !== "completed" && b.status !== "confirmed" ? (
              <Badge tone={statusTone[b.status]}>{t(`status.${b.status}`)}</Badge>
            ) : (
              <span className="text-sm whitespace-nowrap">{fmtMoney(b.price, true)}</span>
            )}
          </button>
        ))}
      </section>

      <div className="px-5 pt-6">
        <Button
          size="lg"
          onClick={() => newBooking({ name: c.name, phone: c.phone, serviceId: lastService?.service_id ?? null })}
        >
          {t("book_again_master")}
        </Button>
      </div>
      {open && <BookingSheet booking={open} tz={tz} onClose={() => setOpen(null)} />}
    </div>
  );
}

function Stat({ value, label }: { value: string; label: string }) {
  return (
    <div className="flex flex-col gap-0.5 rounded-xl bg-surface px-3 py-3">
      <span className="text-[20px] font-light whitespace-nowrap">{value}</span>
      <span className="text-xs text-muted">{label}</span>
    </div>
  );
}

/** The master's private note; saved when the field loses focus. */
function NoteEditor({ phone, note }: { phone: string; note: string }) {
  const { t } = useTranslation();
  const qc = useQueryClient();
  const [value, setValue] = useState(note);
  const [saved, setSaved] = useState(false);
  useEffect(() => {
    setValue(note);
  }, [note]);
  const save = useMutation({
    mutationFn: () => api.saveClientNote(phone, value),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["clients"] });
      qc.invalidateQueries({ queryKey: ["client", phone] });
      setSaved(true);
      setTimeout(() => setSaved(false), 1500);
    },
  });
  return (
    <section className="flex flex-col gap-2 px-5 pt-6">
      <span className="flex justify-between text-[13px] text-muted">
        {t("private_note")}
        {saved && <span className="text-ok">{t("saved")}</span>}
      </span>
      <Textarea
        rows={3}
        maxLength={2000}
        placeholder={t("private_note_placeholder")}
        value={value}
        onChange={(e) => setValue(e.target.value)}
        onBlur={() => value !== note && save.mutate()}
        className="bg-accent-soft focus:bg-paper"
      />
      <ErrorText error={save.error} />
    </section>
  );
}
