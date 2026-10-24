import { useEffect, useState } from "react";
import QRCode from "qrcode";
import { useNavigate } from "react-router";
import { useTranslation } from "react-i18next";
import { Button, IconButton, RowLink, buttonCls, canGoBack } from "../../components/ui";
import { publicURL, shortURL } from "../../hosts";
import { useMaster } from "./CabinetLayout";
import { markShared } from "./SetupCard";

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
    qrWithBird(url)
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
      <div className="px-5 pt-4">
        <IconButton icon="back" label={t("back")} onClick={() => (canGoBack() ? history.back() : navigate("/"))} />
      </div>
      <h1 className="display px-5 pt-5 text-[32px]">{t("your_link")}</h1>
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

// The cuckoo in the middle of the QR code. Level H survives the covered
// centre (up to ~30% of the code can be missing).
const BIRD_SVG =
  '<svg xmlns="http://www.w3.org/2000/svg" viewBox="10 0 112 112"><path d="M50 27 Q49 11 64 7 Q61 19 60 26 Z" fill="#151515"/>' +
  '<circle cx="56" cy="64" r="40" fill="#151515"/><path d="M91 46 L114 54 L91 62 Z" fill="#FFE14D" stroke="#FFE14D" stroke-width="2.5" stroke-linejoin="round"/>' +
  '<circle cx="75" cy="47" r="8.5" fill="#fff"/><circle cx="77.8" cy="46.5" r="4.3" fill="#151515"/>' +
  '<path d="M56 64 L49.01 90.08 A27 27 0 0 1 29.92 57.01 Z" fill="#FFE14D"/></svg>';

async function qrWithBird(text: string): Promise<string> {
  const size = 720;
  const canvas = document.createElement("canvas");
  await QRCode.toCanvas(canvas, text, {
    width: size,
    margin: 2,
    errorCorrectionLevel: "H",
    color: { dark: "#151515", light: "#ffffff" },
  });
  const ctx = canvas.getContext("2d");
  if (!ctx) return canvas.toDataURL("image/png");
  const img = new Image();
  img.src = "data:image/svg+xml;charset=utf-8," + encodeURIComponent(BIRD_SVG);
  await img.decode();
  const box = size * 0.22;
  const x = (size - box) / 2;
  ctx.fillStyle = "#ffffff";
  ctx.beginPath();
  ctx.roundRect(x, x, box, box, box * 0.22);
  ctx.fill();
  const pad = box * 0.12;
  ctx.drawImage(img, x + pad, x + pad, box - 2 * pad, box - 2 * pad);
  return canvas.toDataURL("image/png");
}
