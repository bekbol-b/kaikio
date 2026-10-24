import { Link } from "react-router";
import { useQuery } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { api } from "../../api";
import { Icon, cx } from "../../components/ui";
import { publicURL, shortURL } from "../../hosts";
import { useMaster } from "./CabinetLayout";

const SHARED_KEY = "kaikio_shared";

/** Remembers on this device that the master has copied or shared their link. */
export function markShared() {
  try {
    localStorage.setItem(SHARED_KEY, "1");
  } catch {
    // ignore
  }
}

function wasShared() {
  try {
    return localStorage.getItem(SHARED_KEY) === "1";
  } catch {
    return false;
  }
}

// "A couple of steps to the first booking", shown on Today until the master
// has services and has shared the link.
export default function SetupCard() {
  const { t } = useTranslation();
  const master = useMaster();
  const services = useQuery({ queryKey: ["services"], queryFn: api.services });
  const schedule = useQuery({ queryKey: ["schedule"], queryFn: api.schedule });
  const shared = wasShared();

  if (!services.data || !schedule.data) return null;
  const nServices = services.data.filter((s) => s.is_active).length;
  if (nServices > 0 && shared) return null;

  const steps = [
    { done: true, title: t("setup_profile"), sub: shortURL(publicURL(master.slug)), to: "/profile" },
    {
      done: nServices > 0,
      title: t("setup_services"),
      sub: nServices ? t("setup_services_done", { count: nServices }) : t("setup_services_hint"),
      to: "/services",
    },
    { done: schedule.data.working_hours.length > 0, title: t("setup_schedule"), sub: t("setup_schedule_hint"), to: "/schedule" },
    { done: false, soon: true, title: t("setup_photos"), sub: t("setup_photos_hint") },
    { done: shared, title: t("setup_share"), sub: t("setup_share_hint"), to: "/share" },
  ];
  const nextIndex = steps.findIndex((s) => !s.done && !s.soon);

  return (
    <section className="mx-5 mt-5 flex flex-col gap-3 rounded-2xl bg-surface p-4">
      <div className="flex flex-col gap-2">
        <h2 className="text-[20px] font-light tracking-tight">{t("setup_title")}</h2>
        <div className="grid grid-cols-5 gap-1" aria-hidden="true">
          {steps.map((s, i) => (
            <span key={i} className={cx("h-1 rounded-full", s.done ? "bg-ink" : "bg-line")} />
          ))}
        </div>
      </div>
      <ol className="flex flex-col">
        {steps.map((s, i) => {
          const content = (
            <>
              <span
                className={cx(
                  "flex h-6 w-6 shrink-0 items-center justify-center rounded-full text-xs",
                  s.done ? "bg-ink text-paper" : i === nextIndex ? "bg-accent" : "bg-paper text-muted",
                )}
              >
                {s.done ? <Icon name="check" size={12} strokeWidth={3} /> : i + 1}
              </span>
              <span className="flex min-w-0 flex-1 flex-col">
                <span className={cx("text-[15px]", s.done && "text-muted")}>{s.title}</span>
                <span className="truncate text-[13px] text-muted">{s.sub}</span>
              </span>
              {s.soon ? (
                <span className="text-xs text-faint">{t("soon")}</span>
              ) : (
                !s.done && <Icon name="next" size={14} className="text-faint" strokeWidth={2} />
              )}
            </>
          );
          return (
            <li key={i} className="border-b border-line last:border-b-0">
              {s.to && !s.done ? (
                <Link to={s.to} className="flex items-center gap-3 py-2.5">
                  {content}
                </Link>
              ) : (
                <div className="flex items-center gap-3 py-2.5">{content}</div>
              )}
            </li>
          );
        })}
      </ol>
    </section>
  );
}
