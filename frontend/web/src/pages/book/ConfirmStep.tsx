import { useState, type FormEvent } from "react";
import { useNavigate } from "react-router";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { api, ApiError, type PublicMaster, type Service } from "../../api";
import { BottomBar, Button, ErrorText, Field, Input, PhoneInput, Textarea, fullPhone, localPhone } from "../../components/ui";
import { fmtDayMonth, fmtMoney, fmtTime, fmtWeekdayShort, ymd } from "../../time";
import { StepHeader } from "./TimeStep";

// The client's name and number, kept on their phone so the next booking is one tap.
const CLIENT_KEY = "kaikio_client";

function savedClient(): { name: string; phone: string } {
  try {
    const v = JSON.parse(localStorage.getItem(CLIENT_KEY) ?? "{}");
    return { name: typeof v.name === "string" ? v.name : "", phone: typeof v.phone === "string" ? v.phone : "" };
  } catch {
    return { name: "", phone: "" };
  }
}

export default function ConfirmStep({
  master: m,
  service: s,
  slot,
  onBack,
  onTaken,
}: {
  master: PublicMaster;
  service: Service;
  slot: string;
  onBack: () => void;
  onTaken: () => void;
}) {
  const { t, i18n } = useTranslation();
  const navigate = useNavigate();
  const qc = useQueryClient();
  const saved = savedClient();
  const [name, setName] = useState(saved.name);
  const [phone, setPhone] = useState(localPhone(saved.phone));
  const [note, setNote] = useState("");
  const [noteOpen, setNoteOpen] = useState(false);
  const tz = m.timezone;

  const book = useMutation({
    mutationFn: () =>
      api.book(m.slug, {
        service_id: s.id,
        starts_at: slot,
        client_name: name,
        client_phone: fullPhone(phone),
        client_note: note,
        locale: i18n.language,
      }),
    onSuccess: (b) => {
      try {
        localStorage.setItem(CLIENT_KEY, JSON.stringify({ name: b.client_name, phone: b.client_phone }));
      } catch {
        // ignore
      }
      qc.setQueryData(["client-booking", b.cancel_token], b);
      qc.invalidateQueries({ queryKey: ["slots", m.slug] });
      navigate(`/b/${b.cancel_token}`, { replace: true });
    },
    onError: (err) => {
      if (err instanceof ApiError && err.code === "slot_unavailable") {
        qc.invalidateQueries({ queryKey: ["slots", m.slug] });
        alert(err.message);
        onTaken();
      }
    },
  });

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    book.mutate();
  }

  const day = ymd(new Date(slot), tz);
  return (
    <form onSubmit={onSubmit} className="mx-auto min-h-dvh max-w-md pb-40">
      <StepHeader step={2} onBack={onBack} />
      <h1 className="display px-5 pt-6 text-[34px]">{t("almost_done")}</h1>

      <div className="mx-5 mt-5 flex items-center gap-3 rounded-2xl bg-surface p-3">
        <span
          aria-hidden="true"
          className="flex h-14 w-14 shrink-0 items-center justify-center rounded-xl bg-accent text-xl font-light"
        >
          {s.name.trim()[0]?.toUpperCase()}
        </span>
        <span className="flex min-w-0 flex-col gap-0.5">
          <span className="text-base">{s.name}</span>
          <span className="text-[13px] text-muted first-letter:uppercase">
            {fmtWeekdayShort(day)}, {fmtDayMonth(slot, tz)}, {fmtTime(slot, tz)} · {fmtMoney(s.price)}
          </span>
          <span className="text-[13px] text-muted">
            {m.display_name}
            {m.address && ` · ${m.address}`}
          </span>
        </span>
      </div>

      <div className="flex flex-col gap-4 px-5 pt-6">
        <Field label={t("your_name")}>
          <Input required maxLength={100} autoComplete="name" value={name} onChange={(e) => setName(e.target.value)} />
        </Field>
        <Field label={t("your_phone")} hint={t("phone_hint")}>
          <PhoneInput required value={phone} onChange={setPhone} />
        </Field>
        {noteOpen ? (
          <Field label={t("note")}>
            <Textarea rows={2} maxLength={1000} autoFocus value={note} onChange={(e) => setNote(e.target.value)} />
          </Field>
        ) : (
          <Button variant="ghost" className="self-start" onClick={() => setNoteOpen(true)}>
            {t("add_note")}
          </Button>
        )}
        <ErrorText error={book.error instanceof ApiError && book.error.code === "slot_unavailable" ? null : book.error} />
      </div>

      <BottomBar>
        <Button type="submit" size="lg" disabled={book.isPending}>
          {t("book_submit")}
        </Button>
        <span className="text-center text-xs text-muted">{t("book_footnote")}</span>
      </BottomBar>
    </form>
  );
}
