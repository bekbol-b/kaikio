import {
  useEffect,
  useRef,
  useState,
  useSyncExternalStore,
  type RefObject,
  type ButtonHTMLAttributes,
  type InputHTMLAttributes,
  type ReactNode,
  type SelectHTMLAttributes,
  type TextareaHTMLAttributes,
} from "react";
import { Link } from "react-router";
import { useTranslation } from "react-i18next";
import { LANGS, chooseLang } from "../i18n";
import type { Lang } from "../api";
import { effectiveTheme, setTheme, toggleTheme } from "../theme";
import { Bird } from "./Logo";

export const cx = (...c: (string | false | null | undefined)[]) => c.filter(Boolean).join(" ");

type Variant = "primary" | "dark" | "secondary" | "ghost" | "danger";
type Size = "sm" | "md" | "lg";

const variants: Record<Variant, string> = {
  primary: "bg-accent text-ink font-medium hover:brightness-[0.97] disabled:bg-chip disabled:text-faint disabled:opacity-100",
  dark: "bg-ink text-paper hover:opacity-90",
  secondary: "bg-chip text-ink hover:bg-line",
  ghost: "text-ink underline underline-offset-4 decoration-line hover:decoration-ink",
  danger: "bg-chip text-danger hover:bg-line",
};

const sizes: Record<Size, string> = {
  sm: "h-9 px-3.5 text-sm rounded-[10px]",
  md: "h-12 px-5 text-[15px] rounded-[14px]",
  lg: "h-14 px-5 text-base rounded-[14px] w-full",
};

export function buttonCls(variant: Variant = "primary", size: Size = "md", className?: string) {
  return cx(
    "inline-flex items-center justify-center gap-2 whitespace-nowrap transition cursor-pointer select-none",
    "disabled:opacity-40 disabled:cursor-default",
    variant !== "ghost" && sizes[size],
    variant === "ghost" && (size === "sm" ? "text-sm" : "text-[15px]"),
    variants[variant],
    className,
  );
}

export function Button({
  variant = "primary",
  size = "md",
  className,
  ...props
}: ButtonHTMLAttributes<HTMLButtonElement> & { variant?: Variant; size?: Size }) {
  return <button type="button" {...props} className={buttonCls(variant, size, className)} />;
}

export function Card({ children, className }: { children: ReactNode; className?: string }) {
  return <div className={cx("rounded-2xl bg-surface p-4", className)}>{children}</div>;
}

const inputCls =
  "w-full rounded-xl bg-chip px-3.5 text-base text-ink outline-none placeholder:text-faint transition focus:bg-paper focus:ring-1 focus:ring-ink";

export function Field({ label, hint, children }: { label: string; hint?: string; children: ReactNode }) {
  return (
    <label className="flex flex-col gap-1.5 text-[13px] text-muted">
      <span>{label}</span>
      {children}
      {hint && <span className="text-xs text-faint">{hint}</span>}
    </label>
  );
}

export function Input(props: InputHTMLAttributes<HTMLInputElement>) {
  return <input {...props} className={cx(inputCls, "h-12", props.className)} />;
}

export function Textarea(props: TextareaHTMLAttributes<HTMLTextAreaElement>) {
  return <textarea {...props} className={cx(inputCls, "py-3 leading-relaxed", props.className)} />;
}

export function Select(props: SelectHTMLAttributes<HTMLSelectElement>) {
  return <select {...props} className={cx(inputCls, "h-12 appearance-none", props.className)} />;
}

/** Kyrgyz numbers: the +996 prefix is fixed and the client types the other nine digits. */
export function PhoneInput({
  value,
  onChange,
  ...props
}: Omit<InputHTMLAttributes<HTMLInputElement>, "value" | "onChange"> & {
  value: string;
  onChange: (v: string) => void;
}) {
  return (
    <span className="flex h-12 items-center rounded-xl bg-chip transition focus-within:bg-paper focus-within:ring-1 focus-within:ring-ink">
      <span className="pl-3.5 pr-2 text-base text-muted">+996</span>
      <input
        type="tel"
        inputMode="tel"
        autoComplete="tel-national"
        placeholder="555 12 34 56"
        {...props}
        value={value}
        onChange={(e) => onChange(e.target.value)}
        className="h-full min-w-0 flex-1 bg-transparent pr-3.5 text-base text-ink outline-none placeholder:text-faint"
      />
    </span>
  );
}

