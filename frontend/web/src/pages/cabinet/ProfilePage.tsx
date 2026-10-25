import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { api, type Schedule } from "../../api";
import { Button, LangSwitch, buttonCls, PageTitle, RowLink, ThemeSwitch } from "../../components/ui";
import ProfileForm from "../../components/ProfileForm";
import { fmtRating } from "../../components/Stars";
import { publicURL, shortURL } from "../../hosts";
import { logout, useMaster } from "./CabinetLayout";

/** "Mon–Sat 10:00–19:00" when every working day has the same hours; "2/2 10:00–20:00" for shifts. */
function hoursSummary({ working_hours: hours, cycle }: Schedule, short: readonly string[]): string {
  if (hours.length === 0) return "";
  if (cycle) {
    const day = hours.filter((h) => h.weekday === hours[0].weekday);
    return `${cycle.on}/${cycle.off} ${day.map((h) => `${h.start}–${h.end}`).join(", ")}`;
  }
  const days = [...new Set(hours.map((h) => h.weekday))].sort();
  const sameHours = hours.every((h) => h.start === hours[0].start && h.end === hours[0].end) && hours.length === days.length;
  const contiguous = days.every((d, i) => i === 0 || d === days[i - 1] + 1);
  const range =
    contiguous && days.length > 1
      ? `${short[days[0] - 1]}–${short[days[days.length - 1] - 1]}`
      : days.map((d) => short[d - 1]).join(", ");
  return sameHours ? `${range} ${hours[0].start}–${hours[0].end}` : range;
}

export default function ProfilePage() {
  const { t } = useTranslation();
  const master = useMaster();
  const schedule = useQuery({ queryKey: ["schedule"], queryFn: api.schedule });
  const me = useQuery({ queryKey: ["me"], queryFn: api.me });
  const photos = useQuery({ queryKey: ["photos"], queryFn: api.photos });
  const reviews = useQuery({ queryKey: ["reviews-summary"], queryFn: () => api.reviews() });
  const rating = reviews.data?.rating;
  const url = publicURL(master.slug);
  const short = t("weekdays_short", { returnObjects: true }) as string[];

  return (
    <div className="pb-6">
      <PageTitle over={master.display_name}>{t("tab_profile")}</PageTitle>

      {/* On a computer: the page's details on the left, the settings on the right. */}
      <div className="lg:grid lg:grid-cols-[minmax(0,1fr)_340px] lg:items-start lg:gap-x-10 lg:px-5">
        <div className="flex flex-col gap-2 px-5 pt-5 lg:col-start-2 lg:row-start-1 lg:px-0 lg:pt-7">
          <RowLink href={url} title={t("open_my_page")} sub={shortURL(url)} />
          <RowLink to="/share" title={t("link_and_qr")} sub={t("link_and_qr_sub")} />
          <RowLink
            to="/schedule"
            title={t("working_hours")}
            sub={schedule.data ? hoursSummary(schedule.data, short) || t("no_hours") : ""}
          />
          <RowLink
            to="/photos"
            title={t("photos_title")}
            sub={photos.data ? t("photos_count", { count: photos.data.length, max: 20 }) : ""}
          />
          <RowLink
            to="/reviews"
            title={t("reviews_title")}
            sub={
              !rating
                ? ""
                : rating.count
                  ? [rating.average !== null && `${fmtRating(rating.average)} ★`, t("reviews_n", { count: rating.count })]
                      .filter(Boolean)
                      .join(" · ")
                  : t("reviews_none")
            }
          />
          <TelegramRow />
          <RowLink to="/account" title={t("account_security")} sub={me.data?.email ?? ""} />
          <div className="flex min-h-14 items-center justify-between rounded-[14px] bg-surface px-4">
            <span className="text-[15px]">{t("app_language")}</span>
            <LangSwitch className="text-sm" />
          </div>
          <div className="flex min-h-14 items-center justify-between rounded-[14px] bg-surface px-4">
            <span className="text-[15px]">{t("theme")}</span>
            <ThemeSwitch />
          </div>
        </div>

        <section className="px-5 pt-8 lg:col-start-1 lg:row-span-2 lg:row-start-1 lg:px-0 lg:pt-7">
          <h2 className="pb-4 text-[22px] font-light tracking-tight">{t("page_details")}</h2>
          <ProfileForm key={master.id} master={master} />
        </section>

        <div className="flex justify-center px-5 pt-8 lg:col-start-2 lg:row-start-2 lg:pt-4">
          <Button variant="ghost" onClick={logout}>
            {t("logout")}
          </Button>
        </div>
      </div>
    </div>
  );
}

/** Connects the master's Telegram chat for new bookings, cancellations and moves. */
function TelegramRow() {
  const { t } = useTranslation();
  const qc = useQueryClient();
  const status = useQuery({ queryKey: ["telegram"], queryFn: api.telegram });
  const off = status.data?.bot !== "" && status.data?.connected === false;
  // The one-time link is made ahead so that tapping opens Telegram straight away.
  const link = useQuery({ queryKey: ["telegram-link"], queryFn: api.linkTelegram, enabled: off, staleTime: Infinity });
  const unlink = useMutation({
    mutationFn: api.unlinkTelegram,
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["telegram"] });
      qc.removeQueries({ queryKey: ["telegram-link"] });
    },
  });
  if (!status.data?.bot) return null;
  const on = status.data.connected;
  return (
    <div className="flex min-h-14 items-center gap-3 rounded-[14px] bg-surface px-4 py-3">
      <span className="flex min-w-0 flex-1 flex-col gap-0.5">
        <span className="text-[15px]">{t("tg_title")}</span>
        <span className="text-[13px] text-muted">{on ? t("tg_connected") : t("tg_off")}</span>
      </span>
      {on ? (
        <Button size="sm" variant="secondary" disabled={unlink.isPending} onClick={() => unlink.mutate()}>
          {t("tg_disconnect")}
        </Button>
      ) : (
        link.data && (
          <a className={buttonCls("primary", "sm")} href={link.data.url} target="_blank" rel="noopener">
            {t("tg_connect")}
          </a>
        )
      )}
    </div>
  );
}
