import i18n from "i18next";
import { initReactI18next } from "react-i18next";
import ky from "./locales/ky";
import ru from "./locales/ru";
import en from "./locales/en";

export const LANGS = ["ky", "ru", "en"] as const;
const LANG_KEY = "kaikio_lang";

function detect(): string {
  try {
    const saved = localStorage.getItem(LANG_KEY);
    if (saved && (LANGS as readonly string[]).includes(saved)) return saved;
  } catch {
    // ignore
  }
  const nav = (navigator.language || "").slice(0, 2).toLowerCase();
  return (LANGS as readonly string[]).includes(nav) ? nav : "ru";
}

i18n.use(initReactI18next).init({
  resources: { ky: { translation: ky }, ru: { translation: ru }, en: { translation: en } },
  lng: detect(),
  fallbackLng: "ru",
  interpolation: { escapeValue: false },
  returnObjects: true,
});

i18n.on("languageChanged", (lng) => {
  document.documentElement.lang = lng;
});
document.documentElement.lang = i18n.language;

/** The language the person picked themselves; it wins over the master's language on a booking page. */
export function chosenLang(): string | null {
  try {
    return localStorage.getItem(LANG_KEY);
  } catch {
    return null;
  }
}

/** Switches the language and remembers it as the person's own choice. */
export function chooseLang(lng: string) {
  i18n.changeLanguage(lng);
  try {
    localStorage.setItem(LANG_KEY, lng);
  } catch {
    // ignore
  }
}

export default i18n;
