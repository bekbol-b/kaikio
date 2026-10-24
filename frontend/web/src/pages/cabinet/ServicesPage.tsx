import { useState, type FormEvent } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { api, type Service, type ServiceInput } from "../../api";
import {
  Badge,
  Button,
  ErrorText,
  Field,
  Input,
  PageTitle,
  Sheet,
  Spinner,
  Textarea,
  Toggle,
  cx,
  EmptyState,
} from "../../components/ui";
import { fmtDuration, fmtMoney } from "../../time";

const empty: ServiceInput = { name: "", description: "", price: 0, duration_min: 60, is_active: true, sort_order: 0 };

export default function ServicesPage() {
  const { t } = useTranslation();
  const services = useQuery({ queryKey: ["services"], queryFn: api.services });
  // null: closed, "new": adding, a service: editing it.
  const [editing, setEditing] = useState<Service | "new" | null>(null);
  const list = services.data ?? [];

  return (
    <>
      <PageTitle over={t("services_count", { count: list.length })}>{t("tab_services")}</PageTitle>
      <div className="flex flex-col gap-2 px-5 pt-5">
        {services.isPending && <Spinner />}
        <ErrorText error={services.error} />
        {services.isSuccess && list.length === 0 && <EmptyState>{t("no_services")}</EmptyState>}
        {list.map((s) => (
          <button
            key={s.id}
            type="button"
            onClick={() => setEditing(s)}
            className={cx(
              "flex min-h-[68px] cursor-pointer items-center gap-3 rounded-[14px] bg-surface py-2 pr-3.5 pl-2 text-left hover:bg-chip",
              !s.is_active && "opacity-60",
            )}
          >
            <span
              aria-hidden="true"
              className="flex h-[52px] w-[52px] shrink-0 items-center justify-center rounded-[10px] bg-accent text-xl font-light"
            >
              {s.name.trim()[0]?.toUpperCase()}
            </span>
            <span className="flex min-w-0 flex-1 flex-col gap-0.5">
              <span className="flex items-center gap-2 text-base">
                <span className="truncate">{s.name}</span>
                {!s.is_active && <Badge>{t("hidden")}</Badge>}
              </span>
              <span className="text-[13px] text-muted">{fmtDuration(s.duration_min)}</span>
            </span>
            <span className="text-[15px] font-medium whitespace-nowrap">{fmtMoney(s.price)}</span>
          </button>
        ))}
        <Button size="lg" variant={list.length ? "secondary" : "primary"} className="mt-2" onClick={() => setEditing("new")}>
          {t("add_service")}
        </Button>
      </div>
      {editing && (
        <ServiceSheet service={editing === "new" ? null : editing} nextOrder={list.length} onClose={() => setEditing(null)} />
      )}
    </>
  );
}

function ServiceSheet({ service, nextOrder, onClose }: { service: Service | null; nextOrder: number; onClose: () => void }) {
  const { t } = useTranslation();
  const qc = useQueryClient();
  const [form, setForm] = useState<ServiceInput>(service ? { ...service } : { ...empty, sort_order: nextOrder });
  const set = <K extends keyof ServiceInput>(k: K, v: ServiceInput[K]) => setForm((f) => ({ ...f, [k]: v }));
  const done = () => {
    qc.invalidateQueries({ queryKey: ["services"] });
    qc.invalidateQueries({ queryKey: ["public-master"] });
    onClose();
  };

  const save = useMutation({
    mutationFn: () => (service ? api.updateService(service.id, form) : api.createService(form)),
    onSuccess: done,
  });
  const remove = useMutation({ mutationFn: () => api.deleteService(service!.id), onSuccess: done });

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    save.mutate();
  }

  return (
    <Sheet open onClose={onClose} title={service ? service.name : t("new_service")}>
      <form onSubmit={onSubmit} className="flex flex-col gap-4 pb-4">
        <Field label={t("service_name")}>
          <Input required maxLength={100} value={form.name} onChange={(e) => set("name", e.target.value)} />
        </Field>
        <div className="grid grid-cols-2 gap-3">
          <Field label={t("price")}>
            <Input
              type="number"
              inputMode="numeric"
              min={0}
              step={1}
              required
              value={form.price}
              onChange={(e) => set("price", Number(e.target.value))}
            />
          </Field>
          <Field label={t("duration")}>
            <Input
              type="number"
              inputMode="numeric"
              min={5}
              max={720}
              step={5}
              required
              value={form.duration_min}
              onChange={(e) => set("duration_min", Number(e.target.value))}
            />
          </Field>
        </div>
        <Field label={t("description")} hint={t("description_hint")}>
          <Textarea rows={3} maxLength={500} value={form.description} onChange={(e) => set("description", e.target.value)} />
        </Field>
        <Toggle label={t("active")} hint={t("active_hint")} checked={form.is_active} onChange={(v) => set("is_active", v)} />
        <ErrorText error={save.error ?? remove.error} />
        <Button type="submit" size="lg" disabled={save.isPending}>
          {service ? t("save") : t("add_service")}
        </Button>
        {service && (
          <Button
            variant="ghost"
            className="self-center text-danger"
            disabled={remove.isPending}
            onClick={() => confirm(t("confirm_delete_service")) && remove.mutate()}
          >
            {t("delete_service")}
          </Button>
        )}
      </form>
    </Sheet>
  );
}
