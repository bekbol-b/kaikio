import { useState, type FormEvent } from "react";
import { ABOUT_BLOCKS, MAX_BLOCK, hasBlocks } from "../blocks";
import { hasText } from "../translations";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { api, type Lang, type Master, type MasterInput, type MasterText } from "../api";
import { Button, ErrorText, Field, Input, PhoneInput, Select, TextLangTabs, Textarea, Toggle, fullPhone, localPhone } from "./ui";
import { publicOrigin, shortURL } from "../hosts";

const TRANSLIT: Record<string, string> = {
  а: "a",
  б: "b",
  в: "v",
  г: "g",
  д: "d",
  е: "e",
  ё: "e",
  ж: "zh",
  з: "z",
  и: "i",
  й: "y",
  к: "k",
  л: "l",
  м: "m",
  н: "n",
  ң: "ng",
  о: "o",
  ө: "o",
  п: "p",
  р: "r",
  с: "s",
  т: "t",
  у: "u",
  ү: "u",
  ф: "f",
  х: "h",
  ц: "ts",
  ч: "ch",
  ш: "sh",
  щ: "sch",
  ъ: "",
  ы: "y",
  ь: "",
  э: "e",
  ю: "yu",
  я: "ya",
};

function slugify(s: string): string {
  return [...s.toLowerCase()]
    .map((c) => TRANSLIT[c] ?? c)
    .join("")
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-+|-+$/g, "")
    .slice(0, 40);
}