/**
 * What PhoneInput holds, as the API expects it. Only the nine local digits get +996;
 * anything else goes as typed and the backend's normalizePhone decides.
 */
export function fullPhone(v: string): string {
  const s = v.trim();
  const digits = s.replace(/\D/g, "");
  if (!s.startsWith("+") && digits.length === 9 && digits[0] !== "0") return "+996" + digits;
  return s;
}

/** True when this tab has an earlier page of ours to go back to (react-router keeps idx in history.state). */
export const canGoBack = () => (window.history.state?.idx ?? 0) > 0;

/** The nine local digits of a +996 number, for prefilling PhoneInput. */
export const localPhone = (p: string) => (p.startsWith("+996") ? p.slice(4) : p);

export function Toggle({
  label,
  hint,
  checked,
  onChange,
}: {
  label: string;
  hint?: string;
  checked: boolean;
  onChange: (v: boolean) => void;
}) {
  return (
    <label className="flex cursor-pointer items-center justify-between gap-4">
      <span className="flex flex-col gap-0.5">
        <span className="text-[15px]">{label}</span>
        {hint && <span className="text-[13px] text-muted">{hint}</span>}
      </span>
      <input type="checkbox" className="peer sr-only" checked={checked} onChange={(e) => onChange(e.target.checked)} />
      <span
        aria-hidden="true"
        className={cx(
          "relative h-7 w-12 shrink-0 rounded-full transition peer-focus-visible:ring-2 peer-focus-visible:ring-ink",
          checked ? "bg-ink" : "bg-line",
        )}
      >
        <span className={cx("absolute top-1 h-5 w-5 rounded-full bg-paper transition-all", checked ? "left-6" : "left-1")} />
      </span>
    </label>
  );
}

export function Chip({ active, children, className, ...props }: ButtonHTMLAttributes<HTMLButtonElement> & { active?: boolean }) {
  return (
    <button
      type="button"
      {...props}
      className={cx(
        "h-9 shrink-0 cursor-pointer whitespace-nowrap rounded-full px-3.5 text-sm transition",
        active ? "bg-ink text-paper" : "bg-chip text-ink hover:bg-line",
        className,
      )}
    >
      {children}
    </button>
  );
}

export function ErrorText({ error }: { error: unknown }) {
  if (!error) return null;
  const msg = error instanceof Error ? error.message : String(error);
  return <p className="text-sm text-danger">{msg}</p>;
}

export function Badge({ children, tone = "plain" }: { children: ReactNode; tone?: "plain" | "accent" | "ok" | "danger" }) {
  return (
    <span
      className={cx(
        "inline-flex h-6 items-center rounded-md px-2 text-xs whitespace-nowrap",
        tone === "plain" && "bg-chip text-muted",
        tone === "accent" && "bg-accent-soft text-ink",
        tone === "ok" && "bg-chip text-ok",
        tone === "danger" && "bg-chip text-danger",
      )}
    >
      {children}
    </span>
  );
}

/** KY / RU / EN as a small segmented control, always visible so a visitor finds their language. */
export function LangSwitch({ className }: { className?: string }) {
  const { i18n } = useTranslation();
  return (
    <span role="group" aria-label="Язык / Тил / Language" className={cx("flex gap-0.5 rounded-full bg-chip p-[3px]", className)}>
      {LANGS.map((l) => (
        <button
          key={l}
          type="button"
          onClick={() => chooseLang(l)}
          aria-pressed={i18n.language === l}
          className={cx(
            "h-8 min-w-9 cursor-pointer rounded-full px-2 text-[13px] uppercase transition",
            i18n.language === l ? "bg-paper text-ink" : "text-muted hover:text-ink",
          )}
        >
          {l}
        </button>
      ))}
    </span>
  );
}

/**
 * Which language of the master's texts the form edits (#12): the main one
 * first, then the translations, a dot on those that have text.
 */
