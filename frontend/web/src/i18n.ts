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
  try {
    localStorage.setItem(LANG_KEY, lng);
  } catch {
    // ignore
  }
});
document.documentElement.lang = i18n.language;

export default i18n;
