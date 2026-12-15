import { useEffect, useState } from "react";
import { useNavigate } from "react-router";
import { useTranslation } from "react-i18next";
import { Button, IconButton, RowLink, buttonCls, canGoBack } from "../../components/ui";
import { publicURL, shortURL } from "../../hosts";
import { useMaster } from "./CabinetLayout";
import { markShared } from "./SetupCard";
import { brandedQR } from "./qr";

export default function SharePage() {
  const { t } = useTranslation();
  const master = useMaster();
  const navigate = useNavigate();
  const url = publicURL(master.slug);
  const [qr, setQr] = useState<string | null>(null);
  const [copied, setCopied] = useState(false);

  // Seeing the link counts as the "share" setup step.
  useEffect(() => {
    markShared();
  }, []);

  useEffect(() => {
    brandedQR(url)
      .then(setQr)
      .catch(() => setQr(null));
  }, [url]);

  async function copy() {
    try {
      await navigator.clipboard.writeText(url);
      setCopied(true);
      setTimeout(() => setCopied(false), 1500);
    } catch {
      // clipboard blocked
    }
  }

  async function share() {
    try {
      await navigator.share({ title: master.display_name, text: t("share_text"), url });
    } catch {
      // cancelled
    }
  }

  const waText = `${t("share_text")} ${url}`;
  return (
    <div className="pb-6">
      <div className="px-5 pt-4 lg:hidden">
        <IconButton icon="back" label={t("back")} onClick={() => (canGoBack() ? history.back() : navigate("/"))} />
      </div>
      <h1 className="display px-5 pt-5 text-[32px] lg:pt-7 lg:text-[40px]">{t("your_link")}</h1>
      <p className="px-5 pt-2 text-[15px] text-muted">{t("your_link_sub")}</p>

      <div className="mx-5 mt-5 flex flex-col items-center gap-4 rounded-3xl bg-surface p-5">
        <div className="aspect-square w-full max-w-[240px] overflow-hidden rounded-2xl bg-paper">
          {qr && <img src={qr} alt={t("qr_alt", { url: shortURL(url) })} className="h-full w-full" />}
        </div>
        <span className="text-lg break-all">{shortURL(url)}</span>
        <div className="grid w-full grid-cols-2 gap-2">
          <Button onClick={copy}>{copied ? t("copied") : t("copy")}</Button>
          {qr && (
            <a
              href={qr}
              download={`kaikio-${master.slug}-qr.png`}
              className={buttonCls("secondary", "md", "bg-paper hover:bg-paper/70")}
            >
              {t("download_qr")}
            </a>
          )}
        </div>
        {"share" in navigator && (
          <Button variant="ghost" onClick={share}>
            {t("share_more")}
          </Button>
        )}
      </div>

      <section className="flex flex-col gap-2 px-5 pt-7">
        <span className="pb-1 text-[13px] text-muted">{t("where_to_put")}</span>
        <RowLink href="https://www.instagram.com/accounts/edit/" title="Instagram" sub={t("where_instagram")} />
        <RowLink href={`https://wa.me/?text=${encodeURIComponent(waText)}`} title="WhatsApp" sub={t("where_whatsapp")} />
        <div className="flex min-h-14 flex-col justify-center gap-0.5 rounded-[14px] bg-surface px-4 py-3">
          <span className="text-[15px]">{t("where_qr")}</span>
          <span className="text-[13px] text-muted">{t("where_qr_sub")}</span>
        </div>
      </section>
    </div>
  );
}