export function TextLangTabs({
  main,
  value,
  onChange,
  filled,
}: {
  main: Lang;
  value: Lang;
  onChange: (l: Lang) => void;
  filled: (l: Lang) => boolean;
}) {
  const { t } = useTranslation();
  return (
    <div className="flex flex-col gap-2">
      <span role="group" aria-label={t("tr_langs")} className="flex gap-0.5 self-start rounded-full bg-chip p-[3px]">
        {[main, ...LANGS.filter((l) => l !== main)].map((l) => (
          <button
            key={l}
            type="button"
            onClick={() => onChange(l)}
            aria-pressed={value === l}
            className={cx(
              "flex h-8 cursor-pointer items-center gap-1.5 rounded-full px-3 text-[13px] transition",
              value === l ? "bg-paper text-ink" : "text-muted hover:text-ink",
            )}
          >
            <span className="uppercase">{l}</span>
            {l === main && <span>· {t("tr_main")}</span>}
            {l !== main && filled(l) && <span aria-label={t("tr_filled")} className="h-1.5 w-1.5 rounded-full bg-ok" />}
          </button>
        ))}
      </span>
      {value !== main && <span className="text-[13px] text-muted">{t("tr_hint", { lang: value.toUpperCase() })}</span>}
    </div>
  );
}

/** Light / Dark, same look as LangSwitch. */
export function ThemeSwitch({ className }: { className?: string }) {
  const { t } = useTranslation();
  const [current, setCurrent] = useState(() => effectiveTheme());
  const options = ["light", "dark"] as const;
  return (
    <span role="group" aria-label={t("theme")} className={cx("flex gap-0.5 rounded-full bg-chip p-[3px]", className)}>
      {options.map((o) => (
        <button
          key={o}
          type="button"
          onClick={() => {
            setTheme(o);
            setCurrent(o);
          }}
          aria-pressed={current === o}
          className={cx(
            "h-8 cursor-pointer rounded-full px-3 text-[13px] transition",
            current === o ? "bg-paper text-ink" : "text-muted hover:text-ink",
          )}
        >
          {t(`theme_${o}`)}
        </button>
      ))}
    </span>
  );
}

/** Round button that switches light <-> dark. Shows a moon in the light
 *  theme (tap for dark) and a sun in the dark one. */
export function ThemeButton({ className }: { className?: string }) {
  const { t } = useTranslation();
  const [current, setCurrent] = useState(() => effectiveTheme());
  const label = t(current === "dark" ? "theme_to_light" : "theme_to_dark");
  return (
    <button
      type="button"
      onClick={() => setCurrent(toggleTheme())}
      aria-label={label}
      title={label}
      className={cx(
        "flex h-[38px] w-[38px] shrink-0 cursor-pointer items-center justify-center rounded-full bg-chip text-ink hover:bg-line",
        className,
      )}
    >
      <svg
        aria-hidden="true"
        width="18"
        height="18"
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        strokeWidth="1.8"
        strokeLinecap="round"
      >
        {current === "dark" ? (
          <>
            <circle cx="12" cy="12" r="4" />
            <path d="M12 2.5v2M12 19.5v2M2.5 12h2M19.5 12h2M5.3 5.3l1.4 1.4M17.3 17.3l1.4 1.4M5.3 18.7l1.4-1.4M17.3 6.7l1.4-1.4" />
          </>
        ) : (
          <path d="M20 14.5A8 8 0 1 1 9.5 4a6.5 6.5 0 0 0 10.5 10.5z" />
        )}
      </svg>
    </button>
  );
}

/** Theme + language, the right side of every public header. */
export function HeaderTools() {
  return (
    <div className="flex items-center gap-2">
      <ThemeButton />
      <LangSwitch />
    </div>
  );
}

/** Sleeping cuckoo with a line of text, for empty lists and "nothing here". */
export function EmptyState({ children, size = 64 }: { children: ReactNode; size?: number }) {
  return (
    <div className="flex flex-col items-center gap-3 py-10 text-center">
      <Bird size={size} mood="sleep" />
      <p className="max-w-72 text-[15px] text-muted">{children}</p>
    </div>
  );
}

export function Spinner() {
  const { t } = useTranslation();
  return <p className="py-10 text-center text-sm text-muted">{t("loading")}</p>;
}

