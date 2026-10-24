import { useTranslation } from "react-i18next";
import i18n from "../i18n";
import type { Review } from "../api";
import { fmtDayMonth } from "../time";
import { cx } from "./ui";

const STAR = "M12 3.5l2.6 5.3 5.9.9-4.3 4.1 1 5.8-5.2-2.7-5.2 2.7 1-5.8-4.3-4.1 5.9-.9z";

function Star({ on, size }: { on: boolean; size: number }) {
  return (
    <svg width={size} height={size} viewBox="0 0 24 24" aria-hidden="true" className={on ? "text-star" : "text-line"}>
      <path d={STAR} fill="currentColor" stroke="currentColor" strokeWidth={1.5} strokeLinejoin="round" />
    </svg>
  );
}

/** "4,8" in the page's language. */
export const fmtRating = (n: number) =>
  new Intl.NumberFormat(i18n.language === "en" ? "en-GB" : "ru-RU", {
    minimumFractionDigits: 1,
    maximumFractionDigits: 1,
  }).format(n);

/** Five stars, `rating` of them filled. */
export function Stars({ rating, size = 14 }: { rating: number; size?: number }) {
  const { t } = useTranslation();
  return (
    <span className="inline-flex gap-px" role="img" aria-label={t("rating_of_5", { rating })}>
      {[1, 2, 3, 4, 5].map((n) => (
        <Star key={n} on={n <= rating} size={size} />
      ))}
    </span>
  );
}

/** Tap a star to rate 1–5. */
export function StarInput({ value, onChange }: { value: number; onChange: (n: number) => void }) {
  const { t } = useTranslation();
  return (
    <div role="radiogroup" aria-label={t("your_rating")} className="flex">
      {[1, 2, 3, 4, 5].map((n) => (
        <button
          key={n}
          type="button"
          role="radio"
          aria-checked={n === value}
          aria-label={t("rating_of_5", { rating: n })}
          onClick={() => onChange(n)}
          className="-ml-1 flex h-12 w-12 cursor-pointer items-center justify-center rounded-full first:ml-0 hover:bg-chip"
        >
          <Star on={n <= value} size={34} />
        </button>
      ))}
    </div>
  );
}

/** One review as clients and the master see it. */
export function ReviewCard({
  review: r,
  tz,
  master,
  hiddenNote,
  className,
}: {
  review: Review;
  tz: string;
  master: string;
  /** The line under a hidden review, if the viewer isn't a client. */
  hiddenNote?: string;
  className?: string;
}) {
  const { t } = useTranslation();
  return (
    <article className={cx("flex flex-col gap-2", className)}>
      <div className="flex items-center justify-between gap-3">
        <Stars rating={r.rating} />
        <span className="text-[13px] text-muted">{fmtDayMonth(r.created_at, tz)}</span>
      </div>
      {r.text && <p className="text-[15px] leading-relaxed whitespace-pre-line text-body [overflow-wrap:anywhere]">{r.text}</p>}
      <span className="text-[13px] text-muted">{r.author ? `${r.author} · ${r.service_name}` : r.service_name}</span>
      {r.hidden_reason && (
        <p className="rounded-xl bg-chip px-3 py-2 text-[13px] text-muted">
          {hiddenNote ||
            t(r.text ? "review_hidden_note" : "review_hidden_public", { reason: t(`hide_reason.${r.hidden_reason}`) })}
        </p>
      )}
      {r.reply && (
        <div className="mt-1 flex flex-col gap-1 border-l-2 border-line pl-3">
          <span className="text-[13px] text-muted">{t("review_reply_from", { name: master })}</span>
          <p className="text-[15px] leading-relaxed whitespace-pre-line text-body [overflow-wrap:anywhere]">{r.reply}</p>
        </div>
      )}
    </article>
  );
}
