import { useCallback, useState } from "react";
import { Link, Navigate, NavLink, Outlet, useLocation, useOutletContext } from "react-router";
import { useQuery } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { api, ApiError, getToken, setToken, type Master } from "../../api";
import { ErrorText, HeaderTools, Icon, IconButton, Initial, Spinner, ThemeButton, cx, type IconName } from "../../components/ui";
import { Logo } from "../../components/Logo";
import { publicURL, shortURL } from "../../hosts";
import ProfileForm from "../../components/ProfileForm";
import NewBookingSheet, { type NewBookingPrefill } from "./NewBookingSheet";

interface CabinetContext {
  master: Master;
  newBooking: (prefill?: NewBookingPrefill) => void;
}

export const useMaster = () => useOutletContext<CabinetContext>().master;
export const useNewBooking = () => useOutletContext<CabinetContext>().newBooking;

const TABS: { to: string; key: string; icon: IconName }[] = [
  { to: "/", key: "tab_today", icon: "today" },
  { to: "/calendar", key: "tab_calendar", icon: "calendar" },
  { to: "/clients", key: "tab_clients", icon: "clients" },
  { to: "/services", key: "tab_services", icon: "services" },
  { to: "/profile", key: "tab_profile", icon: "profile" },
];

// On a computer the profile's own pages sit in the side menu under "Profile".
const PROFILE_PAGES: { to: string; key: string }[] = [
  { to: "/profile", key: "page_details" },
  { to: "/schedule", key: "working_hours" },
  { to: "/photos", key: "photos_title" },
  { to: "/reviews", key: "reviews_title" },
  { to: "/share", key: "link_and_qr" },
  { to: "/account", key: "account_security" },
];

// Pages with two columns on a computer; the rest are a single, narrower column.
const WIDE = ["/calendar", "/clients", "/messages", "/services", "/profile", "/photos"];

export default function CabinetLayout() {
  const { pathname } = useLocation();
  const token = getToken();
  const master = useQuery({ queryKey: ["master"], queryFn: api.master, enabled: !!token });
  const [prefill, setPrefill] = useState<NewBookingPrefill | null>(null);
  const newBooking = useCallback((p?: NewBookingPrefill) => setPrefill(p ?? {}), []);
  const close = useCallback(() => setPrefill(null), []);

  if (!token) return <Navigate to="/login" replace />;

  const err = master.error;
  if (err instanceof ApiError && err.status === 401) {
    setToken(null);
    return <Navigate to="/login" replace />;
  }
  if (master.isPending) return <Spinner />;
  if (err instanceof ApiError && err.code === "profile_required") return <Onboarding />;
  if (!master.data) {
    return (
      <div className="p-5">
        <ErrorText error={err} />
      </div>
    );
  }

  const wide = pathname === "/" || WIDE.some((p) => pathname.startsWith(p));
  return (
    <div className="mx-auto min-h-dvh max-w-md pb-28 lg:flex lg:max-w-none lg:pb-0">
      <SideNav master={master.data} />
      <main className="lg:min-w-0 lg:flex-1 lg:px-6 lg:pb-12">
        <div className={wide ? "lg:max-w-[1180px]" : "lg:max-w-3xl"}>
          <Outlet context={{ master: master.data, newBooking } satisfies CabinetContext} />
        </div>
      </main>
      <BottomNav />
      {prefill && <NewBookingSheet master={master.data} prefill={prefill} onClose={close} />}
    </div>
  );
}

function BottomNav() {
  const { t } = useTranslation();
  return (
    <nav className="fixed inset-x-0 bottom-0 z-30 border-t border-line bg-paper lg:hidden">
      <div className="pb-safe mx-auto grid max-w-md grid-cols-5 pt-2">
        {TABS.map((tab) => (
          <NavLink
            key={tab.to}
            to={tab.to}
            end={tab.to === "/"}
            className={({ isActive }) =>
              cx(
                "flex flex-col items-center justify-center gap-1 py-1 text-[11px]",
                isActive ? "text-ink" : "text-faint hover:text-ink",
              )
            }
          >
            <Icon name={tab.icon} size={22} strokeWidth={1.6} />
            {t(tab.key)}
          </NavLink>
        ))}
      </div>
    </nav>
  );
}

/** The menu on the left on a computer, in place of the bottom one: every
 *  section, the page link to share, and who is signed in. */
