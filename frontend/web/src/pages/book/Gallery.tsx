import { useEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import type { Photo } from "../../api";
import { IconButton, useModalFocus } from "../../components/ui";

/** The master's work: a strip of photos that opens full screen. */
export default function Gallery({ photos, name }: { photos: Photo[]; name: string }) {
  const { t } = useTranslation();
  const [open, setOpen] = useState<number | null>(null);
  if (photos.length === 0) return null;
  return (
    <section className="pt-6" aria-label={t("photos_public_title")}>
      <span className="block px-5 pb-2.5 text-[13px] text-muted">{t("photos_public_title")}</span>
      <div className="scroll-x no-scrollbar flex snap-x scroll-pl-5 gap-1.5 overflow-x-auto px-5">
        {photos.map((p, i) => (
          <button
            key={p.id}
            type="button"
            onClick={() => setOpen(i)}
            className="h-44 shrink-0 cursor-zoom-in snap-start overflow-hidden rounded-[14px] bg-chip"
            style={{ aspectRatio: `${Math.max(0.6, Math.min(1.5, p.width / p.height))}` }}
          >
            <img
              src={p.url}
              alt={t("photo_alt", { name, n: i + 1 })}
              loading={i < 3 ? "eager" : "lazy"}
              className="h-full w-full object-cover"
            />
          </button>
        ))}
      </div>
      {open !== null && <Viewer photos={photos} start={open} name={name} onClose={() => setOpen(null)} />}
    </section>
  );
}

/** Full screen, swipe between photos; Esc or the cross closes it. */
function Viewer({ photos, start, name, onClose }: { photos: Photo[]; start: number; name: string; onClose: () => void }) {
  const { t } = useTranslation();
  const track = useRef<HTMLDivElement>(null);
  const [current, setCurrent] = useState(start);

  const close = useRef(onClose);
  close.current = onClose;
  const dialog = useRef<HTMLDivElement>(null);
  useModalFocus(dialog, true);

  // Open on the tapped photo once; later re-renders must not jump back to it.
  useEffect(() => {
    const el = track.current;
    if (el) el.scrollLeft = start * el.clientWidth;
    // oxlint-disable-next-line react-hooks/exhaustive-deps -- only on open, see above
  }, []);

  useEffect(() => {
    const el = track.current;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") close.current();
      if (el && (e.key === "ArrowRight" || e.key === "ArrowLeft")) {
        el.scrollBy({ left: (e.key === "ArrowRight" ? 1 : -1) * el.clientWidth, behavior: "smooth" });
      }
    };
    document.addEventListener("keydown", onKey);
    const overflow = document.body.style.overflow;
    document.body.style.overflow = "hidden";
    return () => {
      document.removeEventListener("keydown", onKey);
      document.body.style.overflow = overflow;
    };
  }, []);

  return (
    <div
      ref={dialog}
      tabIndex={-1}
      className="fixed inset-0 z-50 flex flex-col bg-[#0d0d0d] outline-none"
      role="dialog"
      aria-modal="true"
      aria-label={t("photos_public_title")}
    >
      <div className="flex items-center justify-between px-4 py-3 text-sm text-white/80">
        <span>
          {current + 1} / {photos.length}
        </span>
        <IconButton icon="close" label={t("close")} onClick={onClose} className="bg-white/10 text-white" />
      </div>
      <div
        ref={track}
        className="no-scrollbar flex flex-1 snap-x snap-mandatory overflow-x-auto"
        onScroll={(e) => setCurrent(Math.round(e.currentTarget.scrollLeft / e.currentTarget.clientWidth))}
      >
        {photos.map((p, i) => (
          <div key={p.id} className="flex w-full shrink-0 snap-center items-center justify-center p-2">
            <img src={p.url} alt={t("photo_alt", { name, n: i + 1 })} className="max-h-full max-w-full object-contain" />
          </div>
        ))}
      </div>
    </div>
  );
}
