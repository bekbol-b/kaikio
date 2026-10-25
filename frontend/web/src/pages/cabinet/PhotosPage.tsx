import { useRef, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { api, type Photo } from "../../api";
import { Button, ErrorText, Icon, IconButton, Sheet, Spinner, cx } from "../../components/ui";
import { shrinkPhoto } from "../../photo";

const MAX = 20;

/** The master's photos of their work, shown on the booking page in this order. */
export default function PhotosPage() {
  const { t } = useTranslation();
  const qc = useQueryClient();
  const photos = useQuery({ queryKey: ["photos"], queryFn: api.photos });
  const list = photos.data ?? [];
  const input = useRef<HTMLInputElement>(null);
  const [progress, setProgress] = useState<{ done: number; total: number } | null>(null);
  const [open, setOpen] = useState<Photo | null>(null);
  const refresh = () => qc.invalidateQueries({ queryKey: ["photos"] });

  // One by one, so a slow connection shows progress and one bad file doesn't stop the rest.
  const upload = useMutation({
    mutationFn: async (files: File[]) => {
      const room = files.slice(0, MAX - list.length);
      let failed: unknown = null;
      setProgress({ done: 0, total: room.length });
      for (const [i, file] of room.entries()) {
        try {
          let blob: Blob;
          try {
            blob = await shrinkPhoto(file);
          } catch {
            throw new Error(t("photo_unreadable"));
          }
          await api.uploadPhoto(blob);
          await refresh();
        } catch (e) {
          failed = e;
        }
        setProgress({ done: i + 1, total: room.length });
      }
      if (failed) throw failed;
      if (room.length < files.length) throw new Error(t("photos_over_limit", { count: MAX }));
    },
    onSettled: () => {
      setProgress(null);
      refresh();
    },
  });

  return (
    <div className="flex flex-col pb-6">
      <div className="px-5 pt-4 lg:hidden">
        <IconButton icon="back" label={t("back")} to="/profile" />
      </div>
      <h1 className="display px-5 pt-5 text-[32px] lg:pt-7 lg:text-[40px]">{t("photos_title")}</h1>
      <p className="px-5 pt-2 text-[15px] text-muted">{t("photos_hint", { count: MAX })}</p>
      {photos.isPending && <Spinner />}
      <div className="px-5 pt-2">
        <ErrorText error={photos.error ?? upload.error} />
      </div>

      <div className="grid grid-cols-3 gap-1.5 px-5 pt-4 lg:grid-cols-5 lg:gap-3">
        {list.length < MAX && (
          <button
            type="button"
            disabled={upload.isPending}
            onClick={() => input.current?.click()}
            className="flex aspect-square cursor-pointer flex-col items-center justify-center gap-1.5 rounded-[14px] border border-dashed border-ghost text-[13px] text-muted transition hover:bg-chip"
          >
            {progress ? (
              t("photos_uploading", { done: progress.done, total: progress.total })
            ) : (
              <>
                <Icon name="plus" size={22} />
                {t("photos_add")}
              </>
            )}
          </button>
        )}
        {list.map((p, i) => (
          <button
            key={p.id}
            type="button"
            onClick={() => setOpen(p)}
            aria-label={t("photo_n", { n: i + 1, count: list.length })}
            className="relative aspect-square cursor-pointer overflow-hidden rounded-[14px] bg-chip"
          >
            <img src={p.url} alt="" loading="lazy" className="h-full w-full object-cover" />
            {i === 0 && (
              <span className="absolute top-1.5 left-1.5 rounded-md bg-paper/90 px-1.5 py-0.5 text-[11px]">
                {t("photo_cover")}
              </span>
            )}
          </button>
        ))}
      </div>
      <p className="px-5 pt-3 text-[13px] text-muted">{t("photos_count", { count: list.length, max: MAX })}</p>

      <input
        ref={input}
        type="file"
        accept="image/*"
        multiple
        hidden
        onChange={(e) => {
          const files = Array.from(e.target.files ?? []);
          e.target.value = "";
          if (files.length) upload.mutate(files);
        }}
      />

      {open && <PhotoSheet photo={open} list={list} onClose={() => setOpen(null)} />}
    </div>
  );
}

/** One photo large, with moving it in the gallery and deleting it. */
function PhotoSheet({ photo, list, onClose }: { photo: Photo; list: Photo[]; onClose: () => void }) {
  const { t } = useTranslation();
  const qc = useQueryClient();
  const i = list.findIndex((p) => p.id === photo.id);
  const move = useMutation({
    mutationFn: (to: number) => {
      const ids = list.map((p) => p.id).filter((id) => id !== photo.id);
      ids.splice(to, 0, photo.id);
      return api.orderPhotos(ids);
    },
    onSuccess: (photos) => qc.setQueryData(["photos"], photos),
  });
  const remove = useMutation({
    mutationFn: () => api.deletePhoto(photo.id),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["photos"] });
      onClose();
    },
  });
  const busy = move.isPending || remove.isPending;

  return (
    <Sheet open onClose={onClose} title={t("photo_n", { n: i + 1, count: list.length })}>
      <div className="flex flex-col gap-3 pb-5">
        <img
          src={photo.url}
          alt=""
          width={photo.width}
          height={photo.height}
          className="mx-auto h-auto max-h-[50dvh] w-auto max-w-full rounded-2xl bg-chip"
        />
        <div className="grid grid-cols-2 gap-2">
          <Button variant="secondary" disabled={busy || i <= 0} onClick={() => move.mutate(i - 1)}>
            ← {t("photo_earlier")}
          </Button>
          <Button variant="secondary" disabled={busy || i >= list.length - 1} onClick={() => move.mutate(i + 1)}>
            {t("photo_later")} →
          </Button>
        </div>
        <Button variant="secondary" className={cx(i === 0 && "hidden")} disabled={busy} onClick={() => move.mutate(0)}>
          {t("photo_make_cover")}
        </Button>
        <Button variant="danger" disabled={busy} onClick={() => confirm(t("photo_delete_confirm")) && remove.mutate()}>
          {t("delete")}
        </Button>
        <ErrorText error={move.error ?? remove.error} />
      </div>
    </Sheet>
  );
}