function SideNav({ master }: { master: Master }) {
  const { t } = useTranslation();
  const { pathname } = useLocation();
  const unread = useUnread();
  const [copied, setCopied] = useState(false);
  const url = publicURL(master.slug);
  const inProfile = PROFILE_PAGES.some((p) => pathname.startsWith(p.to));
  const items: { to: string; key: string; icon: IconName; badge?: number }[] = [
    ...TABS.slice(0, 3),
    { to: "/messages", key: "chats_title", icon: "chat", badge: unread },
    ...TABS.slice(3),
  ];
  const item = (active: boolean) =>
    cx("flex h-11 items-center gap-3 rounded-xl px-3 text-[15px]", active ? "bg-paper text-ink" : "text-muted hover:text-ink");

  return (
    <aside className="sticky top-0 hidden h-dvh w-[248px] shrink-0 flex-col gap-6 overflow-y-auto bg-surface px-4 py-6 lg:flex">
      <div className="px-3">
        <Logo to="/" pro />
      </div>
      <nav aria-label={t("menu")} className="flex flex-col gap-0.5">
        {items.map((tab) => (
          <div key={tab.to} className="flex flex-col gap-0.5">
            <NavLink
              to={tab.to}
              end={tab.to === "/"}
              className={({ isActive }) => item(isActive && !(tab.to === "/profile" && inProfile))}
            >
              <Icon name={tab.icon} size={20} strokeWidth={1.6} />
              <span className="flex-1">{t(tab.key)}</span>
              {!!tab.badge && (
                <span className="flex h-5 min-w-5 items-center justify-center rounded-full bg-danger px-1.5 text-xs text-paper">
                  {tab.badge > 9 ? "9+" : tab.badge}
                </span>
              )}
            </NavLink>
            {tab.to === "/profile" &&
              inProfile &&
              PROFILE_PAGES.map((p) => (
                <NavLink
                  key={p.to}
                  to={p.to}
                  className={({ isActive }) =>
                    cx(
                      "flex h-9 items-center rounded-[10px] pr-3 pl-11 text-sm",
                      isActive ? "bg-paper text-ink" : "text-muted hover:text-ink",
                    )
                  }
                >
                  {t(p.key)}
                </NavLink>
              ))}
          </div>
        ))}
      </nav>
      <div className="mt-auto flex flex-col gap-3">
        <div className="flex flex-col gap-2 rounded-[14px] bg-paper p-3.5">
          <span className="text-xs text-muted">{t("your_link")}</span>
          <a href={url} target="_blank" rel="noopener" className="truncate text-sm hover:underline">
            {shortURL(url)}
          </a>
          <div className="flex gap-1.5">
            <button
              type="button"
              onClick={() => navigator.clipboard?.writeText(url).then(() => setCopied(true))}
              onBlur={() => setCopied(false)}
              className="h-9 flex-1 cursor-pointer rounded-[10px] bg-chip text-[13px] hover:bg-line"
            >
              {t(copied ? "copied" : "copy")}
            </button>
            <Link
              to="/share"
              className="flex h-9 flex-1 items-center justify-center rounded-[10px] bg-chip text-[13px] hover:bg-line"
            >
              {t("qr_short")}
            </Link>
          </div>
        </div>
        <div className="flex items-center gap-2.5 px-3 py-2">
          <Initial name={master.display_name} size={36} />
          <span className="min-w-0 flex-1 truncate text-sm">{master.display_name}</span>
          <ThemeButton className="bg-paper" />
        </div>
      </div>
    </aside>
  );
}

/** First visit: the profile (name and link) before anything else. */
function Onboarding() {
  const { t } = useTranslation();
  return (
    <div className="mx-auto min-h-dvh max-w-md px-5 pb-12">
      <header className="flex items-center justify-between py-4">
        <Logo pro />
        <HeaderTools />
      </header>
      <h1 className="display pt-4 text-[34px]">{t("onboarding_title")}</h1>
      <p className="pt-2 pb-6 text-[15px] text-muted">{t("onboarding_hint")}</p>
      <ProfileForm master={null} />
    </div>
  );
}

/** Icon buttons on the right of a cabinet page title: my link (optional),
 *  light/dark, and "+" for a new booking on the given day. */
export function CabinetTools({ date, link }: { date?: string; link?: boolean }) {
  const { t } = useTranslation();
  const newBooking = useNewBooking();
  return (
    <div className="flex shrink-0 items-center gap-2 pb-1">
      {link && <IconButton icon="link" label={t("my_link")} to="/share" className="h-[38px] w-[38px] lg:hidden" />}
      <ChatsButton />
      <ThemeButton className="lg:hidden" />
      <button
        type="button"
        onClick={() => newBooking({ date })}
        aria-label={t("new_booking_short")}
        title={t("new_booking_short")}
        className="flex h-[38px] w-[38px] shrink-0 cursor-pointer items-center justify-center gap-2 rounded-full bg-accent hover:brightness-[0.97] lg:h-11 lg:w-auto lg:px-5"
      >
        <Icon name="plus" size={18} strokeWidth={2.2} />
        <span className="hidden text-[15px] lg:inline">{t("booking_short")}</span>
      </button>
    </div>
  );
}

/** Unread client messages over all chats. */
function useUnread() {
  const chats = useQuery({ queryKey: ["chats"], queryFn: api.chats, refetchInterval: 30_000 });
  return (chats.data ?? []).reduce((n, c) => n + c.unread, 0);
}

/** Messages from clients (#11), with the number of unread ones. On a computer they are in the side menu. */
function ChatsButton() {
  const { t } = useTranslation();
  const unread = useUnread();
  return (
    <Link
      to="/messages"
      aria-label={unread ? `${t("chats_title")}: ${unread}` : t("chats_title")}
      className="relative flex h-[38px] w-[38px] shrink-0 items-center justify-center rounded-full bg-chip text-ink hover:bg-line lg:hidden"
    >
      <Icon name="chat" size={16} strokeWidth={2} />
      {unread > 0 && (
        <span className="absolute -top-1 -right-1 flex h-[18px] min-w-[18px] items-center justify-center rounded-full bg-danger px-1 text-[11px] text-paper">
          {unread > 9 ? "9+" : unread}
        </span>
      )}
    </Link>
  );
}

export function logout() {
  setToken(null);
  location.href = "/login";
}
