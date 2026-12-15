import { useState } from "react";
import { useInfiniteQuery, useMutation, useQueryClient, type InfiniteData } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { api, type HideReason, type Review, type ReviewPage, type RatingSummary } from "../../api";
import { Button, EmptyState, ErrorText, IconButton, Sheet, Spinner, Textarea } from "../../components/ui";
import { ReviewCard, Stars, fmtRating } from "../../components/Stars";
import { useMaster } from "./CabinetLayout";

const REASONS: HideReason[] = ["rude", "personal", "off_topic"];

type Page = ReviewPage & { rating: RatingSummary };

/** Every review of the master, with replying and hiding. */
export default function ReviewsPage() {
  const { t } = useTranslation();
  const master = useMaster();
  const list = useInfiniteQuery({
    queryKey: ["reviews"],
    queryFn: ({ pageParam }) => api.reviews(pageParam),
    initialPageParam: 0,
    getNextPageParam: (last) => (last.more ? last.reviews[last.reviews.length - 1].id : undefined),
  });
  const rating = list.data?.pages[0].rating;
  const reviews = list.data?.pages.flatMap((p) => p.reviews) ?? [];

  return (
    <div className="flex flex-col pb-6">
      <div className="px-5 pt-4 lg:hidden">
        <IconButton icon="back" label={t("back")} to="/profile" />
      </div>
      <h1 className="display px-5 pt-5 text-[32px] lg:pt-7 lg:text-[40px]">{t("reviews_title")}</h1>
      {list.isPending && <Spinner />}
      <div className="px-5">
        <ErrorText error={list.error} />
      </div>
      {rating && rating.count === 0 && <EmptyState>{t("reviews_empty")}</EmptyState>}
      {rating && rating.average !== null && (
        <div className="flex items-center gap-3 px-5 pt-3">
          <span className="display text-[44px] leading-none">{fmtRating(rating.average)}</span>
          <span className="flex flex-col gap-1">
            <Stars rating={Math.round(rating.average)} size={16} />
            <span className="text-[13px] text-muted">{t("reviews_n", { count: rating.count })}</span>
          </span>
        </div>
      )}
      {rating && rating.count > 0 && rating.count < 3 && (
        <p className="px-5 pt-3 text-[13px] text-muted">{t("reviews_average_soon")}</p>
      )}
      {reviews.length > 0 && <p className="px-5 pt-3 text-[13px] text-muted">{t("reviews_hide_hint")}</p>}

      <div className="flex flex-col px-5 pt-2">
        {reviews.map((r) => (
          <Item key={r.id} review={r} tz={master.timezone} master={master.display_name} />
        ))}
      </div>
      {list.hasNextPage && (
        <div className="px-5 pt-2">
          <Button variant="secondary" className="w-full" disabled={list.isFetchingNextPage} onClick={() => list.fetchNextPage()}>
            {t("show_more")}
          </Button>
        </div>
      )}
    </div>
  );
}

function Item({ review: r, tz, master }: { review: Review; tz: string; master: string }) {
  const { t } = useTranslation();
  const qc = useQueryClient();
  const [replying, setReplying] = useState(false);
  const [reply, setReply] = useState(r.reply);
  const [hiding, setHiding] = useState(false);
  const save = useMutation({
    mutationFn: (change: { reply?: string; hidden_reason?: HideReason | "" }) => api.updateReview(r.id, change),
    onSuccess: (next) => {
      // Swap the review in place so the list keeps its pages and scroll.
      qc.setQueryData<InfiniteData<Page>>(
        ["reviews"],
        (data) =>
          data && {
            ...data,
            pages: data.pages.map((p) => ({ ...p, reviews: p.reviews.map((x) => (x.id === next.id ? next : x)) })),
          },
      );
      qc.invalidateQueries({ queryKey: ["public-master"] });
      setReplying(false);
      setHiding(false);
    },
  });

  return (
    <div className="flex flex-col gap-2 border-b border-line py-4 last:border-b-0">
      <ReviewCard
        review={replying ? { ...r, reply: "" } : r}
        tz={tz}
        master={master}
        hiddenNote={r.hidden_reason && t("review_hidden_cabinet", { reason: t(`hide_reason.${r.hidden_reason}`) })}
      />
      {replying ? (
        <form
          className="flex flex-col gap-2 pt-1"
          onSubmit={(e) => {
            e.preventDefault();
            save.mutate({ reply });
          }}
        >
          <Textarea
            value={reply}
            onChange={(e) => setReply(e.target.value)}
            rows={3}
            maxLength={1000}
            autoFocus
            aria-label={t("review_reply")}
            placeholder={t("review_reply_placeholder")}
          />
          <div className="flex gap-2">
            <Button type="submit" size="sm" disabled={save.isPending}>
              {t("save")}
            </Button>
            <Button
              size="sm"
              variant="ghost"
              onClick={() => {
                setReply(r.reply);
                setReplying(false);
              }}
            >
              {t("cancel")}
            </Button>
          </div>
        </form>
      ) : (
        <div className="flex gap-2 pt-1">
          <Button size="sm" variant="secondary" onClick={() => setReplying(true)}>
            {r.reply ? t("review_edit_reply") : t("review_reply")}
          </Button>
          {r.hidden_reason ? (
            <Button size="sm" variant="secondary" disabled={save.isPending} onClick={() => save.mutate({ hidden_reason: "" })}>
              {t("review_show")}
            </Button>
          ) : (
            // Stars alone can't be rude, so there is nothing to hide.
            r.text && (
              <Button size="sm" variant="secondary" onClick={() => setHiding(true)}>
                {t("review_hide")}
              </Button>
            )
          )}
        </div>
      )}
      <ErrorText error={save.error} />

      {hiding && (
        <Sheet open onClose={() => setHiding(false)} title={t("review_hide_title")}>
          <div className="flex flex-col gap-2 pb-5">
            <p className="pb-2 text-[15px] text-body">{t("review_hide_text")}</p>
            {REASONS.map((reason) => (
              <Button
                key={reason}
                variant="secondary"
                size="lg"
                disabled={save.isPending}
                onClick={() => save.mutate({ hidden_reason: reason })}
              >
                <span className="inline-block first-letter:uppercase">{t(`hide_reason.${reason}`)}</span>
              </Button>
            ))}
            <ErrorText error={save.error} />
          </div>
        </Sheet>
      )}
    </div>
  );
}
