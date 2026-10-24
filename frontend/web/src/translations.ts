import type { Lang, PublicMaster, Service } from "./api";

// Translations of the master's texts (#12): the booking page shows each text
// in the client's language when the master wrote one, the main text otherwise.

const pick = (tr: string | undefined, main: string) => (tr?.trim() ? tr : main);

function merge<K extends string>(main: Partial<Record<K, string>>, tr: Partial<Record<K, string>> | undefined) {
  const out = { ...main };
  for (const [k, v] of Object.entries(tr ?? {}) as [K, string | undefined][]) {
    if (v?.trim() && main[k]?.trim()) out[k] = v;
  }
  return out;
}

export function localizeService(s: Service, lang: Lang, main: Lang): Service {
  const tr = lang === main ? undefined : s.translations?.[lang];
  if (!tr) return s;
  return {
    ...s,
    name: pick(tr.name, s.name),
    description: s.description ? pick(tr.description, s.description) : "",
    details: merge(s.details ?? {}, tr.details),
  };
}

export function localize(m: PublicMaster, lang: string): PublicMaster {
  if (lang === m.locale || !["ky", "ru", "en"].includes(lang)) return m;
  const l = lang as Lang;
  const tr = m.translations?.[l];
  return {
    ...m,
    bio: m.bio ? pick(tr?.bio, m.bio) : "",
    about: merge(m.about ?? {}, tr?.about),
    services: m.services.map((s) => localizeService(s, l, m.locale)),
  };
}

/** Whether a translation has any text, for the dot on its tab. */
export function hasText(t: object | undefined): boolean {
  return Object.values(t ?? {}).some((v) => (typeof v === "string" ? !!v.trim() : hasText(v)));
}
