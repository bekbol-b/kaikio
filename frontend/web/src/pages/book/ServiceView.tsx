import { Link } from "react-router";
import { useTranslation } from "react-i18next";
import type { PublicMaster, Service } from "../../api";
import { BottomBar, Button, IconButton } from "../../components/ui";
import { fmtDuration, fmtMoney } from "../../time";
import { SERVICE_BLOCKS } from "../../blocks";

// A service opened full screen. Without photos the top is a yellow block;
// the photo carousel and reviews come in the next stage.
export default function ServiceView({
  master: m,
  service: s,
  onClose,
  onPick,
}: {
  master: PublicMaster;
  service: Service;
  onClose: () => void;
  onPick: () => void;
}) {
  const { t } = useTranslation();
  const others = m.services.filter((x) => x.id !== s.id);

  return (
    <div className="mx-auto min-h-dvh max-w-md pb-32">
      <section className="flex flex-col gap-3 rounded-b-[28px] bg-accent px-5 pt-4 pb-7">
        <IconButton icon="close" label={t("close")} onClick={onClose} className="bg-paper/70 hover:bg-paper" />
        <span className="pt-6 text-sm">{m.display_name}</span>
        <h1 className="display text-[40px] break-words">{s.name}</h1>
        <div className="flex gap-2 pt-1">
          <span className="rounded-full bg-paper px-3.5 py-2 text-sm font-medium">{fmtMoney(s.price)}</span>
          <span className="rounded-full bg-paper/60 px-3.5 py-2 text-sm">{fmtDuration(s.duration_min)}</span>
        </div>
      </section>

      {s.description && (
        <section className="flex flex-col gap-2 px-5 pt-7">
          <span className="text-[13px] text-muted">{t("description")}</span>
          <p className="text-base leading-relaxed whitespace-pre-line">{s.description}</p>
        </section>
      )}

      {SERVICE_BLOCKS.map(
        (k) =>
          s.details?.[k] && (
            <section key={k} className="flex flex-col gap-2 px-5 pt-7">
              <h2 className="text-[13px] font-normal text-muted">{t(`block.${k}`)}</h2>
              <p className="text-base leading-relaxed whitespace-pre-line">{s.details[k]}</p>
            </section>
          ),
      )}

      {m.address && (
        <section className="flex flex-col gap-2 px-5 pt-7">
          <span className="text-[13px] text-muted">{t("address")}</span>
          <a
            className="text-base underline decoration-line underline-offset-4"
            href={`https://2gis.kg/bishkek/search/${encodeURIComponent(m.address)}`}
            target="_blank"
            rel="noopener"
          >
            {m.address}
          </a>
        </section>
      )}

      {others.length > 0 && (
        <section className="flex flex-col gap-2 px-5 pt-8">
          <span className="text-[13px] text-muted">{t("other_services")}</span>
          {others.slice(0, 4).map((o) => (
            <Link
              key={o.id}
              to={`?service=${o.id}`}
              replace
              className="flex items-center justify-between gap-3 rounded-[14px] bg-surface px-4 py-3.5 hover:bg-chip"
            >
              <span className="text-[15px]">{o.name}</span>
              <span className="text-sm text-muted whitespace-nowrap">{fmtMoney(o.price)}</span>
            </Link>
          ))}
        </section>
      )}

      <BottomBar>
        <Button size="lg" onClick={onPick}>
          {t("pick_time_price", { price: fmtMoney(s.price) })}
        </Button>
      </BottomBar>
    </div>
  );
}
