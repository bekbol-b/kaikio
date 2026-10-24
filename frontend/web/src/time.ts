import i18n from "./i18n";

// Browsers often ship no Kyrgyz date names, so dates are built from parts
// and our own word lists instead of relying on Intl for "ky".

const KY_MONTHS = ["январь", "февраль", "март", "апрель", "май", "июнь", "июль", "август", "сентябрь", "октябрь", "ноябрь", "декабрь"];
const KY_WEEKDAYS = ["дүйшөмбү", "шейшемби", "шаршемби", "бейшемби", "жума", "ишемби", "жекшемби"];
const KY_WEEKDAYS_SHORT = ["Дш", "Шш", "Шр", "Бш", "Жм", "Иш", "Жк"];
const INTL: Record<string, string> = { ru: "ru-RU", en: "en-GB" };

interface Parts {
  year: number;
  month: number; // 1-12
  day: number;
  weekday: number; // ISO, 1 = Monday
  time: string; // HH:MM
}

function parts(d: Date, tz: string): Parts {
  const p = Object.fromEntries(
    new Intl.DateTimeFormat("en-GB", {
      timeZone: tz,
      year: "numeric",
      month: "numeric",
      day: "numeric",
      weekday: "short",
      hour: "2-digit",
      minute: "2-digit",
      hourCycle: "h23",
    })
      .formatToParts(d)
      .map((x) => [x.type, x.value]),
  );
  const wd = ["Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"].indexOf(p.weekday) + 1;
  return { year: +p.year, month: +p.month, day: +p.day, weekday: wd, time: `${p.hour}:${p.minute}` };
}

const toDate = (v: string | Date) => (typeof v === "string" ? new Date(v) : v);
// A YYYY-MM-DD date read at noon UTC so no timezone moves it to another day.
const calendar = (date: string) => new Date(date + "T12:00:00Z");

/** Calendar date of `d` in `tz` as YYYY-MM-DD. */
export function ymd(d: Date, tz: string): string {
  const p = parts(d, tz);
  return `${p.year}-${String(p.month).padStart(2, "0")}-${String(p.day).padStart(2, "0")}`;
}

/** Adds whole days to a YYYY-MM-DD date. */
export function addDays(date: string, days: number): string {
  const d = calendar(date);
  d.setUTCDate(d.getUTCDate() + days);
  return d.toISOString().slice(0, 10);
}

export const fmtTime = (v: string | Date, tz: string) => parts(toDate(v), tz).time;

/** "26 октября" / "26-октябрь" / "26 October" */
export function fmtDayMonth(v: string | Date, tz: string): string {
  const d = toDate(v);
  if (i18n.language === "ky") {
    const p = parts(d, tz);
    return `${p.day}-${KY_MONTHS[p.month - 1]}`;
  }
  return new Intl.DateTimeFormat(INTL[i18n.language] ?? "ru-RU", { timeZone: tz, day: "numeric", month: "long" }).format(d);
}

/** "понедельник, 26 октября" / "26-октябрь, дүйшөмбү" / "Monday 26 October" */
export function fmtWeekdayDate(v: string | Date, tz: string): string {
  const d = toDate(v);
  if (i18n.language === "ky") {
    const p = parts(d, tz);
    return `${p.day}-${KY_MONTHS[p.month - 1]}, ${KY_WEEKDAYS[p.weekday - 1]}`;
  }
  return new Intl.DateTimeFormat(INTL[i18n.language] ?? "ru-RU", {
    timeZone: tz,
    weekday: "long",
    day: "numeric",
    month: "long",
  }).format(d);
}

/** Short weekday of a YYYY-MM-DD date: "Пн" / "Дш" / "Mon". */
export function fmtWeekdayShort(date: string): string {
  const d = calendar(date);
  if (i18n.language === "ky") return KY_WEEKDAYS_SHORT[parts(d, "UTC").weekday - 1];
  return new Intl.DateTimeFormat(INTL[i18n.language] ?? "ru-RU", { timeZone: "UTC", weekday: "short" }).format(d);
}

export const dayOfMonth = (date: string) => Number(date.slice(8, 10));

export function publicURL(slug: string): string {
  const { hostname, protocol } = window.location;
  const base = hostname.endsWith("kaikio.com") ? "https://kaikio.com" : `${protocol}//${hostname}:3000`;
  return `${base}/${slug}`;
}
