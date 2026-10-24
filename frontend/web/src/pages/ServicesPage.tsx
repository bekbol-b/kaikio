import { useState, type FormEvent } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { api, type Service, type ServiceInput } from "../api";
import { Badge, Button, Card, Checkbox, ErrorText, Field, Input, Spinner, Textarea } from "../components/ui";

const empty: ServiceInput = { name: "", description: "", price: 0, duration_min: 60, is_active: true, sort_order: 0 };

export default function ServicesPage() {
  const { t } = useTranslation();
  const qc = useQueryClient();
  const services = useQuery({ queryKey: ["services"], queryFn: api.services });
  const [editing, setEditing] = useState<Service | null>(null);

  const remove = useMutation({
    mutationFn: api.deleteService,
    onSuccess: () => qc.invalidateQueries({ queryKey: ["services"] }),
  });

  return (
    <div className="flex flex-col gap-3">
      {services.isPending && <Spinner />}
      <ErrorText error={services.error ?? remove.error} />
      {services.data?.length === 0 && <p className="py-4 text-center text-slate-500">{t("no_services")}</p>}
      {services.data?.map((s) => (
        <Card key={s.id} className={`flex items-start justify-between gap-3 ${s.is_active ? "" : "opacity-60"}`}>
          <div>
            <div className="flex items-center gap-2">
              <strong>{s.name}</strong>
              {!s.is_active && <Badge>{t("hidden")}</Badge>}
            </div>
            <div className="text-sm text-slate-500">
              {s.price} {t("currency")} · {s.duration_min} {t("minutes")}
            </div>
            {s.description && <div className="text-sm text-slate-500">{s.description}</div>}
          </div>
          <div className="flex shrink-0 gap-2">
            <Button size="sm" variant="secondary" onClick={() => setEditing(s)}>
              {t("edit")}
            </Button>
            <Button size="sm" variant="danger" onClick={() => confirm(t("confirm_delete_service")) && remove.mutate(s.id)}>
              {t("delete")}
            </Button>
          </div>
        </Card>
      ))}
      <ServiceForm
        key={editing?.id ?? "new"}
        service={editing}
        nextOrder={services.data?.length ?? 0}
        onDone={() => setEditing(null)}
      />
    </div>
  );
}

function ServiceForm({ service, nextOrder, onDone }: { service: Service | null; nextOrder: number; onDone: () => void }) {
  const { t } = useTranslation();
  const qc = useQueryClient();
  const [form, setForm] = useState<ServiceInput>(service ? { ...service } : { ...empty, sort_order: nextOrder });
  const set = <K extends keyof ServiceInput>(k: K, v: ServiceInput[K]) => setForm((f) => ({ ...f, [k]: v }));

  const save = useMutation({
    mutationFn: () => (service ? api.updateService(service.id, form) : api.createService({ ...form, sort_order: nextOrder })),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["services"] });
      setForm({ ...empty, sort_order: nextOrder + 1 });
      onDone();
    },
  });

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    save.mutate();
  }

  return (
    <Card>
      <form onSubmit={onSubmit} className="flex flex-col gap-4">
        <Field label={t("service_name")}>
          <Input required maxLength={100} value={form.name} onChange={(e) => set("name", e.target.value)} />
        </Field>
        <div className="grid grid-cols-2 gap-3">
          <Field label={t("price")}>
            <Input type="number" min={0} step={1} required value={form.price} onChange={(e) => set("price", Number(e.target.value))} />
          </Field>
          <Field label={t("duration")}>
            <Input
              type="number"
              min={5}
              max={720}
              step={5}
              required
              value={form.duration_min}
              onChange={(e) => set("duration_min", Number(e.target.value))}
            />
          </Field>
        </div>
        <Field label={t("description")}>
          <Textarea rows={2} maxLength={500} value={form.description} onChange={(e) => set("description", e.target.value)} />
        </Field>
        <Checkbox label={t("active")} checked={form.is_active} onChange={(e) => set("is_active", e.target.checked)} />
        <div className="flex gap-2">
          <Button type="submit" disabled={save.isPending}>
            {service ? t("save") : t("add_service")}
          </Button>
          {service && (
            <Button variant="secondary" onClick={onDone}>
              {t("cancel")}
            </Button>
          )}
        </div>
        <ErrorText error={save.error} />
      </form>
    </Card>
  );
}
