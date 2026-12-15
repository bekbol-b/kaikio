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
  TextLangTabs,
  Toggle,
  cx,
  EmptyState,
  useDesktop,
} from "../../components/ui";
import { fmtDuration, fmtMoney } from "../../time";
import { MAX_BLOCK, SERVICE_BLOCKS, hasBlocks, type Blocks, type ServiceBlock } from "../../blocks";
import type { Lang, ServiceText } from "../../api";
import { hasText } from "../../translations";
import { SERVICE_TEMPLATES, TEMPLATE_KINDS, type TemplateKind } from "./serviceTemplates";

const empty: ServiceInput = {
  name: "",
  description: "",
  details: {},
  translations: {},
  price: 0,
  duration_min: 60,
  is_active: true,
  sort_order: 0,
};

export default function ServicesPage() {
  const { t } = useTranslation();
  const services = useQuery({ queryKey: ["services"], queryFn: api.services });
  // null: closed, "new": adding, a service: editing it.
  const [editing, setEditing] = useState<Service | "new" | null>(null);
  const list = services.data ?? [];
  // On a computer the editor stands beside the list and always shows something:
  // the picked service, else the first one, else a new one.
  const desktop = useDesktop();
  const current = editing === "new" ? editing : (list.find((s) => s.id === editing?.id) ?? editing);
  const shown = desktop ? (current ?? list[0] ?? (services.isSuccess ? "new" : null)) : null;

  return (
    <>
      <PageTitle over={t("services_count", { count: list.length })}>{t("tab_services")}</PageTitle>
      <div className="lg:grid lg:grid-cols-[minmax(0,400px)_minmax(0,1fr)] lg:items-start lg:gap-10 lg:pr-5">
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
                shown !== "new" && shown?.id === s.id && "bg-chip ring-1 ring-ink",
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
          <Button
            size="lg"
            variant={list.length ? "secondary" : "primary"}
            className={cx("mt-2", shown === "new" && "ring-1 ring-ink")}
            onClick={() => setEditing("new")}
          >
            {t("add_service")}
          </Button>
        </div>
        {shown && (
          <section aria-label={shown === "new" ? t("new_service") : shown.name} className="pt-5">
            <h2 className="pb-4 text-[22px] font-light tracking-tight">{shown === "new" ? t("new_service") : shown.name}</h2>
            <ServiceEditor
              key={shown === "new" ? "new" : shown.id}
              service={shown === "new" ? null : shown}
              nextOrder={list.length}
              onDone={setEditing}
            />
          </section>
        )}
      </div>
      {editing && !desktop && (
        <Sheet open onClose={() => setEditing(null)} title={editing === "new" ? t("new_service") : editing.name}>
          <ServiceEditor service={editing === "new" ? null : editing} nextOrder={list.length} onDone={() => setEditing(null)} />
        </Sheet>
      )}
    </>
  );
}

