import { useCallback, useState } from "react";
import { Navigate, NavLink, Outlet, useOutletContext } from "react-router";
import { useQuery } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { api, ApiError, getToken, setToken, type Master } from "../../api";
import { ErrorText, Icon, Spinner, cx, type IconName, HeaderTools } from "../../components/ui";
import { Logo } from "../../components/Logo";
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

export default function CabinetLayout() {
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

  return (
    <div className="mx-auto min-h-dvh max-w-md pb-40">
      <Outlet context={{ master: master.data, newBooking } satisfies CabinetContext} />
      <BottomNav />
      {prefill && <NewBookingSheet master={master.data} prefill={prefill} onClose={close} />}
    </div>
  );
}

function BottomNav() {
  const { t } = useTranslation();
  return (
    <nav className="fixed inset-x-0 bottom-0 z-30 border-t border-line bg-paper">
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

/** Floating "+ Booking" button above the bottom nav. */
export function NewBookingButton({ date }: { date?: string }) {
  const { t } = useTranslation();
  const newBooking = useNewBooking();
  return (
    <div className="pointer-events-none fixed inset-x-0 bottom-[92px] z-20">
      <div className="mx-auto flex max-w-md justify-end px-5">
        <button
          type="button"
          onClick={() => newBooking({ date })}
          className="pointer-events-auto flex h-[52px] cursor-pointer items-center gap-2 rounded-full bg-ink px-5 text-[15px] text-paper shadow-lg shadow-ink/10 hover:opacity-90"
        >
          <Icon name="plus" size={16} strokeWidth={2} />
          {t("new_booking")}
        </button>
      </div>
    </div>
  );
}

export function logout() {
  setToken(null);
  location.href = "/login";
}