const ICONS = {
  back: "M15 5l-7 7 7 7",
  next: "M9 5l7 7-7 7",
  close: "M6 6l12 12M18 6L6 18",
  plus: "M12 5v14M5 12h14",
  check: "M5 12.5l4.5 4.5L19 7.5",
  search: "M11 18a7 7 0 1 0 0-14 7 7 0 0 0 0 14zM20 20l-4-4",
  today: "M3 11l9-7 9 7v9a1 1 0 0 1-1 1h-5v-6h-6v6H4a1 1 0 0 1-1-1z",
  calendar: "M4 5h16v16H4zM4 10h16M9 3v4M15 3v4",
  clients: "M9 11a4 4 0 1 0 0-8 4 4 0 0 0 0 8zM2 21a7 7 0 0 1 14 0M17 4a4 4 0 0 1 0 7M22 21a7 7 0 0 0-4-6.3",
  services: "M4 5h16v14H4zM4 15l5-5 4 4 3-3 4 4",
  profile: "M12 12a4 4 0 1 0 0-8 4 4 0 0 0 0 8zM4 21a8 8 0 0 1 16 0",
  clock: "M12 21a9 9 0 1 0 0-18 9 9 0 0 0 0 18zM12 7v5l3 2",
  chat: "M4 5h16v11H10l-5 4v-4H4z",
  link: "M10 14a4 4 0 0 0 5.7 0l3-3a4 4 0 0 0-5.7-5.7l-1 1M14 10a4 4 0 0 0-5.7 0l-3 3a4 4 0 0 0 5.7 5.7l1-1",
} as const;

export type IconName = keyof typeof ICONS;

export function Icon({
  name,
  size = 18,
  className,
  strokeWidth = 1.8,
}: {
  name: IconName;
  size?: number;
  className?: string;
  strokeWidth?: number;
}) {
  return (
    <svg
      aria-hidden="true"
      width={size}
      height={size}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth={strokeWidth}
      strokeLinecap="round"
      strokeLinejoin="round"
      className={className}
    >
      <path d={ICONS[name]} />
    </svg>
  );
}

/** Round grey button with an icon: back, close. */
export function IconButton({
  icon,
  label,
  onClick,
  to,
  className,
}: {
  icon: IconName;
  label: string;
  onClick?: () => void;
  to?: string;
  className?: string;
}) {
  const cls = cx(
    "flex h-10 w-10 shrink-0 cursor-pointer items-center justify-center rounded-full bg-chip text-ink hover:bg-line",
    className,
  );
  if (to) {
    return (
      <Link to={to} aria-label={label} className={cls}>
        <Icon name={icon} size={16} strokeWidth={2} />
      </Link>
    );
  }
  return (
    <button type="button" aria-label={label} onClick={onClick} className={cls}>
      <Icon name={icon} size={16} strokeWidth={2} />
    </button>
  );
}

// A computer-width screen (Tailwind's lg): the cabinet gets a side menu, a
// week calendar and lists with the card beside them.
const DESKTOP = "(min-width: 1024px)";

const desktopMedia = () => (typeof window !== "undefined" ? window.matchMedia(DESKTOP) : null);

function onDesktopChange(notify: () => void) {
  const m = desktopMedia();
  m?.addEventListener("change", notify);
  return () => m?.removeEventListener("change", notify);
}

export function useDesktop(): boolean {
  return useSyncExternalStore(onDesktopChange, () => desktopMedia()?.matches ?? false);
}

/** Large thin page title with an optional small line above it. */
export function PageTitle({ over, children, right }: { over?: ReactNode; children: ReactNode; right?: ReactNode }) {
  return (
    <div className="flex items-end justify-between gap-3 px-5 pt-5 lg:pt-7">
      <div className="flex min-w-0 flex-col gap-0.5">
        {over && <span className="text-[13px] text-muted first-letter:uppercase lg:text-sm">{over}</span>}
        <h1 className="display text-[32px] lg:text-[40px]">{children}</h1>
      </div>
      {right}
    </div>
  );
}

/** A bar fixed to the bottom of the screen, inside the page column. */
export function BottomBar({ children, className }: { children: ReactNode; className?: string }) {
  return (
    <div className="fixed inset-x-0 bottom-0 z-20 bg-paper/95 backdrop-blur">
      <div className={cx("pb-safe mx-auto flex max-w-md flex-col gap-2 px-5 pt-3", className)}>{children}</div>
    </div>
  );
}

const FOCUSABLE =
  'a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])';

/**
 * Keyboard focus for a modal: moves into it on open, Tab cycles inside it,
 * and focus goes back to where it was (usually the button that opened it) on close.
 */
