import { useState } from "react";
import { Navigate, NavLink, Outlet, useNavigate, useOutletContext } from "react-router";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { api, ApiError, getToken, setToken, type Master } from "../api";
import { Button, Card, ErrorText, LangSwitch, Spinner } from "../components/ui";
import { publicURL } from "../time";
import ProfileForm from "../components/ProfileForm";

export function useMaster() {
  return useOutletContext<Master>();
}

export default function CabinetLayout() {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const qc = useQueryClient();
  const token = getToken();
  const master = useQuery({ queryKey: ["master"], queryFn: api.master, enabled: !!token });

  if (!token) return <Navigate to="/login" replace />;

  const logout = () => {
    setToken(null);
    qc.clear();
    navigate("/login", { replace: true });
  };

  const err = master.error;
  if (err instanceof ApiError && err.status === 401) {
    setToken(null);
    return <Navigate to="/login" replace />;
  }
  const needsProfile = err instanceof ApiError && err.code === "profile_required";

  return (
    <div className="mx-auto flex min-h-screen max-w-2xl flex-col gap-4 px-4 pb-12">
      <header className="flex items-center justify-between py-4">
        <span className="text-xl font-bold">Kaikio</span>
        <div className="flex items-center gap-3">
          <LangSwitch />
          <Button variant="ghost" size="sm" onClick={logout}>
            {t("logout")}
          </Button>
        </div>
      </header>

      {master.isPending ? (
        <Spinner />
      ) : needsProfile ? (
        <Card>
          <h1 className="mb-1 text-xl font-semibold">{t("onboarding_title")}</h1>
          <p className="mb-4 text-sm text-slate-500">{t("onboarding_hint")}</p>
          <ProfileForm master={null} />
        </Card>
      ) : master.data ? (
        <>
          <LinkCard slug={master.data.slug} />
          <nav className="flex gap-1 overflow-x-auto border-b border-slate-200 dark:border-slate-800">
            {[
              ["/", "tab_bookings"],
              ["/services", "tab_services"],
              ["/schedule", "tab_schedule"],
              ["/profile", "tab_profile"],
            ].map(([to, key]) => (
              <NavLink
                key={to}
                to={to}
                end
                className={({ isActive }) =>
                  `whitespace-nowrap border-b-2 px-3 py-2.5 ${
                    isActive ? "border-indigo-600 font-semibold text-indigo-600" : "border-transparent text-slate-500"
                  }`
                }
              >
                {t(key)}
              </NavLink>
            ))}
          </nav>
          <Outlet context={master.data} />
        </>
      ) : (
        <ErrorText error={err} />
      )}
    </div>
  );
}

function LinkCard({ slug }: { slug: string }) {
  const { t } = useTranslation();
  const [copied, setCopied] = useState(false);
  const url = publicURL(slug);
  return (
    <Card className="flex flex-col gap-1">
      <span className="text-sm text-slate-500">{t("your_link")}</span>
      <div className="flex items-center justify-between gap-3">
        <a href={url} target="_blank" rel="noopener" className="truncate font-medium text-indigo-600 dark:text-indigo-400">
          {url.replace(/^https?:\/\//, "")}
        </a>
        <Button
          variant="secondary"
          size="sm"
          onClick={async () => {
            try {
              await navigator.clipboard.writeText(url);
              setCopied(true);
              setTimeout(() => setCopied(false), 1500);
            } catch {
              // clipboard blocked
            }
          }}
        >
          {copied ? t("copied") : t("copy")}
        </Button>
      </div>
    </Card>
  );
}
