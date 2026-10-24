import { useState } from "react";
import { useInfiniteQuery } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { api, type PublicMaster } from "../../api";
import { Button, ErrorText, Sheet, Spinner } from "../../components/ui";
import { ReviewCard, Stars, fmtRating } from "../../components/Stars";

/** The average and the newest reviews on the master's page, all of them in a sheet. */
export default function Reviews({ master: m }: { master: PublicMaster }) {
  const { t } = useTranslation();
  const [all, setAll] = useState(false);
  if (m.rating.count === 0) return null;
  return (
    <section id="reviews" className="flex scroll-mt-4 flex-col px-5 pt-7" aria-labelledby="reviews-title">
      <div className="flex items-baseline justify-between gap-3 pb-1">
        <span id="reviews-title" className="text-[13px] text-muted">
          {t("reviews_title")}
        </span>
        <span className="flex items-center gap-1.5 text-[15px]">
          {m.rating.average !== null && (
            <>
              <Stars rating={Math.round(m.rating.average)} />
              {fmtRating(m.rating.average)}
              <span className="text-muted">·</span>
            </>
          )}
          <span className="text-muted">{t("reviews_n", { count: m.rating.count })}</span>
        </span>
      </div>
      {m.reviews.map((r) => (
        <ReviewCard
          key={r.id}
          review={r}
          tz={m.timezone}
          master={m.display_name}
          className="border-b border-line py-4 last:border-b-0"
        />
      ))}
      {m.reviews.length < m.rating.count && m.reviews.length > 0 && (
        <Button variant="secondary" className="mt-2" onClick={() => setAll(true)}>
          {t("reviews_all")}
        </Button>
      )}
      {all && <AllReviews master={m} onClose={() => setAll(false)} />}
    </section>
  );
}

function AllReviews({ master: m, onClose }: { master: PublicMaster; onClose: () => void }) {
  const { t } = useTranslation();
  const list = useInfiniteQuery({
    queryKey: ["public-reviews", m.slug],
    queryFn: ({ pageParam }) => api.publicReviews(m.slug, pageParam),
    initialPageParam: 0,
    getNextPageParam: (last) => (last.more ? last.reviews[last.reviews.length - 1].id : undefined),
  });
  const reviews = list.data?.pages.flatMap((p) => p.reviews) ?? [];
  return (
    <Sheet
      open
      onClose={onClose}
      title={m.rating.average === null ? t("reviews_title") : `${t("reviews_title")} · ${fmtRating(m.rating.average)}`}
    >
      <div className="flex flex-col pb-5">
        {list.isPending && <Spinner />}
        <ErrorText error={list.error} />
        {reviews.map((r) => (
          <ReviewCard
            key={r.id}
            review={r}
            tz={m.timezone}
            master={m.display_name}
            className="border-b border-line py-4 last:border-b-0"
          />
        ))}
        {list.hasNextPage && (
          <Button variant="secondary" className="mt-2" disabled={list.isFetchingNextPage} onClick={() => list.fetchNextPage()}>
            {t("show_more")}
          </Button>
        )}
      </div>
    </Sheet>
  );
}