export function useModalFocus(ref: RefObject<HTMLElement | null>, open: boolean) {
  useEffect(() => {
    const el = ref.current;
    if (!open || !el) return;
    const before = document.activeElement as HTMLElement | null;
    // A field with autoFocus inside keeps its focus.
    if (!el.contains(document.activeElement)) el.focus({ preventScroll: true });
    const onKey = (e: KeyboardEvent) => {
      if (e.key !== "Tab") return;
      const items = [...el.querySelectorAll<HTMLElement>(FOCUSABLE)].filter((x) => x.offsetParent !== null);
      if (items.length === 0) return;
      const first = items[0];
      const last = items[items.length - 1];
      const inside = el.contains(document.activeElement);
      if (e.shiftKey && (document.activeElement === first || !inside)) {
        e.preventDefault();
        last.focus();
      } else if (!e.shiftKey && (document.activeElement === last || !inside)) {
        e.preventDefault();
        first.focus();
      }
    };
    document.addEventListener("keydown", onKey);
    return () => {
      document.removeEventListener("keydown", onKey);
      before?.focus?.({ preventScroll: true });
    };
  }, [ref, open]);
}

/** A panel that slides up from the bottom over the page; on a computer it
 *  stands on the right side of the screen instead. */
export function Sheet({
  open,
  onClose,
  title,
  children,
}: {
  open: boolean;
  onClose: () => void;
  title: string;
  children: ReactNode;
}) {
  const { t } = useTranslation();
  const panel = useRef<HTMLDivElement>(null);
  useModalFocus(panel, open);
  useEffect(() => {
    if (!open) return;
    const onKey = (e: KeyboardEvent) => e.key === "Escape" && onClose();
    document.addEventListener("keydown", onKey);
    const overflow = document.body.style.overflow;
    document.body.style.overflow = "hidden";
    return () => {
      document.removeEventListener("keydown", onKey);
      document.body.style.overflow = overflow;
    };
  }, [open, onClose]);
  if (!open) return null;
  return (
    <div
      className="fixed inset-0 z-40 flex items-end justify-center lg:items-stretch lg:justify-end"
      role="dialog"
      aria-modal="true"
      aria-label={title}
    >
      <button type="button" aria-label={t("close")} className="absolute inset-0 cursor-default bg-ink/30" onClick={onClose} />
      <div
        ref={panel}
        tabIndex={-1}
        className="pb-safe relative max-h-[92dvh] w-full max-w-md overflow-y-auto rounded-t-3xl bg-paper px-5 pt-5 outline-none lg:max-h-none lg:max-w-[460px] lg:rounded-none lg:px-7 lg:pt-7 lg:pb-8"
      >
        <div className="mb-4 flex items-center justify-between gap-3">
          <h2 className="text-[22px] font-light tracking-tight">{title}</h2>
          <IconButton icon="close" label={t("close")} onClick={onClose} />
        </div>
        {children}
      </div>
    </div>
  );
}

/** A row in a grey list: title, optional subtitle, chevron. */
export function RowLink({
  to,
  href,
  title,
  sub,
  right,
}: {
  to?: string;
  href?: string;
  title: ReactNode;
  sub?: ReactNode;
  right?: ReactNode;
}) {
  const inner = (
    <>
      <span className="flex min-w-0 flex-1 flex-col gap-0.5">
        <span className="text-[15px]">{title}</span>
        {sub && <span className="text-[13px] text-muted">{sub}</span>}
      </span>
      {right ?? <Icon name="next" size={16} className="text-faint" strokeWidth={2} />}
    </>
  );
  const cls = "flex min-h-14 items-center gap-3 rounded-[14px] bg-surface px-4 py-3 hover:bg-chip";
  if (to) {
    return (
      <Link to={to} className={cls}>
        {inner}
      </Link>
    );
  }
  return (
    <a href={href} target="_blank" rel="noopener" className={cls}>
      {inner}
    </a>
  );
}

/** First letter in a circle, for people without a photo. */
export function Initial({ name, size = 44, className }: { name: string; size?: number; className?: string }) {
  return (
    <span
      aria-hidden="true"
      style={{ width: size, height: size, fontSize: size * 0.4 }}
      className={cx("flex shrink-0 items-center justify-center rounded-full bg-chip font-light", className)}
    >
      {(name.trim()[0] ?? "?").toUpperCase()}
    </span>
  );
}
