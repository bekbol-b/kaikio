import { useState } from "react";
import { NavLink } from "react-router";
import { useQuery } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { api, type Client } from "../../api";
import { Chip, ErrorText, Icon, Initial, PageTitle, Spinner, EmptyState, cx } from "../../components/ui";
import { fmtDayMonth, fmtMoney } from "../../time";
import { useMaster } from "./CabinetLayout";

const LOST_DAYS = 42;

export type Segment = "regular" | "lost" | "new" | "";

/** Regulars came 3+ times; "lost" haven't been in 6 weeks and have nothing booked. */
export function segment(c: Client): Segment {
  const last = c.last_visit ? new Date(c.last_visit).getTime() : 0;
  if (last && !c.next_at && Date.now() - last > LOST_DAYS * 86_400_000) return "lost";
  if (c.visits >= 3) return "regular";
  if (c.visits <= 1) return "new";
  return "";
}

const FILTERS = ["all", "regular", "lost", "new"] as const;

export default function ClientsPage() {
  const { t } = useTranslation();
  const { timezone: tz } = useMaster();
  const clients = useQuery({ queryKey: ["clients"], queryFn: api.clients });
  const [filter, setFilter] = useState<(typeof FILTERS)[number]>("all");
  const [q, setQ] = useState("");

  const all = clients.data ?? [];
  const query = q.trim().toLowerCase();
  const digits = query.replace(/\D/g, "");
  const list = all
    .filter((c) => filter === "all" || segment(c) === filter)
    .filter((c) => !query || c.name.toLowerCase().includes(query) || (digits.length >= 2 && c.phone.includes(digits)));
  const lost = all.filter((c) => segment(c) === "lost").length;

  return (
    <>
      <PageTitle over={t("people_count", { count: all.length })}>{t("tab_clients")}</PageTitle>

      <div className="px-5 pt-4">
        <label className="flex h-12 items-center gap-2.5 rounded-xl bg-chip px-3.5 focus-within:bg-paper focus-within:ring-1 focus-within:ring-ink">
          <Icon name="search" size={16} className="text-muted" strokeWidth={2} />
          <input
            type="search"
            value={q}
            onChange={(e) => setQ(e.target.value)}
            placeholder={t("search_client")}
            aria-label={t("search_client")}
            className="h-full min-w-0 flex-1 bg-transparent text-base outline-none placeholder:text-faint"
          />
        </label>
      </div>

      <div className="scroll-x no-scrollbar flex gap-1.5 overflow-x-auto px-5 pt-3 lg:flex-wrap lg:overflow-visible">
        {FILTERS.map((f) => (
          <Chip key={f} active={filter === f} onClick={() => setFilter(f)}>
            {t(`filter_${f}`)}
          </Chip>
        ))}
      </div>

      {lost > 0 && filter === "all" && !query && (
        <button
          type="button"
          onClick={() => setFilter("lost")}
          className="mx-5 mt-4 flex cursor-pointer flex-col items-start gap-1 rounded-2xl bg-accent-soft p-4 text-left"
        >
          <span className="text-[15px]">{t("lost_nudge", { count: lost })}</span>
          <span className="text-sm underline underline-offset-4">{t("lost_nudge_action")}</span>
        </button>
      )}

      <div className="flex flex-col px-5 pt-3">
        {clients.isPending && <Spinner />}
        <ErrorText error={clients.error} />
        {clients.isSuccess && all.length === 0 && <EmptyState>{t("clients_empty")}</EmptyState>}
        {clients.isSuccess && all.length > 0 && list.length === 0 && (
          <p className="py-10 text-center text-[15px] text-muted">{t("nothing_found")}</p>
        )}
        {list.map((c) => (
          <NavLink
            key={c.phone}
            to={`/clients/${encodeURIComponent(c.phone)}`}
            className={({ isActive }) =>
              cx(
                "flex min-h-[68px] items-center gap-3 border-b border-line py-2.5 lg:rounded-xl lg:px-3",
                isActive && "lg:bg-chip",
              )
            }
          >
            <Initial name={c.name} />
            <span className="flex min-w-0 flex-1 flex-col gap-0.5">
              <span className="truncate text-[15px]">{c.name}</span>
              <span className="truncate text-[13px] text-muted">
                {c.next_at
                  ? t("client_next", { date: fmtDayMonth(c.next_at, tz) })
                  : c.last_visit
                    ? t("client_last", { date: fmtDayMonth(c.last_visit, tz) })
                    : t("client_no_visits")}
              </span>
            </span>
            <span className="flex flex-col items-end gap-0.5">
              <span className="text-sm whitespace-nowrap">{fmtMoney(c.spent, true)}</span>
              <span className="text-xs whitespace-nowrap text-muted">{t("visits_n", { count: c.visits })}</span>
            </span>
          </NavLink>
        ))}
      </div>
    </>
  );
}
