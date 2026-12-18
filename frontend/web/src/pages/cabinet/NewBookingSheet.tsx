import { useState, type FormEvent } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { api, type Master } from "../../api";
import { Button, Chip, ErrorText, Field, Input, PhoneInput, Sheet, Textarea, fullPhone, localPhone } from "../../components/ui";
import { fmtDuration, fmtMoney, fmtPhone, ymd } from "../../time";

export interface NewBookingPrefill {
  date?: string; // YYYY-MM-DD
  time?: string; // HH:MM
  serviceId?: number | null;
  name?: string;
  phone?: string;
}

// A booking the master takes by phone or in person. Any time is allowed
// (even outside working hours); only overlapping another booking is not.
export default function NewBookingSheet({
  master,
  prefill,
  onClose,
}: {
  master: Master;
  prefill: NewBookingPrefill;
  onClose: () => void;
}) {
  const { t } = useTranslation();
  const qc = useQueryClient();
  const services = useQuery({ queryKey: ["services"], queryFn: api.services });
  const clients = useQuery({ queryKey: ["clients"], queryFn: api.clients });

  const [serviceId, setServiceId] = useState<number | null>(prefill.serviceId ?? null);
  const [date, setDate] = useState(prefill.date ?? ymd(new Date(), master.timezone));
  const [time, setTime] = useState(prefill.time ?? "");
  const [name, setName] = useState(prefill.name ?? "");
  const [phone, setPhone] = useState(prefill.phone ? localPhone(prefill.phone) : "");
  const [note, setNote] = useState("");

  const list = services.data ?? [];
  const service = list.find((s) => s.id === serviceId) ?? list.find((s) => s.is_active) ?? list[0];

  // Free times are a hint only; the master may type any time.
  const slots = useQuery({
    queryKey: ["slots", master.slug, service?.id, date, 1],
    queryFn: () => api.slots(master.slug, service!.id, date, 1),
    enabled: !!service && master.is_published && service.is_active,
    retry: false,
  });
  const free = slots.data?.days[0]?.slots ?? [];

  const q = name.trim().toLowerCase();
  const digits = phone.replace(/\D/g, "");
  const matches =
    q.length >= 2 || digits.length >= 3
      ? (clients.data ?? [])
          .filter((c) => (q.length >= 2 && c.name.toLowerCase().includes(q)) || (digits.length >= 3 && c.phone.includes(digits)))
          .filter((c) => !(c.name === name && c.phone === fullPhone(phone)))
          .slice(0, 3)
      : [];

  const save = useMutation({
    mutationFn: () =>
      api.createBooking({
        service_id: service!.id,
        starts_at: `${date}T${time}`,
        client_name: name,
        client_phone: fullPhone(phone),
        client_note: note,
      }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["bookings"] });
      qc.invalidateQueries({ queryKey: ["clients"] });
      qc.invalidateQueries({ queryKey: ["client"] });
      qc.invalidateQueries({ queryKey: ["slots"] });
      onClose();
    },
  });

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    save.mutate();
  }

  return (
    <Sheet open onClose={onClose} title={t("new_booking_title")}>
      {services.isSuccess && list.length === 0 ? (
        <p className="pb-6 text-[15px] text-muted">{t("no_services")}</p>
      ) : (
        <form onSubmit={onSubmit} className="flex flex-col gap-5 pb-4">
          <div className="flex flex-col gap-2">
            <span className="text-[13px] text-muted">{t("service")}</span>
            <div className="flex flex-wrap gap-1.5">
              {list.map((s) => (
                <Chip key={s.id} active={s.id === service?.id} onClick={() => setServiceId(s.id)}>
                  {s.name}
                </Chip>
              ))}
            </div>
            {service && (
              <span className="text-[13px] text-muted">
                {fmtDuration(service.duration_min)} · {fmtMoney(service.price)}
              </span>
            )}
          </div>

          <div className="grid grid-cols-2 gap-3">
            <Field label={t("date")}>
              <Input type="date" required value={date} onChange={(e) => setDate(e.target.value)} />
            </Field>
            <Field label={t("time")}>
              <Input type="time" step={300} required value={time} onChange={(e) => setTime(e.target.value)} />
            </Field>
          </div>
          {free.length > 0 && (
            <div className="-mt-2 flex flex-col gap-2">
              <span className="text-[13px] text-muted">{t("free_times")}</span>
              <div className="scroll-x no-scrollbar -mx-5 flex gap-1.5 overflow-x-auto px-5">
                {free.map((s) => (
                  <Chip key={s.starts_at} active={s.time === time} onClick={() => setTime(s.time)}>
                    {s.time}
                  </Chip>
                ))}
              </div>
            </div>
          )}

          <div className="flex flex-col gap-3">
            <Field label={t("client_name")}>
              <Input required maxLength={100} value={name} onChange={(e) => setName(e.target.value)} />
            </Field>
            <Field label={t("phone")}>
              <PhoneInput required value={phone} onChange={setPhone} />
            </Field>
            {matches.length > 0 && (
              <div className="flex flex-col gap-1">
                {matches.map((c) => (
                  <button
                    key={c.phone}
                    type="button"
                    onClick={() => (setName(c.name), setPhone(localPhone(c.phone)))}
                    className="flex cursor-pointer items-center justify-between rounded-xl bg-surface px-3.5 py-2.5 text-left text-sm hover:bg-chip"
                  >
                    <span>{c.name}</span>
                    <span className="text-muted">{fmtPhone(c.phone)}</span>
                  </button>
                ))}
              </div>
            )}
            <Field label={t("note_optional")}>
              <Textarea rows={2} maxLength={1000} value={note} onChange={(e) => setNote(e.target.value)} />
            </Field>
          </div>

          <ErrorText error={save.error} />
          <Button type="submit" size="lg" disabled={save.isPending || !service || !time}>
            {t("save_booking")}
          </Button>
        </form>
      )}
    </Sheet>
  );
}