/** The service form; onDone gets the saved service, or null after a delete. */
function ServiceEditor({
  service,
  nextOrder,
  onDone,
}: {
  service: Service | null;
  nextOrder: number;
  onDone: (saved: Service | null) => void;
}) {
  const { t } = useTranslation();
  const qc = useQueryClient();
  const main = useQuery({ queryKey: ["master"], queryFn: api.master }).data?.locale ?? "ru";
  const [form, setForm] = useState<ServiceInput>(service ? { ...service } : { ...empty, sort_order: nextOrder });
  const set = <K extends keyof ServiceInput>(k: K, v: ServiceInput[K]) => setForm((f) => ({ ...f, [k]: v }));
  // The texts in another language (#12): only name, description and blocks.
  const [picked, setLang] = useState<Lang | null>(null);
  const lang = picked ?? main;
  const tr = lang === main ? null : (form.translations?.[lang] ?? {});
  const setTr = (patch: ServiceText) => set("translations", { ...form.translations, [lang]: { ...tr, ...patch } });
  const done = (saved: Service | null) => {
    qc.invalidateQueries({ queryKey: ["services"] });
    qc.invalidateQueries({ queryKey: ["public-master"] });
    onDone(saved);
  };

  const save = useMutation({
    mutationFn: () => (service ? api.updateService(service.id, form) : api.createService(form)),
    onSuccess: done,
  });
  const remove = useMutation({ mutationFn: () => api.deleteService(service!.id), onSuccess: () => done(null) });

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    save.mutate();
  }

  return (
    <form onSubmit={onSubmit} className="flex flex-col gap-4 pb-4">
      <TextLangTabs main={main} value={lang} onChange={setLang} filled={(l) => hasText(form.translations?.[l])} />
      {tr ? (
        <>
          <Field label={t("service_name")}>
            <Input
              maxLength={100}
              placeholder={form.name}
              value={tr.name ?? ""}
              onChange={(e) => setTr({ name: e.target.value })}
            />
          </Field>
          {form.description.trim() && (
            <Field label={t("description")}>
              <Textarea
                rows={2}
                maxLength={500}
                placeholder={form.description}
                value={tr.description ?? ""}
                onChange={(e) => setTr({ description: e.target.value })}
              />
            </Field>
          )}
          <DetailsEditor main={form.details ?? {}} value={tr.details ?? {}} onChange={(d) => setTr({ details: d })} />
        </>
      ) : (
        <>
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
            <Textarea rows={2} maxLength={500} value={form.description} onChange={(e) => set("description", e.target.value)} />
          </Field>
          <DetailsEditor value={form.details ?? {}} onChange={(d) => set("details", d)} />
          <Toggle label={t("active")} hint={t("active_hint")} checked={form.is_active} onChange={(v) => set("is_active", v)} />
        </>
      )}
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
  );
}

/** "What's included", "How long it lasts"…: optional blocks, each its own section on the service page. */
function DetailsEditor({
  value,
  onChange,
  main,
}: {
  value: Blocks<ServiceBlock>;
  onChange: (v: Blocks<ServiceBlock>) => void;
  /** Set when translating: only the blocks written in the main language, no templates. */
  main?: Blocks<ServiceBlock>;
}) {
  const { t, i18n } = useTranslation();
  const [open, setOpen] = useState(() => hasBlocks(value));

  if (main) {
    return SERVICE_BLOCKS.filter((k) => main[k]?.trim()).map((k) => (
      <Field key={k} label={t(`block.${k}`)}>
        <Textarea
          rows={2}
          maxLength={MAX_BLOCK}
          placeholder={main[k]}
          value={value[k] ?? ""}
          onChange={(e) => onChange({ ...value, [k]: e.target.value })}
        />
      </Field>
    ));
  }

  const applyTemplate = (kind: TemplateKind) => {
    if (hasBlocks(value) && !confirm(t("details_replace_confirm"))) return;
    onChange({ ...(SERVICE_TEMPLATES[i18n.language as Lang] ?? SERVICE_TEMPLATES.ru)[kind] });
  };

  if (!open) {
    return (
      <Button variant="secondary" onClick={() => setOpen(true)}>
        {t("details_add")}
      </Button>
    );
  }
  return (
    <section className="flex flex-col gap-4 border-t border-line pt-5">
      <div className="flex flex-col gap-2">
        <h3 className="text-[17px]">{t("details_title")}</h3>
        <span className="text-[13px] text-muted">{t("details_template")}</span>
        <div className="flex flex-wrap gap-1.5">
          {TEMPLATE_KINDS.map((k) => (
            <button
              key={k}
              type="button"
              onClick={() => applyTemplate(k)}
              className="h-9 cursor-pointer rounded-full bg-surface px-3.5 text-sm hover:bg-chip"
            >
              {t(`svc_tpl.${k}`)}
            </button>
          ))}
        </div>
      </div>
      {SERVICE_BLOCKS.map((k) => (
        <Field key={k} label={t(`block.${k}`)}>
          <Textarea
            rows={2}
            maxLength={MAX_BLOCK}
            value={value[k] ?? ""}
            onChange={(e) => onChange({ ...value, [k]: e.target.value })}
          />
        </Field>
      ))}
    </section>
  );
}
