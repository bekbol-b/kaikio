import { useQuery } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { api, type PublicMaster, type Service } from "../../api";
import { BottomBar, Button, Icon, Initial, HeaderTools } from "../../components/ui";
import { Logo } from "../../components/Logo";
import { publicOrigin } from "../../hosts";
import { fmtDuration, fmtMoney, fmtRelativeDay, ymd } from "../../time";
import Gallery from "./Gallery";
import { ABOUT_BLOCKS, hasBlocks } from "../../blocks";
import Reviews from "./Reviews";
import { fmtRating } from "../../components/Stars";

export default function MasterHome({
  master: m,
  onOpen,
  onPickTime,
}: {
  master: PublicMaster;
  onOpen: (s: Service) => void;
  onPickTime: (s: Service) => void;
}) {
  const { t } = useTranslation();
  const [first] = m.services;

  const pick = () => {
    if (m.services.length === 1) onPickTime(first);
    else document.getElementById("services")?.scrollIntoView({ behavior: "smooth" });
  };

  return (
    <div className="mx-auto min-h-dvh max-w-md pb-32">
      <header className="flex items-center justify-between px-5 py-4">
        <Logo href={publicOrigin()} />
        <HeaderTools />
      </header>

      <section className="flex items-end gap-4 px-5 pt-2">
        <div className="min-w-0 flex-1">
          <h1 className="display text-[40px] break-words">{m.display_name}</h1>
          {m.address && <p className="mt-2.5 text-[15px] text-muted">{m.address}</p>}
        </div>
        <Initial name={m.display_name} size={64} />
      </section>

      <div className="scroll-x no-scrollbar flex gap-2 overflow-x-auto px-5 pt-4">
        {first && <NextFree slug={m.slug} service={first} tz={m.timezone} />}
        {m.rating.average !== null && (
          <a className="pill gap-1.5" href="#reviews">
            <span aria-hidden="true" className="text-star">
              ★
            </span>
            {fmtRating(m.rating.average)} · {t("reviews_n", { count: m.rating.count })}
          </a>
        )}
        {m.instagram && (
          <a className="pill" href={`https://instagram.com/${m.instagram}`} target="_blank" rel="noopener">
            Instagram
          </a>
        )}
        {m.address && (
          <a
            className="pill"
            href={`https://2gis.kg/bishkek/search/${encodeURIComponent(m.address)}`}
            target="_blank"
            rel="noopener"
          >
            {t("map_2gis")}
          </a>
        )}
        {m.phone && (
          <a className="pill" href={`tel:${m.phone}`}>
            {t("call")}
          </a>
        )}
      </div>

      {m.bio && <p className="px-5 pt-5 text-[15px] leading-relaxed whitespace-pre-line text-body">{m.bio}</p>}
      {hasBlocks(m.about) && (
        <dl className="mx-5 mt-4 flex flex-col rounded-2xl bg-surface px-4">
          {ABOUT_BLOCKS.map(
            (k) =>
              m.about[k] && (
                <div key={k} className="flex flex-col gap-0.5 border-b border-line py-3 last:border-b-0">
                  <dt className="text-[13px] text-muted">{t(`block.${k}`)}</dt>
                  <dd className="text-[15px] leading-relaxed whitespace-pre-line">{m.about[k]}</dd>
                </div>
              ),
          )}
        </dl>
      )}

      <Gallery photos={m.photos ?? []} name={m.display_name} />

      <section id="services" className="flex scroll-mt-4 flex-col gap-2 px-5 pt-7">
        <span className="mb-1 text-[13px] text-muted">{t("services_title")}</span>
        {m.services.length === 0 && <p className="text-[15px] text-muted">{t("no_public_services")}</p>}
        {m.services.map((s) => (
          <button
            key={s.id}
            type="button"
            onClick={() => onOpen(s)}
            className="flex min-h-[68px] cursor-pointer items-center gap-3 rounded-[14px] bg-surface py-2 pr-3.5 pl-2 text-left hover:bg-chip"
          >
            <span
              aria-hidden="true"
              className="flex h-[52px] w-[52px] shrink-0 items-center justify-center rounded-[10px] bg-accent text-xl font-light"
            >
              {s.name.trim()[0]?.toUpperCase()}
            </span>
            <span className="flex min-w-0 flex-1 flex-col gap-0.5">
              <span className="text-base">{s.name}</span>
              <span className="text-[13px] text-muted">{fmtDuration(s.duration_min)}</span>
            </span>
            <span className="text-[15px] font-medium whitespace-nowrap">{fmtMoney(s.price)}</span>
          </button>
        ))}
      </section>

      <Reviews master={m} />

      <a
        href={`${publicOrigin()}/pro`}
        className="mx-5 mt-7 flex items-center gap-3 rounded-[14px] px-4 py-3.5 ring-1 ring-line hover:bg-surface"
      >
        <span className="flex flex-1 flex-col gap-0.5">
          <span className="text-sm">{t("are_you_master")}</span>
          <span className="text-xs text-muted">{t("are_you_master_sub")}</span>
        </span>
        <Icon name="next" size={16} className="text-faint" strokeWidth={2} />
      </a>

      {first && (
        <BottomBar>
          <Button size="lg" onClick={pick}>
            {t("pick_time")}
          </Button>
        </BottomBar>
      )}
    </div>
  );
}

/** "Free today 15:30": the first open slot of the first service this week. */
function NextFree({ slug, service, tz }: { slug: string; service: Service; tz: string }) {
  const { t } = useTranslation();
  const today = ymd(new Date(), tz);
  const slots = useQuery({
    queryKey: ["slots", slug, service.id, today, 7],
    queryFn: () => api.slots(slug, service.id, today, 7),
  });
  const day = slots.data?.days.find((d) => d.slots.length > 0);
  if (!day) return null;
  return (
    <span className="pill gap-2">
      <span aria-hidden="true" className="h-[7px] w-[7px] rounded-full bg-ok" />
      {t("free_at", { day: fmtRelativeDay(day.date, today), time: day.slots[0].time })}
    </span>
  );
}
