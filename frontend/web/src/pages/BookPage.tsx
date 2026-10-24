import { useEffect, useState, type FormEvent, type ReactNode } from "react";
import { useNavigate, useParams } from "react-router";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { api, ApiError, type PublicMaster, type Service } from "../api";
import { Button, Card, ErrorText, Field, Input, LangSwitch, Spinner, Textarea } from "../components/ui";
import { dayOfMonth, fmtTime, fmtWeekdayDate, fmtWeekdayShort, ymd } from "../time";

const DAYS = 14;

export default function BookPage() {
  const { slug = "" } = useParams();
  const { t, i18n } = useTranslation();
  const master = useQuery({ queryKey: ["public-master", slug], queryFn: () => api.publicMaster(slug) });

  // First visit: show the page in the master's language unless the client picked one.
  useEffect(() => {
    let chosen = null;
    try {
      chosen = localStorage.getItem("kaikio_lang");
    } catch {
      // ignore
    }
    if (master.data && !chosen) i18n.changeLanguage(master.data.locale);
  }, [master.data, i18n]);

  return (
    <div className="mx-auto flex min-h-screen max-w-xl flex-col gap-4 px-4 pb-12">
      <header className="flex items-center justify-between py-4">
        <span className="text-sm font-semibold text-slate-500">{t("book_title")}</span>
        <LangSwitch />
      </header>
      {master.isPending && <Spinner />}
      {master.error && (
        <Card>
          <p className="text-center">
            {master.error instanceof ApiError && master.error.status === 404 ? t("master_not_found") : master.error.message}
          </p>
        </Card>
      )}
      {master.data && <Booking master={master.data} />}
      <footer className="mt-auto pt-8 text-center text-xs text-slate-400">
        <a href="/">Kaikio</a>
      </footer>
    </div>
  );
}

function Booking({ master }: { master: PublicMaster }) {
  const { t } = useTranslation();
  const [service, setService] = useState<Service | null>(null);
  const [slot, setSlot] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);

  return (
    <>
      <Card>
        <h1 className="text-2xl font-bold">{master.display_name}</h1>
        {master.address && <p className="text-slate-500">{master.address}</p>}
        {master.phone && (
          <a href={`tel:${master.phone}`} className="text-indigo-600 dark:text-indigo-400">
            {master.phone}
          </a>
        )}
        {master.bio && <p className="mt-2 whitespace-pre-line text-sm">{master.bio}</p>}
      </Card>

      <Step title={t("choose_service")} done={!!service} onChange={() => (setService(null), setSlot(null))} summary={service && <ServiceLine s={service} />}>
        {master.services.length === 0 && <p className="text-slate-500">{t("no_public_services")}</p>}
        <div className="flex flex-col gap-2">
          {master.services.map((s) => (
            <button
              key={s.id}
              type="button"
              onClick={() => setService(s)}
              className="cursor-pointer rounded-xl p-3 text-left ring-1 ring-slate-200 hover:ring-indigo-500 dark:ring-slate-700"
            >
              <ServiceLine s={s} />
              {s.description && <div className="mt-1 text-sm text-slate-500">{s.description}</div>}
            </button>
          ))}
        </div>
      </Step>

      {service && (
        <Step
          title={t("choose_time")}
          done={!!slot}
          onChange={() => setSlot(null)}
          summary={slot && <SlotLine iso={slot} tz={master.timezone} />}
        >
          {notice && <p className="text-sm text-red-600">{notice}</p>}
          <SlotPicker
            slug={master.slug}
            service={service}
            tz={master.timezone}
            onPick={(iso) => (setSlot(iso), setNotice(null))}
          />
        </Step>
      )}

      {service && slot && <ClientForm slug={master.slug} service={service} slot={slot} onTaken={(msg) => (setSlot(null), setNotice(msg))} />}
    </>
  );
}

function Step({
  title,
  done,
  summary,
  onChange,
  children,
}: {
  title: string;
  done: boolean;
  summary: ReactNode;
  onChange: () => void;
  children: ReactNode;
}) {
  const { t } = useTranslation();
  return (
    <Card className="flex flex-col gap-3">
      <div className="flex items-center justify-between">
        <h2 className="font-semibold">{title}</h2>
        {done && (
          <Button size="sm" variant="ghost" onClick={onChange}>
            {t("change")}
          </Button>
        )}
      </div>
      {done ? summary : children}
    </Card>
  );
}

function ServiceLine({ s }: { s: Service }) {
  const { t } = useTranslation();
  return (
    <div className="flex items-baseline justify-between gap-3">
      <span className="font-medium">{s.name}</span>
      <span className="shrink-0 text-sm text-slate-500">
        {s.price} {t("currency")} · {s.duration_min} {t("minutes")}
      </span>
    </div>
  );
}

