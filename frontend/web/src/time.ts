import i18n from "./i18n";

// Browsers often ship no Kyrgyz date names, so dates are built from parts
// and our own word lists instead of relying on Intl for "ky".

const KY_MONTHS = [
  "январь",
  "февраль",
  "март",
  "апрель",
  "май",
  "июнь",
  "июль",
  "август",
  "сентябрь",
  "октябрь",
  "ноябрь",
  "декабрь",
];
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
export function fmtDayMonth(v: string | Date, tz: string, lang = i18n.language): string {
  const d = toDate(v);
  if (lang === "ky") {
    const p = parts(d, tz);
    return `${p.day}-${KY_MONTHS[p.month - 1]}`;
  }
  return new Intl.DateTimeFormat(INTL[lang] ?? "ru-RU", { timeZone: tz, day: "numeric", month: "long" }).format(d);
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

/** ISO weekday of a YYYY-MM-DD date, 1 = Monday. */
export const isoWeekday = (date: string) => ((calendar(date).getUTCDay() + 6) % 7) + 1;

/** "HH:MM" from minutes since midnight. */
export const hhmm = (min: number) => `${String(Math.floor(min / 60)).padStart(2, "0")}:${String(min % 60).padStart(2, "0")}`;

/** Whether a YYYY-MM-DD date is a working day of a shift cycle; no cycle means every day is. */
export function cycleWorks(cycle: { on: number; off: number; start: string } | null, date: string): boolean {
  if (!cycle) return true;
  const n = Math.round((calendar(date).getTime() - calendar(cycle.start).getTime()) / 86_400_000);
  const period = cycle.on + cycle.off;
  return (((n % period) + period) % period) < cycle.on;
}

export const dayOfMonth = (date: string) => Number(date.slice(8, 10));

/** Minutes from midnight of an instant in `tz`. */
export function minuteOfDay(v: string | Date, tz: string): number {
  const [h, m] = fmtTime(v, tz).split(":").map(Number);
  return h * 60 + m;
}

/** "45 мин", "1 ч 15 мин" */
export function fmtDuration(min: number): string {
  const h = Math.floor(min / 60);
  const m = min % 60;
  const H = i18n.t("hours_short");
  const M = i18n.t("minutes");
  if (!h) return `${m} ${M}`;
  return m ? `${h} ${H} ${m} ${M}` : `${h} ${H}`;
}

/** "1 500 сом" with a thin no-break space between thousands. */
export function fmtMoney(n: number, short = false): string {
  const digits = String(Math.round(n)).replace(/\B(?=(\d{3})+(?!\d))/g, "\u00a0");
  return `${digits}\u00a0${short ? i18n.t("currency_short") : i18n.t("currency")}`;
}

/** "сегодня", "завтра", or the date for a YYYY-MM-DD day relative to `today`. */
export function fmtRelativeDay(date: string, today: string): string {
  if (date === today) return i18n.t("today_lower");
  if (date === addDays(today, 1)) return i18n.t("tomorrow_lower");
  if (date === addDays(today, -1)) return i18n.t("yesterday_lower");
  return fmtDayMonth(calendar(date), "UTC");
}

/** "+996 555 12 34 56" for display; anything else is shown as stored. */
export function fmtPhone(p: string): string {
  const m = /^\+996(\d{3})(\d{2})(\d{2})(\d{2})$/.exec(p);
  return m ? `+996 ${m[1]} ${m[2]} ${m[3]} ${m[4]}` : p;
}

/** Digits only, for wa.me links. */
export const waNumber = (p: string) => p.replace(/\D/g, "");