export default function ProfileForm({ master }: { master: Master | null }) {
  const { t, i18n } = useTranslation();
  const qc = useQueryClient();
  const [form, setForm] = useState<MasterInput>({
    display_name: master?.display_name ?? "",
    slug: master?.slug ?? "",
    phone: localPhone(master?.phone ?? ""),
    address: master?.address ?? "",
    bio: master?.bio ?? "",
    about: master?.about ?? {},
    translations: master?.translations ?? {},
    instagram: master?.instagram ?? "",
    locale: master?.locale ?? (i18n.language as Lang),
    slot_step_min: master?.slot_step_min ?? 15,
    is_published: master?.is_published ?? true,
  });
  const [slugTouched, setSlugTouched] = useState(!!master);
  const [saved, setSaved] = useState(false);

  const save = useMutation({
    mutationFn: () =>
      api.saveMaster({ ...form, slug: form.slug.trim().toLowerCase(), phone: form.phone.trim() ? fullPhone(form.phone) : "" }),
    onSuccess: (m) => {
      qc.setQueryData(["master"], m);
      qc.invalidateQueries({ queryKey: ["public-master"] });
      setSaved(true);
      setTimeout(() => setSaved(false), 2000);
    },
  });

  const set = <K extends keyof MasterInput>(k: K, v: MasterInput[K]) => setForm((f) => ({ ...f, [k]: v }));
  // The bio and "about" in another language (#12). The tabs follow the saved
  // main language, not the select below, until the form is saved.
  const main = master?.locale ?? form.locale;
  const [picked, setLang] = useState<Lang | null>(null);
  const lang = picked ?? main;
  const tr = lang === main ? null : (form.translations?.[lang] ?? {});
  const setTr = (patch: MasterText) => set("translations", { ...form.translations, [lang]: { ...tr, ...patch } });

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    save.mutate();
  }

  return (
    <form onSubmit={onSubmit} className="flex flex-col gap-4">
      <Field label={t("display_name")}>
        <Input
          required
          maxLength={100}
          value={form.display_name}
          onChange={(e) => {
            set("display_name", e.target.value);
            if (!slugTouched) set("slug", slugify(e.target.value));
          }}
        />
      </Field>
      <Field label={t("slug")}>
        <span className="flex h-12 items-center rounded-xl bg-chip transition focus-within:bg-paper focus-within:ring-1 focus-within:ring-ink">
          <span className="pl-3.5 text-base text-muted">{shortURL(publicOrigin())}/</span>
          <input
            required
            pattern="[a-z0-9][a-z0-9\-]{1,38}[a-z0-9]"
            autoCapitalize="off"
            spellCheck={false}
            value={form.slug}
            onChange={(e) => {
              setSlugTouched(true);
              set("slug", e.target.value.toLowerCase());
            }}
            className="h-full min-w-0 flex-1 bg-transparent pr-3.5 text-base text-ink outline-none"
          />
        </span>
      </Field>
      <Field label={t("phone")} hint={t("phone_master_hint")}>
        <PhoneInput value={form.phone} onChange={(v) => set("phone", v)} />
      </Field>
      <Field label="Instagram">
        <Input
          placeholder="@username"
          autoCapitalize="off"
          spellCheck={false}
          maxLength={100}
          value={form.instagram}
          onChange={(e) => set("instagram", e.target.value)}
        />
      </Field>
      <Field label={t("address")}>
        <Input maxLength={200} value={form.address} onChange={(e) => set("address", e.target.value)} />
      </Field>
      {master && (
        <>
          <TextLangTabs main={main} value={lang} onChange={setLang} filled={(l) => hasText(form.translations?.[l])} />
          {tr ? (
            <>
              {form.bio.trim() && (
                <Field label={t("bio")}>
                  <Textarea
                    rows={3}
                    maxLength={1000}
                    placeholder={form.bio}
                    value={tr.bio ?? ""}
                    onChange={(e) => setTr({ bio: e.target.value })}
                  />
                </Field>
              )}
              {ABOUT_BLOCKS.filter((k) => form.about?.[k]?.trim()).map((k) => (
                <Field key={k} label={t(`block.${k}`)}>
                  <Textarea
                    rows={2}
                    maxLength={MAX_BLOCK}
                    placeholder={form.about?.[k]}
                    value={tr.about?.[k] ?? ""}
                    onChange={(e) => setTr({ about: { ...tr.about, [k]: e.target.value } })}
                  />
                </Field>
              ))}
              {!form.bio.trim() && !hasBlocks(form.about) && <p className="text-sm text-muted">{t("tr_nothing")}</p>}
            </>
          ) : (
            <>
              <Field label={t("bio")} hint={t("bio_hint")}>
                <Textarea rows={3} maxLength={1000} value={form.bio} onChange={(e) => set("bio", e.target.value)} />
              </Field>
              {ABOUT_BLOCKS.map((k) => (
                <Field key={k} label={t(`block.${k}`)}>
                  <Textarea
                    rows={2}
                    maxLength={MAX_BLOCK}
                    placeholder={t(`block_ph.${k}`)}
                    value={form.about?.[k] ?? ""}
                    onChange={(e) => set("about", { ...form.about, [k]: e.target.value })}
                  />
                </Field>
              ))}
            </>
          )}
          <div className="grid grid-cols-2 gap-3">
            <Field label={t("locale")}>
              <Select value={form.locale} onChange={(e) => set("locale", e.target.value as Lang)}>
                <option value="ky">Кыргызча</option>
                <option value="ru">Русский</option>
                <option value="en">English</option>
              </Select>
            </Field>
            <Field label={t("slot_step")}>
              <Select value={form.slot_step_min} onChange={(e) => set("slot_step_min", Number(e.target.value))}>
                {[5, 10, 15, 20, 30, 60].map((m) => (
                  <option key={m} value={m}>
                    {m} {t("minutes")}
                  </option>
                ))}
              </Select>
            </Field>
          </div>
        </>
      )}
      {master && (
        <Toggle
          label={t("published")}
          hint={t("published_hint")}
          checked={form.is_published}
          onChange={(v) => set("is_published", v)}
        />
      )}
      <ErrorText error={save.error} />
      <Button type="submit" size="lg" disabled={save.isPending}>
        {saved ? t("saved") : master ? t("save") : t("create_page")}
      </Button>
    </form>
  );
}