function SlotLine({ iso, tz }: { iso: string; tz: string }) {
  return (
    <span className="font-medium first-letter:uppercase">
      {fmtWeekdayDate(iso, tz)}, {fmtTime(iso, tz)}
    </span>
  );
}

function SlotPicker({ slug, service, tz, onPick }: { slug: string; service: Service; tz: string; onPick: (iso: string) => void }) {
  const { t } = useTranslation();
  const today = ymd(new Date(), tz);
  const slots = useQuery({
    queryKey: ["slots", slug, service.id, today],
    queryFn: () => api.slots(slug, service.id, today, DAYS),
  });
  const [day, setDay] = useState<string | null>(null);

  if (slots.isPending) return <Spinner />;
  if (slots.error) return <ErrorText error={slots.error} />;

  const days = slots.data.days;
  const firstFree = days.find((d) => d.slots.length > 0)?.date ?? null;
  const current = day ?? firstFree;
  if (!firstFree) return <p className="text-slate-500">{t("no_slots")}</p>;
  const selected = days.find((d) => d.date === current)!;

  return (
    <div className="flex flex-col gap-3">
      <div className="-mx-1 flex gap-2 overflow-x-auto px-1 pb-1">
        {days.map((d) => {
          const empty = d.slots.length === 0;
          return (
            <button
              key={d.date}
              type="button"
              disabled={empty}
              onClick={() => setDay(d.date)}
              className={`flex w-14 shrink-0 cursor-pointer flex-col items-center rounded-xl py-2 text-sm disabled:cursor-default disabled:opacity-40 ${
                d.date === current ? "bg-indigo-600 text-white" : "ring-1 ring-slate-200 dark:ring-slate-700"
              }`}
            >
              <span className="text-xs">{fmtWeekdayShort(d.date)}</span>
              <span className="text-lg font-semibold">{dayOfMonth(d.date)}</span>
            </button>
          );
        })}
      </div>
      {selected.slots.length === 0 ? (
        <p className="text-slate-500">{t("no_slots_day")}</p>
      ) : (
        <div className="grid grid-cols-4 gap-2 sm:grid-cols-5">
          {selected.slots.map((s) => (
            <button
              key={s.starts_at}
              type="button"
              onClick={() => onPick(s.starts_at)}
              className="cursor-pointer rounded-lg py-2 text-center font-medium ring-1 ring-slate-200 hover:bg-indigo-600 hover:text-white dark:ring-slate-700"
            >
              {s.time}
            </button>
          ))}
        </div>
      )}
    </div>
  );
}

function ClientForm({ slug, service, slot, onTaken }: { slug: string; service: Service; slot: string; onTaken: (msg: string) => void }) {
  const { t, i18n } = useTranslation();
  const navigate = useNavigate();
  const qc = useQueryClient();
  const [name, setName] = useState("");
  const [phone, setPhone] = useState("");
  const [note, setNote] = useState("");

  const book = useMutation({
    mutationFn: () =>
      api.book(slug, {
        service_id: service.id,
        starts_at: slot,
        client_name: name,
        client_phone: phone,
        client_note: note,
        locale: i18n.language,
      }),
    onSuccess: (b) => {
      qc.setQueryData(["client-booking", b.cancel_token], b);
      navigate(`/b/${b.cancel_token}`);
    },
    onError: (err) => {
      if (err instanceof ApiError && err.code === "slot_unavailable") {
        qc.invalidateQueries({ queryKey: ["slots", slug] });
        onTaken(err.message);
      }
    },
  });

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    book.mutate();
  }

  return (
    <Card>
      <form onSubmit={onSubmit} className="flex flex-col gap-4">
        <h2 className="font-semibold">{t("your_details")}</h2>
        <Field label={t("your_name")}>
          <Input required maxLength={100} autoComplete="name" value={name} onChange={(e) => setName(e.target.value)} />
        </Field>
        <Field label={t("your_phone")}>
          <Input
            required
            type="tel"
            autoComplete="tel"
            placeholder="+996 555 123 456"
            value={phone}
            onChange={(e) => setPhone(e.target.value)}
          />
        </Field>
        <Field label={t("note")}>
          <Textarea rows={2} maxLength={1000} value={note} onChange={(e) => setNote(e.target.value)} />
        </Field>
        <Button type="submit" disabled={book.isPending}>
          {t("book_submit")}
        </Button>
        <ErrorText error={book.error} />
      </form>
    </Card>
  );
}
